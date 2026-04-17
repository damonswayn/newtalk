package sema

import (
	"fmt"
	"strings"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

type TypeName string

const (
	typeInvalid    TypeName = "<invalid>"
	typeUnknown    TypeName = "<unknown>"
	typeSelfReturn TypeName = "<self>"
	TypeDynamic    TypeName = "Dynamic"
	TypeNumber     TypeName = "Number"
	TypeInteger    TypeName = "Integer"
	TypeFloat      TypeName = "Float"
	TypeString     TypeName = "String"
	TypeBool       TypeName = "Bool"
	TypeNil        TypeName = "Nil"
	TypeSymbol     TypeName = "Symbol"
	TypeSelector   TypeName = "Selector"
	TypeMessage    TypeName = "Message"
	TypeArray      TypeName = "Array"
	TypeDict       TypeName = "Dict"
	TypeRange      TypeName = "Range"
	TypeBlock      TypeName = "Block"
	TypeFuture     TypeName = "Future"
	TypeActor      TypeName = "Actor"
	TypeModule     TypeName = "Module"
	TypeFileStream TypeName = "FileStream"
	TypeCollection TypeName = "Collection"
	TypeIterable   TypeName = "Iterable"
)

type binding struct {
	typ     TypeName
	pos     lexer.Position
	used    bool
	isParam bool
}

type scope struct {
	parent     *scope
	bindings   map[string]*binding
	isTopLevel bool
}

func newScope(parent *scope) *scope {
	return &scope{
		parent:   parent,
		bindings: make(map[string]*binding),
	}
}

func (s *scope) define(name string, typ TypeName) {
	if s == nil {
		return
	}
	s.bindings[name] = &binding{typ: typ}
}

func (s *scope) defineWithPos(name string, typ TypeName, pos lexer.Position) {
	if s == nil {
		return
	}
	s.bindings[name] = &binding{typ: typ, pos: pos}
}

func (s *scope) defineParam(name string, typ TypeName) {
	if s == nil {
		return
	}
	s.bindings[name] = &binding{typ: typ, isParam: true}
}

func (s *scope) lookup(name string) (TypeName, bool) {
	for current := s; current != nil; current = current.parent {
		if b, ok := current.bindings[name]; ok {
			b.used = true
			return b.typ, true
		}
	}
	return typeUnknown, false
}

func (c *checker) reportUnusedBindings(s *scope) {
	if s == nil || s.isTopLevel {
		return
	}
	for name, b := range s.bindings {
		if b.used || b.isParam || name == "_" {
			continue
		}
		if b.pos.Line == 0 {
			continue
		}
		c.addDiagnosticWithSeverity(b.pos, SeverityWarning, fmt.Sprintf("%q declared but not used", name))
	}
}

type typeScope struct {
	parent *typeScope
	names  map[string]struct{}
}

func newTypeScope(parent *typeScope) *typeScope {
	scope := &typeScope{
		parent: parent,
		names:  make(map[string]struct{}),
	}
	if parent == nil {
		for _, name := range builtinTypeNames {
			scope.define(name)
		}
	}
	return scope
}

func (s *typeScope) define(name string) {
	if s == nil || name == "" {
		return
	}
	s.names[name] = struct{}{}
}

func (s *typeScope) has(name string) bool {
	for current := s; current != nil; current = current.parent {
		if _, ok := current.names[name]; ok {
			return true
		}
	}
	return false
}

var builtinTypeNames = []string{
	string(TypeDynamic),
	string(TypeNumber),
	string(TypeInteger),
	string(TypeFloat),
	string(TypeString),
	string(TypeBool),
	string(TypeNil),
	string(TypeSymbol),
	string(TypeSelector),
	string(TypeMessage),
	string(TypeArray),
	string(TypeDict),
	string(TypeRange),
	string(TypeBlock),
	string(TypeFuture),
	string(TypeActor),
	string(TypeModule),
	string(TypeFileStream),
	string(TypeCollection),
	string(TypeIterable),
}

type context struct {
	selfType   TypeName
	returnType TypeName
}

type typeKind string

const (
	typeKindClass    typeKind = "class"
	typeKindTrait    typeKind = "trait"
	typeKindProtocol typeKind = "protocol"
	typeKindModule   typeKind = "module"
	typeKindActor    typeKind = "actor"
)

type classInfo struct {
	classObjectType TypeName
	superclass      TypeName
	traits          []TypeName
	protocols       []TypeName
}

type traitInfo struct {
	provided map[string]methodSignature
	required []string
}

type protocolInfo struct {
	methods   map[string]methodSignature
	protocols []TypeName
}

type protocolConformanceKey struct {
	actual   TypeName
	protocol TypeName
}

type checker struct {
	diagnostics []Diagnostic
	methods     map[TypeName]map[string]methodSignature
	members     map[TypeName]map[string]TypeName
	classes     map[TypeName]classInfo
	traits      map[TypeName]traitInfo
	protocols   map[TypeName]protocolInfo
	typeKinds   map[TypeName]typeKind
}

// Analyze performs a first-pass gradual semantic analysis over the parsed
// program. It only reports mismatches that can be proven from annotations and
// simple local inference; anything else remains dynamic.
func Analyze(prog *parser.Program) []Diagnostic {
	c := &checker{
		methods:   builtinMethodRegistry(),
		members:   make(map[TypeName]map[string]TypeName),
		classes:   make(map[TypeName]classInfo),
		traits:    make(map[TypeName]traitInfo),
		protocols: make(map[TypeName]protocolInfo),
		typeKinds: map[TypeName]typeKind{
			TypeFileStream: typeKindClass,
		},
	}
	rootScope := newScope(nil)
	rootScope.isTopLevel = true
	c.installBuiltinBindings(rootScope)
	c.registerMethod(TypeActor, "toString", exactMethod(TypeString))
	c.registerReflectionMethods(TypeActor)
	c.analyzeDecls(prog.Decls, rootScope, newTypeScope(nil), context{})
	return c.diagnostics
}

func (c *checker) analyzeDecls(decls []parser.Decl, valueScope *scope, types *typeScope, ctx context) {
	declTypes := newTypeScope(types)
	for _, decl := range decls {
		c.collectDeclTypeNames(decl, declTypes)
	}
	for _, decl := range decls {
		c.collectDeclBindings(decl, valueScope, declTypes)
	}

	for _, decl := range decls {
		c.analyzeDecl(decl, valueScope, declTypes, ctx)
	}
}

func (c *checker) collectDeclTypeNames(decl parser.Decl, types *typeScope) {
	switch node := decl.(type) {
	case *parser.ExportDecl:
		c.collectDeclTypeNames(node.Inner, types)
	case *parser.ClassDecl:
		types.define(node.Name)
		c.typeKinds[TypeName(node.Name)] = typeKindClass
	case *parser.TraitDecl:
		types.define(node.Name)
		c.typeKinds[TypeName(node.Name)] = typeKindTrait
	case *parser.ProtocolDecl:
		types.define(node.Name)
		c.typeKinds[TypeName(node.Name)] = typeKindProtocol
	case *parser.ActorDecl:
		types.define(node.Name)
		c.typeKinds[TypeName(node.Name)] = typeKindActor
	case *parser.ModuleDecl:
		types.define(node.Name)
		c.typeKinds[TypeName(node.Name)] = typeKindModule
	}
}

func (c *checker) installBuiltinBindings(valueScope *scope) {
	c.registerCallableBinding(valueScope, "print", variadicMethod(TypeNil))
	c.registerCallableBinding(valueScope, "println", variadicMethod(TypeNil))
	c.registerCallableBinding(valueScope, "readLine", exactMethod(TypeDynamic))
	c.registerCallableBinding(valueScope, "clock", exactMethod(TypeFloat))
	c.registerCallableBinding(valueScope, "exit", methodWithCases(
		callCase{params: nil, result: TypeNil},
		callCase{params: []TypeName{TypeInteger}, result: TypeNil},
	))

	mathType := c.registerModuleObject(valueScope, "Math")
	c.registerModuleValue(mathType, "pi", TypeFloat)
	c.registerModuleValue(mathType, "e", TypeFloat)
	c.registerModuleCallable(mathType, "Math.floor", "floor", exactMethod(TypeInteger, TypeFloat))
	c.registerModuleCallable(mathType, "Math.ceil", "ceil", exactMethod(TypeInteger, TypeFloat))
	c.registerModuleCallable(mathType, "Math.round", "round", exactMethod(TypeInteger, TypeFloat))
	c.registerModuleCallable(mathType, "Math.random", "random", exactMethod(TypeFloat))
	c.registerModuleCallable(mathType, "Math.abs", "abs", exactMethod(TypeNumber, TypeNumber))
	c.registerModuleCallable(mathType, "Math.min", "min", exactMethod(TypeNumber, TypeNumber, TypeNumber))
	c.registerModuleCallable(mathType, "Math.max", "max", exactMethod(TypeNumber, TypeNumber, TypeNumber))
	c.registerModuleCallable(mathType, "Math.pow", "pow", exactMethod(TypeFloat, TypeNumber, TypeNumber))

	jsonType := c.registerModuleObject(valueScope, "JSON")
	c.registerModuleCallable(jsonType, "JSON.parse", "parse", exactMethod(TypeDynamic, TypeString))
	c.registerModuleCallable(jsonType, "JSON.stringify", "stringify", exactMethod(TypeString, TypeDynamic))

	httpType := c.registerModuleObject(valueScope, "HTTP")
	c.registerModuleCallable(httpType, "HTTP.get", "get", exactMethod(TypeDict, TypeString))
	c.registerModuleCallable(httpType, "HTTP.post", "post", methodWithCases(
		callCase{params: []TypeName{TypeString, TypeString}, result: TypeDict},
		callCase{params: []TypeName{TypeString, TypeString, TypeString}, result: TypeDict},
	))

	envType := c.registerModuleObject(valueScope, "Env")
	c.registerModuleCallable(envType, "Env.get", "get", exactMethod(TypeDynamic, TypeString))
	c.registerModuleCallable(envType, "Env.set", "set", exactMethod(TypeNil, TypeString, TypeString))
	c.registerModuleCallable(envType, "Env.all", "all", exactMethod(TypeDict))

	processType := c.registerModuleObject(valueScope, "Process")
	c.registerModuleCallable(processType, "Process.exec", "exec", exactMethod(TypeDict, TypeString))
	c.registerModuleCallable(processType, "Process.args", "args", exactMethod(TypeArray))

	fileStreamClassType := classObjectTypeName("FileStream")
	valueScope.define("FileStream", fileStreamClassType)
	c.registerMethod(fileStreamClassType, "open", exactMethod(TypeFileStream, TypeString))
	c.registerMethod(fileStreamClassType, "create", exactMethod(TypeFileStream, TypeString))
	c.registerMethod(fileStreamClassType, "exists", exactMethod(TypeBool, TypeString))
	c.registerMethod(fileStreamClassType, "toString", exactMethod(TypeString))
	c.registerReflectionMethods(fileStreamClassType)
	c.registerClassBrowserMethods(fileStreamClassType)
}

func (c *checker) collectDeclBindings(decl parser.Decl, valueScope *scope, types *typeScope) {
	switch node := decl.(type) {
	case *parser.ExportDecl:
		c.collectDeclBindings(node.Inner, valueScope, types)
	case *parser.MethodDecl:
		c.registerCallableBinding(valueScope, node.Selector, c.signatureFromMethodDecl(node, types, ""))
	case *parser.ModuleDecl:
		moduleType := moduleTypeName(node.Name)
		valueScope.define(node.Name, moduleType)
		c.registerModuleMethods(moduleType)
		c.collectModuleMembers(moduleType, node.Decls, valueScope, types)
	case *parser.ClassDecl:
		c.registerClassBindings(node, valueScope, types)
	case *parser.ActorDecl:
		valueScope.define(node.Name, TypeActor)
	case *parser.TraitDecl:
		c.registerTraitBindings(node, valueScope, types)
	case *parser.ProtocolDecl:
		c.registerProtocolBindings(node, types)
	}
}

func (c *checker) collectModuleMembers(moduleType TypeName, decls []parser.Decl, valueScope *scope, types *typeScope) {
	moduleScope := newScope(valueScope)
	for _, decl := range decls {
		c.collectDeclBindings(decl, moduleScope, types)
	}

	for _, decl := range decls {
		switch node := decl.(type) {
		case *parser.ExportDecl:
			c.collectModuleMembers(moduleType, []parser.Decl{node.Inner}, moduleScope, types)
		case *parser.MethodDecl:
			c.registerModuleCallable(moduleType, displayTypeName(moduleType)+"."+node.Selector, node.Selector, c.signatureFromMethodDecl(node, types, ""))
		case *parser.LetDecl:
			c.registerModuleValue(moduleType, node.Name, c.bindingTypeForDecl(node.TypeAnno, node.Value, node.Pos(), moduleScope, types))
		case *parser.VarDecl:
			c.registerModuleValue(moduleType, node.Name, c.bindingTypeForDecl(node.TypeAnno, node.Value, node.Pos(), moduleScope, types))
		case *parser.ModuleDecl:
			c.registerModuleMethods(moduleTypeName(node.Name))
			c.registerModuleValue(moduleType, node.Name, moduleTypeName(node.Name))
		case *parser.ClassDecl:
			c.registerModuleValue(moduleType, node.Name, TypeDynamic)
		case *parser.ActorDecl:
			c.registerModuleValue(moduleType, node.Name, TypeActor)
		case *parser.TraitDecl:
			c.registerModuleValue(moduleType, node.Name, TypeDynamic)
		case *parser.ProtocolDecl:
			c.registerModuleValue(moduleType, node.Name, TypeDynamic)
		}
	}
}

func (c *checker) registerClassBindings(node *parser.ClassDecl, valueScope *scope, types *typeScope) {
	instanceType := TypeName(node.Name)
	classObjectType := classObjectTypeName(node.Name)
	valueScope.define(node.Name, classObjectType)

	info := c.classes[instanceType]
	info.classObjectType = classObjectType
	if node.Superclass != "" {
		superType := TypeName(node.Superclass)
		if c.isTraitName(superType) {
			info.traits = appendUniqueType(info.traits, superType)
		} else if c.isClassName(superType) || isBuiltinClassType(superType) {
			info.superclass = superType
		}
	}
	for _, traitName := range node.Traits {
		info.traits = appendUniqueType(info.traits, TypeName(traitName))
	}
	for _, protocolName := range node.Protocols {
		info.protocols = appendUniqueType(info.protocols, TypeName(protocolName))
	}
	c.classes[instanceType] = info

	c.registerMethod(classObjectType, "alloc", exactMethod(instanceType))
	c.registerMethod(classObjectType, "toString", exactMethod(TypeString))
	c.registerReflectionMethods(instanceType)
	c.registerReflectionMethods(classObjectType)
	c.registerClassBrowserMethods(classObjectType)

	for _, method := range node.Methods {
		receiverType := instanceType
		if method.IsClassFunc {
			receiverType = classObjectType
		}
		c.registerMethod(receiverType, method.Selector, c.signatureFromMethodDecl(&method, types, instanceType))
	}
}

func (c *checker) registerTraitBindings(node *parser.TraitDecl, valueScope *scope, types *typeScope) {
	valueScope.define(node.Name, TypeDynamic)

	traitType := TypeName(node.Name)
	selfType := traitSelfTypeName(node.Name)
	info := c.traits[traitType]
	if info.provided == nil {
		info.provided = make(map[string]methodSignature)
	}

	for _, method := range node.ProvidedMethods {
		sig := c.signatureFromMethodDecl(&method, types, "")
		info.provided[method.Selector] = sig
		c.registerMethod(selfType, method.Selector, sig)
	}
	for _, method := range node.RequiredMethods {
		sig := c.signatureFromMethodDecl(&method, types, "")
		c.registerMethod(selfType, method.Selector, sig)
		info.required = appendUniqueString(info.required, method.Selector)
	}

	c.registerMethod(selfType, "toString", exactMethod(TypeString))
	c.registerReflectionMethods(selfType)
	c.traits[traitType] = info
}

func (c *checker) registerProtocolBindings(node *parser.ProtocolDecl, types *typeScope) {
	protocolType := TypeName(node.Name)
	info := c.protocols[protocolType]
	if info.methods == nil {
		info.methods = make(map[string]methodSignature)
	}
	for _, protocolName := range node.Protocols {
		resolved := c.resolveTypeQuiet(protocolName, types)
		if resolved == typeInvalid {
			continue
		}
		info.protocols = appendUniqueType(info.protocols, resolved)
	}

	for _, method := range node.Methods {
		sig := c.signatureFromMethodDecl(&method, types, "")
		info.methods[method.Selector] = sig
		c.registerMethod(protocolType, method.Selector, sig)
	}

	c.registerReflectionMethods(protocolType)
	c.protocols[protocolType] = info
}

func (c *checker) registerCallableBinding(valueScope *scope, name string, sig methodSignature) {
	callableType := callableTypeName(name)
	valueScope.define(name, callableType)
	c.registerMethod(callableType, "call", sig)
	c.registerMethod(callableType, "toString", exactMethod(TypeString))
	c.registerReflectionMethods(callableType)
}

func (c *checker) registerModuleObject(valueScope *scope, name string) TypeName {
	moduleType := moduleTypeName(name)
	valueScope.define(name, moduleType)
	c.registerModuleMethods(moduleType)
	return moduleType
}

func (c *checker) registerModuleMethods(moduleType TypeName) {
	c.registerMethod(moduleType, "toString", exactMethod(TypeString))
	c.registerReflectionMethods(moduleType)
	c.registerMethod(moduleType, "name", exactMethod(TypeString))
}

func (c *checker) registerModuleValue(moduleType TypeName, name string, memberType TypeName) {
	if c.members[moduleType] == nil {
		c.members[moduleType] = make(map[string]TypeName)
	}
	c.members[moduleType][name] = memberType
}

func (c *checker) registerModuleCallable(moduleType TypeName, callableName string, selector string, sig methodSignature) {
	callableType := callableTypeName(callableName)
	c.registerModuleValue(moduleType, selector, callableType)
	c.registerMethod(callableType, "call", sig)
	c.registerMethod(callableType, "toString", exactMethod(TypeString))
	c.registerReflectionMethods(callableType)
}

func (c *checker) registerReflectionMethods(receiverType TypeName) {
	c.registerMethod(receiverType, "respondsTo", exactMethod(TypeBool, TypeSelector))
	c.registerMethod(receiverType, "perform", variadicMethod(TypeDynamic))
	c.registerMethod(receiverType, "performWithArguments", exactMethod(TypeDynamic, TypeSelector, TypeArray))
	c.registerMethod(receiverType, "className", exactMethod(TypeString))
	c.registerMethod(receiverType, "selectors", exactMethod(TypeArray))
}

func (c *checker) registerClassBrowserMethods(receiverType TypeName) {
	c.registerMethod(receiverType, "name", exactMethod(TypeString))
	c.registerMethod(receiverType, "superclass", exactMethod(TypeDynamic))
	c.registerMethod(receiverType, "instanceSelectors", exactMethod(TypeArray))
	c.registerMethod(receiverType, "classSelectors", exactMethod(TypeArray))
	c.registerMethod(receiverType, "protocols", exactMethod(TypeArray))
	c.registerMethod(receiverType, "methodSource", exactMethod(TypeDynamic, TypeSelector))
	c.registerMethod(receiverType, "classMethodSource", exactMethod(TypeDynamic, TypeSelector))
	c.registerMethod(receiverType, "defines", exactMethod(TypeBool, TypeSelector))
	c.registerMethod(receiverType, "definesClass", exactMethod(TypeBool, TypeSelector))
}

func (c *checker) signatureFromMethodDecl(node *parser.MethodDecl, types *typeScope, ownerType TypeName) methodSignature {
	params := make([]TypeName, len(node.Params))
	for i, param := range node.Params {
		paramType := TypeDynamic
		if param.TypeAnno != "" {
			resolved := c.resolveTypeQuiet(param.TypeAnno, types)
			if resolved != typeInvalid {
				paramType = resolved
			}
		}
		params[i] = paramType
	}

	result := TypeDynamic
	if node.ReturnType != "" {
		resolved := c.resolveTypeQuiet(node.ReturnType, types)
		if resolved != typeInvalid {
			result = resolved
		}
	} else if ownerType != "" {
		switch {
		case node.IsClassFunc && node.Selector == "new":
			result = typeSelfReturn
		case !node.IsClassFunc && node.Selector == "init":
			result = typeSelfReturn
		}
	}

	return exactMethod(result, params...)
}

func (c *checker) bindingTypeForDecl(typeAnno string, value parser.Expr, pos lexer.Position, valueScope *scope, types *typeScope) TypeName {
	if typeAnno != "" {
		resolved := c.resolveTypeQuiet(typeAnno, types)
		if resolved != typeInvalid {
			return resolved
		}
		return TypeDynamic
	}
	if value == nil {
		return TypeDynamic
	}
	typ := c.inferExprType(value, valueScope, types, context{})
	if typ == typeUnknown {
		return TypeDynamic
	}
	return typ
}

func (c *checker) analyzeDecl(decl parser.Decl, valueScope *scope, types *typeScope, ctx context) {
	switch node := decl.(type) {
	case *parser.ExportDecl:
		c.analyzeDecl(node.Inner, valueScope, types, ctx)
	case *parser.StmtDecl:
		c.analyzeStmt(node.Stmt, valueScope, types, ctx)
	case *parser.LetDecl:
		c.analyzeBinding(node.Name, node.TypeAnno, node.Value, node.Pos(), valueScope, types, ctx)
	case *parser.VarDecl:
		c.analyzeBinding(node.Name, node.TypeAnno, node.Value, node.Pos(), valueScope, types, ctx)
	case *parser.MethodDecl:
		c.analyzeMethod(node, valueScope, types, ctx.selfType)
	case *parser.ClassDecl:
		c.analyzeClassDecl(node, valueScope, types)
	case *parser.TraitDecl:
		c.analyzeTraitDecl(node, valueScope, types)
	case *parser.ProtocolDecl:
		c.analyzeProtocolDecl(node, valueScope, types)
	case *parser.ActorDecl:
		c.analyzeActorDecl(node, valueScope, types)
	case *parser.ModuleDecl:
		moduleScope := newScope(valueScope)
		c.analyzeDecls(node.Decls, moduleScope, types, ctx)
	case *parser.ImportDecl, *parser.ImportFromDecl, *parser.RequireDecl:
		return
	}
}

func (c *checker) analyzeClassDecl(node *parser.ClassDecl, valueScope *scope, types *typeScope) {
	c.validateClassRelationships(node)

	classScope := newScope(valueScope)
	for _, iv := range node.InstanceVars {
		resolved := c.resolveType(iv.TypeAnno, node.Pos(), types)
		if resolved != typeInvalid {
			classScope.define(iv.Name, resolved)
		}
	}
	for i := range node.Methods {
		method := node.Methods[i]
		selfType := TypeName(node.Name)
		if method.IsClassFunc {
			selfType = classObjectTypeName(node.Name)
		}
		c.analyzeMethod(&method, classScope, types, selfType)
	}

	c.validateRequiredTraitMethods(node)
	c.validateRequiredProtocolMethods(node)
}

func (c *checker) analyzeTraitDecl(node *parser.TraitDecl, valueScope *scope, types *typeScope) {
	for i := range node.RequiredMethods {
		method := node.RequiredMethods[i]
		c.analyzeMethod(&method, valueScope, types, traitSelfTypeName(node.Name))
	}
	for i := range node.ProvidedMethods {
		method := node.ProvidedMethods[i]
		c.analyzeMethod(&method, valueScope, types, traitSelfTypeName(node.Name))
	}
}

func (c *checker) analyzeProtocolDecl(node *parser.ProtocolDecl, valueScope *scope, types *typeScope) {
	c.validateProtocolRelationships(node)
	for i := range node.Methods {
		method := node.Methods[i]
		c.analyzeMethod(&method, valueScope, types, TypeName(node.Name))
	}
}

func (c *checker) analyzeActorDecl(node *parser.ActorDecl, valueScope *scope, types *typeScope) {
	actorScope := newScope(valueScope)
	for _, iv := range node.InstanceVars {
		resolved := c.resolveType(iv.TypeAnno, node.Pos(), types)
		actual := typeUnknown
		if iv.Value != nil {
			actual = c.inferExprType(iv.Value, actorScope, types, context{selfType: TypeName(node.Name)})
			if !c.isAssignable(resolved, actual, nil) {
				c.addDiagnostic(iv.Value.Pos(), fmt.Sprintf("cannot assign %s to %s", displayTypeName(actual), displayTypeName(resolved)))
			}
		}

		bindingType := resolved
		if bindingType == typeInvalid {
			bindingType = TypeDynamic
		}
		if iv.TypeAnno == "" {
			bindingType = actual
			if bindingType == typeUnknown {
				bindingType = TypeDynamic
			}
		}
		actorScope.define(iv.Name, bindingType)
	}

	for i := range node.Methods {
		method := node.Methods[i]
		c.analyzeMethod(&method, actorScope, types, TypeName(node.Name))
	}
}

func (c *checker) analyzeMethod(node *parser.MethodDecl, valueScope *scope, types *typeScope, selfType TypeName) {
	methodScope := newScope(valueScope)
	methodCtx := context{selfType: selfType}
	if node.ReturnType != "" {
		methodCtx.returnType = c.resolveType(node.ReturnType, node.Pos(), types)
	}

	for _, param := range node.Params {
		paramType := TypeDynamic
		if param.TypeAnno != "" {
			paramType = c.resolveType(param.TypeAnno, node.Pos(), types)
			if paramType == typeInvalid {
				paramType = TypeDynamic
			}
			if param.Default != nil {
				defaultType := c.inferExprType(param.Default, methodScope, types, methodCtx)
				if !c.isAssignable(paramType, defaultType, nil) {
					c.addDiagnostic(
						param.Default.Pos(),
						fmt.Sprintf("default value for parameter %q cannot assign %s to %s", param.Name, displayTypeName(defaultType), param.TypeAnno),
					)
				}
			}
		}

		methodScope.defineParam(param.Name, paramType)
	}

	bodyScope := newScope(methodScope)
	c.analyzeStmtList(node.Body, bodyScope, types, methodCtx)
	c.reportUnusedBindings(bodyScope)
}

func isTerminating(stmt parser.Stmt) bool {
	switch stmt.(type) {
	case *parser.ReturnStmt, *parser.ThrowStmt:
		return true
	}
	return false
}

func (c *checker) analyzeStmtList(stmts []parser.Stmt, valueScope *scope, types *typeScope, ctx context) {
	for i, stmt := range stmts {
		c.analyzeStmt(stmt, valueScope, types, ctx)
		if isTerminating(stmt) && i+1 < len(stmts) {
			c.addDiagnosticWithSeverity(stmts[i+1].Pos(), SeverityWarning, "unreachable code")
			return
		}
	}
}

func (c *checker) analyzeStmt(stmt parser.Stmt, valueScope *scope, types *typeScope, ctx context) {
	switch node := stmt.(type) {
	case *parser.LetDecl:
		c.analyzeBinding(node.Name, node.TypeAnno, node.Value, node.Pos(), valueScope, types, ctx)
	case *parser.VarDecl:
		c.analyzeBinding(node.Name, node.TypeAnno, node.Value, node.Pos(), valueScope, types, ctx)
	case *parser.ExprStmt:
		c.inferExprType(node.Expr, valueScope, types, ctx)
	case *parser.AssignStmt:
		c.analyzeAssignment(node, valueScope, types, ctx)
	case *parser.ReturnStmt:
		c.analyzeReturn(node, valueScope, types, ctx)
	case *parser.IfStmt:
		c.inferExprType(node.Condition, valueScope, types, ctx)
		thenScope := newScope(valueScope)
		c.analyzeStmtList(node.Then, thenScope, types, ctx)
		c.reportUnusedBindings(thenScope)
		elseScope := newScope(valueScope)
		c.analyzeStmtList(node.Else, elseScope, types, ctx)
		c.reportUnusedBindings(elseScope)
	case *parser.WhileStmt:
		c.inferExprType(node.Condition, valueScope, types, ctx)
		bodyScope := newScope(valueScope)
		c.analyzeStmtList(node.Body, bodyScope, types, ctx)
		c.reportUnusedBindings(bodyScope)
	case *parser.ForStmt:
		c.inferExprType(node.Collection, valueScope, types, ctx)
		childScope := newScope(valueScope)
		childScope.define(node.VarName, TypeDynamic)
		c.analyzeStmtList(node.Body, childScope, types, ctx)
		c.reportUnusedBindings(childScope)
	case *parser.ThrowStmt:
		c.inferExprType(node.Value, valueScope, types, ctx)
	case *parser.TryStmt:
		tryScope := newScope(valueScope)
		c.analyzeStmtList(node.Body, tryScope, types, ctx)
		c.reportUnusedBindings(tryScope)
		catchScope := newScope(valueScope)
		if node.CatchName != "" {
			catchScope.define(node.CatchName, TypeDynamic)
		}
		c.analyzeStmtList(node.CatchBody, catchScope, types, ctx)
		c.reportUnusedBindings(catchScope)
		finalScope := newScope(valueScope)
		c.analyzeStmtList(node.FinalBody, finalScope, types, ctx)
		c.reportUnusedBindings(finalScope)
	}
}

func (c *checker) analyzeBinding(
	name string,
	typeAnno string,
	value parser.Expr,
	pos lexer.Position,
	valueScope *scope,
	types *typeScope,
	ctx context,
) {
	resolved := TypeDynamic
	if typeAnno != "" {
		resolved = c.resolveType(typeAnno, pos, types)
		if resolved == typeInvalid {
			resolved = TypeDynamic
		}
	}

	actual := typeUnknown
	if value != nil {
		actual = c.inferExprType(value, valueScope, types, ctx)
	}

	if typeAnno != "" && !c.isAssignable(resolved, actual, nil) {
		c.addDiagnostic(pos, fmt.Sprintf("cannot assign %s to %s", displayTypeName(actual), typeAnno))
	}

	bindingType := resolved
	if typeAnno == "" {
		bindingType = actual
		if bindingType == typeUnknown {
			bindingType = TypeDynamic
		}
	}
	valueScope.defineWithPos(name, bindingType, pos)
}

func (c *checker) analyzeAssignment(node *parser.AssignStmt, valueScope *scope, types *typeScope, ctx context) {
	actual := c.inferExprType(node.Value, valueScope, types, ctx)

	switch target := node.Target.(type) {
	case *parser.Ident:
		expected, ok := valueScope.lookup(target.Name)
		if ok && !c.isAssignable(expected, actual, nil) {
			c.addDiagnostic(node.Pos(), fmt.Sprintf("cannot assign %s to %s", displayTypeName(actual), displayTypeName(expected)))
		}
	case *parser.MessageSend:
		c.inferExprType(target, valueScope, types, ctx)
	default:
		return
	}
}

func (c *checker) analyzeReturn(node *parser.ReturnStmt, valueScope *scope, types *typeScope, ctx context) {
	if node.Value != nil {
		actual := c.inferExprType(node.Value, valueScope, types, ctx)
		if ctx.returnType != "" && !c.isAssignable(ctx.returnType, actual, nil) {
			c.addDiagnostic(node.Pos(), fmt.Sprintf("cannot return %s from %s function", displayTypeName(actual), displayTypeName(ctx.returnType)))
		}
		return
	}

	if ctx.returnType != "" && !c.isAssignable(ctx.returnType, TypeNil, nil) {
		c.addDiagnostic(node.Pos(), fmt.Sprintf("cannot return %s from %s function", displayTypeName(TypeNil), displayTypeName(ctx.returnType)))
	}
}

func (c *checker) inferExprType(expr parser.Expr, valueScope *scope, types *typeScope, ctx context) TypeName {
	switch node := expr.(type) {
	case *parser.IntLit:
		return TypeInteger
	case *parser.FloatLit:
		return TypeFloat
	case *parser.StringLit, *parser.InterpolatedString:
		return TypeString
	case *parser.BoolLit:
		return TypeBool
	case *parser.NilLit:
		return TypeNil
	case *parser.SymbolLit:
		return TypeSymbol
	case *parser.ArrayLit:
		for _, elem := range node.Elements {
			c.inferExprType(elem, valueScope, types, ctx)
		}
		return TypeArray
	case *parser.DictLit:
		for _, entry := range node.Entries {
			c.inferExprType(entry.Key, valueScope, types, ctx)
			c.inferExprType(entry.Value, valueScope, types, ctx)
		}
		return TypeDict
	case *parser.RangeLit:
		c.inferExprType(node.Start, valueScope, types, ctx)
		c.inferExprType(node.End, valueScope, types, ctx)
		return TypeRange
	case *parser.Ident:
		if typ, ok := valueScope.lookup(node.Name); ok {
			return typ
		}
		return typeUnknown
	case *parser.SelfExpr:
		if ctx.selfType != "" {
			return ctx.selfType
		}
		return TypeDynamic
	case *parser.ParenExpr:
		return c.inferExprType(node.Inner, valueScope, types, ctx)
	case *parser.UnaryExpr:
		return c.inferUnaryExprType(node, valueScope, types, ctx)
	case *parser.BinaryExpr:
		return c.inferBinaryExprType(node, valueScope, types, ctx)
	case *parser.BlockLit:
		c.analyzeStmtList(node.Body, newScope(valueScope), types, ctx)
		return TypeBlock
	case *parser.MessageSend:
		return c.inferMessageSendType(node, valueScope, types, ctx)
	case *parser.CascadeExpr:
		return c.inferCascadeExprType(node, valueScope, types, ctx)
	case *parser.MatchExpr:
		return c.inferMatchExprType(node, valueScope, types, ctx)
	case *parser.SpawnExpr:
		c.inferExprType(node.Value, valueScope, types, ctx)
		return TypeFuture
	case *parser.AwaitExpr:
		valueType := c.inferExprType(node.Value, valueScope, types, ctx)
		if valueType != TypeFuture && valueType != TypeDynamic && valueType != typeUnknown {
			c.addDiagnostic(node.Pos(), fmt.Sprintf("await expects Future, got %s", displayTypeName(valueType)))
		}
		return TypeDynamic
	case *parser.PipeExpr:
		c.inferExprType(node.Left, valueScope, types, ctx)
		c.inferExprType(node.Right, valueScope, types, ctx)
		return TypeDynamic
	default:
		return TypeDynamic
	}
}

func (c *checker) inferMatchExprType(node *parser.MatchExpr, valueScope *scope, types *typeScope, ctx context) TypeName {
	c.inferExprType(node.Subject, valueScope, types, ctx)
	for _, matchCase := range node.Cases {
		caseScope := newScope(valueScope)
		if matchCase.Binding != "" {
			bindingType := TypeDynamic
			if matchCase.BindingType != "" {
				bindingType = c.resolveType(matchCase.BindingType, node.Pos(), types)
				if bindingType == typeInvalid {
					bindingType = TypeDynamic
				}
			}
			caseScope.define(matchCase.Binding, bindingType)
		}
		c.analyzeStmtList(matchCase.Body, caseScope, types, ctx)
	}
	c.analyzeStmtList(node.ElseBody, newScope(valueScope), types, ctx)
	return TypeDynamic
}

func (c *checker) inferUnaryExprType(node *parser.UnaryExpr, valueScope *scope, types *typeScope, ctx context) TypeName {
	operand := c.inferExprType(node.Operand, valueScope, types, ctx)
	switch node.Op {
	case "!":
		return TypeBool
	case "-":
		if isNumericType(operand) {
			return operand
		}
		return TypeDynamic
	default:
		return TypeDynamic
	}
}

func (c *checker) inferBinaryExprType(node *parser.BinaryExpr, valueScope *scope, types *typeScope, ctx context) TypeName {
	left := c.inferExprType(node.Left, valueScope, types, ctx)
	right := c.inferExprType(node.Right, valueScope, types, ctx)

	switch node.Op {
	case "&&", "||", "==", "!=", "<", ">", "<=", ">=":
		return TypeBool
	case "++":
		if left == TypeString && right == TypeString {
			return TypeString
		}
		if left == TypeString || right == TypeString {
			return TypeString
		}
		return TypeDynamic
	case "+", "-", "*", "/", "%":
		return numericResultType(left, right)
	default:
		return TypeDynamic
	}
}

func (c *checker) inferMessageSendType(node *parser.MessageSend, valueScope *scope, types *typeScope, ctx context) TypeName {
	argTypes := make([]TypeName, len(node.Args))
	for i, arg := range node.Args {
		argTypes[i] = c.inferExprType(arg, valueScope, types, ctx)
	}

	if node.Receiver == nil {
		callableType, ok := valueScope.lookup(node.Selector)
		if !ok || callableType == TypeDynamic || callableType == typeUnknown {
			return TypeDynamic
		}
		sig, ok := c.lookupMethod(callableType, "call", nil)
		if !ok {
			c.addDiagnostic(node.Pos(), fmt.Sprintf("%s is not callable", displayTypeName(callableType)))
			return TypeDynamic
		}
		return c.validateMethodCall(displayTypeName(callableType), callableType, "call", sig, argTypes, node.Pos(), types)
	}

	receiverType := c.inferExprType(node.Receiver, valueScope, types, ctx)
	return c.inferSendOnReceiverType(node, receiverType, argTypes, types)
}

func (c *checker) inferCascadeExprType(node *parser.CascadeExpr, valueScope *scope, types *typeScope, ctx context) TypeName {
	receiverType := c.inferExprType(node.Receiver, valueScope, types, ctx)
	if len(node.Messages) == 0 {
		return receiverType
	}

	resultType := TypeDynamic
	for i := range node.Messages {
		argTypes := make([]TypeName, len(node.Messages[i].Args))
		for j, arg := range node.Messages[i].Args {
			argTypes[j] = c.inferExprType(arg, valueScope, types, ctx)
		}
		resultType = c.inferSendOnReceiverType(&node.Messages[i], receiverType, argTypes, types)
	}
	return resultType
}

func (c *checker) inferSendOnReceiverType(node *parser.MessageSend, receiverType TypeName, argTypes []TypeName, types *typeScope) TypeName {
	if node.NilSafe && receiverType == TypeNil {
		return TypeNil
	}

	if receiverType == TypeDynamic || receiverType == typeUnknown {
		return TypeDynamic
	}

	if c.isModuleType(receiverType) {
		memberType, ok := c.lookupMember(receiverType, node.Selector)
		if ok {
			if node.HasParens || len(argTypes) > 0 {
				sig, ok := c.lookupMethod(memberType, "call", nil)
				if !ok {
					c.addDiagnostic(node.Pos(), fmt.Sprintf("%s member %q is not callable", displayTypeName(receiverType), node.Selector))
					return TypeDynamic
				}
				return c.validateMethodCall(displayTypeName(memberType), memberType, "call", sig, argTypes, node.Pos(), types)
			}
			return memberType
		}
	}

	sig, ok := c.lookupMethod(receiverType, node.Selector, nil)
	if !ok {
		c.addDiagnostic(node.Pos(), fmt.Sprintf("%s does not understand %q", displayTypeName(receiverType), node.Selector))
		return TypeDynamic
	}

	return c.validateMethodCall(displayTypeName(receiverType), receiverType, node.Selector, sig, argTypes, node.Pos(), types)
}

func (c *checker) resolveType(name string, pos lexer.Position, types *typeScope) TypeName {
	if name == "" {
		return TypeDynamic
	}
	if types.has(name) {
		return TypeName(name)
	}

	c.addDiagnostic(pos, fmt.Sprintf("unknown type %q", name))
	return typeInvalid
}

func (c *checker) resolveTypeQuiet(name string, types *typeScope) TypeName {
	if name == "" {
		return TypeDynamic
	}
	if types.has(name) {
		return TypeName(name)
	}
	return typeInvalid
}

func (c *checker) validateClassRelationships(node *parser.ClassDecl) {
	if node.Superclass != "" {
		name := TypeName(node.Superclass)
		switch {
		case c.isTraitName(name):
		case c.isClassName(name), isBuiltinClassType(name):
		case c.hasNamedType(name):
			c.addDiagnostic(node.Pos(), fmt.Sprintf("%q is not a class or trait", node.Superclass))
		default:
			c.addDiagnostic(node.Pos(), fmt.Sprintf("unknown superclass %q", node.Superclass))
		}
	}

	for _, traitName := range node.Traits {
		name := TypeName(traitName)
		switch {
		case c.isTraitName(name):
		case c.hasNamedType(name):
			c.addDiagnostic(node.Pos(), fmt.Sprintf("%q is not a trait", traitName))
		default:
			c.addDiagnostic(node.Pos(), fmt.Sprintf("unknown trait %q", traitName))
		}
	}

	for _, protocolName := range node.Protocols {
		name := TypeName(protocolName)
		switch {
		case c.isProtocolName(name):
		case c.hasNamedType(name):
			c.addDiagnostic(node.Pos(), fmt.Sprintf("%q is not a protocol", protocolName))
		default:
			c.addDiagnostic(node.Pos(), fmt.Sprintf("unknown protocol %q", protocolName))
		}
	}
}

func (c *checker) validateProtocolRelationships(node *parser.ProtocolDecl) {
	for _, protocolName := range node.Protocols {
		name := TypeName(protocolName)
		switch {
		case c.isProtocolName(name):
		case c.hasNamedType(name):
			c.addDiagnostic(node.Pos(), fmt.Sprintf("%q is not a protocol", protocolName))
		default:
			c.addDiagnostic(node.Pos(), fmt.Sprintf("unknown protocol %q", protocolName))
		}
	}
}

func (c *checker) validateRequiredTraitMethods(node *parser.ClassDecl) {
	info, ok := c.classes[TypeName(node.Name)]
	if !ok {
		return
	}

	for _, traitName := range info.traits {
		trait, ok := c.traits[traitName]
		if !ok {
			continue
		}
		for _, selector := range trait.required {
			if _, found := c.lookupMethod(TypeName(node.Name), selector, nil); !found {
				c.addDiagnostic(
					node.Pos(),
					fmt.Sprintf("class %q does not implement required method %q from trait %q", node.Name, selector, traitName),
				)
			}
		}
	}
}

func (c *checker) validateRequiredProtocolMethods(node *parser.ClassDecl) {
	info, ok := c.classes[TypeName(node.Name)]
	if !ok {
		return
	}

	for _, protocolName := range info.protocols {
		for selector, requiredSig := range c.protocolMethodSet(protocolName) {
			actualSig, found := c.lookupMethod(TypeName(node.Name), selector, nil)
			if !found {
				c.addDiagnostic(
					node.Pos(),
					fmt.Sprintf("class %q does not implement required method %q from protocol %q", node.Name, selector, protocolName),
				)
				continue
			}
			if !c.protocolMethodCompatible(actualSig, requiredSig, nil) {
				c.addDiagnostic(
					node.Pos(),
					fmt.Sprintf("class %q method %q does not satisfy protocol %q", node.Name, selector, protocolName),
				)
			}
		}
	}
}

func (c *checker) addDiagnosticWithSeverity(pos lexer.Position, severity Severity, message string) {
	c.diagnostics = append(c.diagnostics, Diagnostic{
		Pos:      pos,
		Message:  message,
		Severity: severity,
	})
}

func (c *checker) addDiagnostic(pos lexer.Position, message string) {
	c.addDiagnosticWithSeverity(pos, SeverityError, message)
}

// isAssignable reports whether a value of type actual is assignable to a
// slot expecting expected. visited tracks in-flight protocol-conformance
// checks to break recursion through self-referencing protocols; pass nil
// for a fresh call and the map is created on demand.
func (c *checker) isAssignable(expected TypeName, actual TypeName, visited map[protocolConformanceKey]struct{}) bool {
	if visited == nil {
		visited = make(map[protocolConformanceKey]struct{})
	}
	switch {
	case expected == typeInvalid || actual == typeInvalid:
		return true
	case expected == TypeDynamic || actual == TypeDynamic || actual == typeUnknown:
		return true
	case expected == actual:
		return true
	case c.isProtocolName(expected) && c.conformsToProtocol(actual, expected, visited):
		return true
	case expected == TypeNumber && isNumericType(actual):
		return true
	case expected == TypeCollection && (actual == TypeArray || actual == TypeDict || actual == TypeRange):
		return true
	case expected == TypeIterable && (actual == TypeArray || actual == TypeRange):
		return true
	case expected == TypeSelector && (actual == TypeSymbol || actual == TypeString):
		return true
	default:
		return false
	}
}

// conformsToProtocol reports whether actual satisfies the given protocol.
// visited breaks recursive self-referencing protocols; pass nil to start.
func (c *checker) conformsToProtocol(actual TypeName, protocol TypeName, visited map[protocolConformanceKey]struct{}) bool {
	if visited == nil {
		visited = make(map[protocolConformanceKey]struct{})
	}
	if actual == protocol {
		return true
	}

	key := protocolConformanceKey{actual: actual, protocol: protocol}
	if _, seen := visited[key]; seen {
		return true
	}
	visited[key] = struct{}{}

	if className, ok := c.instanceTypeForClassObject(actual); ok {
		actual = className
	}
	if c.protocolExtends(actual, protocol, make(map[TypeName]struct{})) {
		return true
	}

	info, ok := c.classes[actual]
	if !ok {
		return false
	}
	for _, declared := range info.protocols {
		if declared == protocol || c.protocolExtends(declared, protocol, make(map[TypeName]struct{})) {
			return true
		}
	}

	methods := c.protocolMethodSet(protocol)
	for selector, requiredSig := range methods {
		actualSig, found := c.lookupMethod(actual, selector, nil)
		if !found {
			return false
		}
		if !c.protocolMethodCompatible(actualSig, requiredSig, visited) {
			return false
		}
	}
	return true
}

// protocolMethodCompatible reports whether actual's signature can stand in
// for the protocol's required signature. visited breaks recursive protocol
// return-type checks; pass nil to start.
func (c *checker) protocolMethodCompatible(actual methodSignature, required methodSignature, visited map[protocolConformanceKey]struct{}) bool {
	if visited == nil {
		visited = make(map[protocolConformanceKey]struct{})
	}
	if actual.anyArity != required.anyArity {
		return false
	}
	if required.anyArity {
		return c.protocolReturnCompatible(actual.result, required.result, visited)
	}

	for _, requiredCase := range required.cases {
		actualCase, ok := actual.matchingCase(len(requiredCase.params))
		if !ok {
			return false
		}
		for i, requiredParam := range requiredCase.params {
			if !protocolParamCompatible(actualCase.params[i], requiredParam) {
				return false
			}
		}
		if !c.protocolReturnCompatible(actualCase.result, requiredCase.result, visited) {
			return false
		}
	}

	return true
}

func protocolParamCompatible(actual TypeName, required TypeName) bool {
	switch {
	case required == TypeDynamic:
		return actual == TypeDynamic
	case actual == required:
		return true
	case actual == TypeDynamic:
		return true
	case actual == TypeNumber && isNumericType(required):
		return true
	case actual == TypeCollection && (required == TypeArray || required == TypeDict || required == TypeRange):
		return true
	case actual == TypeIterable && (required == TypeArray || required == TypeRange):
		return true
	default:
		return false
	}
}

// protocolReturnCompatible reports whether a method's actual return type
// satisfies a protocol's required return type. visited propagates the
// outer conformance chain; pass nil to start.
func (c *checker) protocolReturnCompatible(actual TypeName, required TypeName, visited map[protocolConformanceKey]struct{}) bool {
	if required == TypeDynamic {
		return true
	}
	if actual == TypeDynamic {
		return false
	}
	return c.isAssignable(required, actual, visited)
}

func isNumericType(typ TypeName) bool {
	return typ == TypeInteger || typ == TypeFloat || typ == TypeNumber
}

func numericResultType(left TypeName, right TypeName) TypeName {
	switch {
	case left == typeUnknown || right == typeUnknown:
		return TypeDynamic
	case left == TypeDynamic || right == TypeDynamic:
		return TypeDynamic
	case left == TypeFloat && right == TypeFloat:
		return TypeFloat
	case left == TypeInteger && right == TypeInteger:
		return TypeInteger
	case isNumericType(left) && isNumericType(right):
		return TypeNumber
	default:
		return TypeDynamic
	}
}

func (c *checker) canMergeBuiltinMethods(typ TypeName) bool {
	switch typ {
	case TypeInteger, TypeFloat, TypeArray, TypeRange:
		return true
	default:
		return false
	}
}

func (c *checker) registerMethod(receiverType TypeName, selector string, sig methodSignature) {
	if c.methods[receiverType] == nil {
		c.methods[receiverType] = make(map[string]methodSignature)
	}
	c.methods[receiverType][selector] = sig
}

// lookupMethod resolves a method selector against the receiver's own table,
// its protocols, its trait mixins, and up through its superclass chain.
// visited breaks cycles in the superclass/protocol graph; pass nil to start.
func (c *checker) lookupMethod(receiverType TypeName, selector string, visited map[TypeName]struct{}) (methodSignature, bool) {
	if visited == nil {
		visited = make(map[TypeName]struct{})
	}
	if _, seen := visited[receiverType]; seen {
		return methodSignature{}, false
	}
	visited[receiverType] = struct{}{}

	if signatures, ok := c.methods[receiverType]; ok {
		if sig, ok := signatures[selector]; ok {
			return sig, true
		}
	}

	if sig, ok := c.lookupProtocolMethod(receiverType, selector, visited); ok {
		return sig, true
	}

	if className, ok := c.instanceTypeForClassObject(receiverType); ok {
		info, ok := c.classes[className]
		if !ok || info.superclass == "" {
			return methodSignature{}, false
		}
		return c.lookupMethod(classObjectTypeName(string(info.superclass)), selector, visited)
	}

	info, ok := c.classes[receiverType]
	if !ok {
		return methodSignature{}, false
	}

	for _, traitName := range info.traits {
		trait, ok := c.traits[traitName]
		if !ok {
			continue
		}
		if sig, ok := trait.provided[selector]; ok {
			return sig, true
		}
	}

	if info.superclass != "" {
		return c.lookupMethod(info.superclass, selector, visited)
	}

	return methodSignature{}, false
}

func (c *checker) lookupMember(receiverType TypeName, selector string) (TypeName, bool) {
	members, ok := c.members[receiverType]
	if !ok {
		return typeUnknown, false
	}
	memberType, ok := members[selector]
	return memberType, ok
}

func (c *checker) validateMethodCall(
	receiver string,
	receiverType TypeName,
	selector string,
	sig methodSignature,
	argTypes []TypeName,
	pos lexer.Position,
	types *typeScope,
) TypeName {
	if !sig.acceptsArity(len(argTypes)) {
		c.addDiagnostic(
			pos,
			fmt.Sprintf("%s %q expects %s, got %d", receiver, selector, sig.arityMessage(), len(argTypes)),
		)
		return c.methodReturnType(sig, receiverType, len(argTypes), types)
	}

	if sig.anyArity {
		return c.methodReturnType(sig, receiverType, len(argTypes), types)
	}

	candidate, ok := sig.matchingCase(len(argTypes))
	if !ok {
		return c.methodReturnType(sig, receiverType, len(argTypes), types)
	}

	for i, actual := range argTypes {
		expected := candidate.params[i]
		if !c.isAssignable(expected, actual, nil) {
			c.addDiagnostic(
				pos,
				fmt.Sprintf("%s %q argument %d expects %s, got %s", receiver, selector, i+1, displayTypeName(expected), displayTypeName(actual)),
			)
		}
	}

	return c.methodReturnType(sig, receiverType, len(argTypes), types)
}

func (c *checker) methodReturnType(sig methodSignature, receiverType TypeName, arity int, types *typeScope) TypeName {
	if sig.anyArity {
		if sig.result == "" {
			return TypeDynamic
		}
		return c.resolveReturnType(sig.result, receiverType, types)
	}

	candidate, ok := sig.matchingCase(arity)
	if !ok {
		return TypeDynamic
	}

	return c.resolveReturnType(candidate.result, receiverType, types)
}

func (c *checker) resolveReturnType(result TypeName, receiverType TypeName, types *typeScope) TypeName {
	if result == "" {
		return TypeDynamic
	}
	if result == typeSelfReturn {
		return c.selfReturnType(receiverType)
	}
	if types != nil && types.has(string(result)) {
		return result
	}
	switch result {
	case TypeDynamic, TypeNumber, TypeInteger, TypeFloat, TypeString, TypeBool, TypeNil, TypeSymbol, TypeSelector, TypeMessage, TypeArray, TypeDict, TypeRange, TypeBlock, TypeFuture, TypeActor, TypeModule, TypeFileStream, TypeCollection, TypeIterable:
		return result
	default:
		return TypeDynamic
	}
}

func (c *checker) lookupProtocolMethod(protocolType TypeName, selector string, visited map[TypeName]struct{}) (methodSignature, bool) {
	info, ok := c.protocols[protocolType]
	if !ok {
		return methodSignature{}, false
	}
	if sig, ok := info.methods[selector]; ok {
		return sig, true
	}
	for _, parent := range info.protocols {
		sig, ok := c.lookupMethod(parent, selector, visited)
		if ok {
			return sig, true
		}
	}
	return methodSignature{}, false
}

func (c *checker) protocolMethodSet(protocolType TypeName) map[string]methodSignature {
	return c.protocolMethodSetWithVisited(protocolType, make(map[TypeName]struct{}))
}

func (c *checker) protocolMethodSetWithVisited(protocolType TypeName, visited map[TypeName]struct{}) map[string]methodSignature {
	if _, seen := visited[protocolType]; seen {
		return map[string]methodSignature{}
	}
	visited[protocolType] = struct{}{}

	info, ok := c.protocols[protocolType]
	if !ok {
		return map[string]methodSignature{}
	}

	methods := make(map[string]methodSignature)
	for _, parent := range info.protocols {
		for selector, sig := range c.protocolMethodSetWithVisited(parent, visited) {
			methods[selector] = sig
		}
	}
	for selector, sig := range info.methods {
		methods[selector] = sig
	}
	return methods
}

func (c *checker) protocolExtends(actual TypeName, target TypeName, visited map[TypeName]struct{}) bool {
	if actual == target {
		return true
	}
	if _, seen := visited[actual]; seen {
		return false
	}
	visited[actual] = struct{}{}

	info, ok := c.protocols[actual]
	if !ok {
		return false
	}
	for _, parent := range info.protocols {
		if c.protocolExtends(parent, target, visited) {
			return true
		}
	}
	return false
}

func (c *checker) selfReturnType(receiverType TypeName) TypeName {
	if receiverType == "" {
		return TypeDynamic
	}
	if instanceType, ok := c.instanceTypeForClassObject(receiverType); ok {
		return instanceType
	}
	return receiverType
}

func displayTypeName(typ TypeName) string {
	name := string(typ)
	switch {
	case strings.HasPrefix(name, "$callable:"):
		return strings.TrimPrefix(name, "$callable:")
	case strings.HasPrefix(name, "$module:"):
		return strings.TrimPrefix(name, "$module:")
	case strings.HasPrefix(name, "$class:"):
		return strings.TrimPrefix(name, "$class:")
	case strings.HasPrefix(name, "$traitself:"):
		return strings.TrimPrefix(name, "$traitself:")
	default:
		return name
	}
}

func (c *checker) isModuleType(typ TypeName) bool {
	return strings.HasPrefix(string(typ), "$module:")
}

func (c *checker) isClassName(name TypeName) bool {
	return c.typeKinds[name] == typeKindClass
}

func (c *checker) isTraitName(name TypeName) bool {
	return c.typeKinds[name] == typeKindTrait
}

func (c *checker) isProtocolName(name TypeName) bool {
	return c.typeKinds[name] == typeKindProtocol
}

func (c *checker) hasNamedType(name TypeName) bool {
	_, ok := c.typeKinds[name]
	return ok
}

func (c *checker) instanceTypeForClassObject(receiverType TypeName) (TypeName, bool) {
	name := displayTypeName(receiverType)
	for className, info := range c.classes {
		if info.classObjectType == receiverType {
			return className, true
		}
	}
	if receiverType == classObjectTypeName(name) && (c.isClassName(TypeName(name)) || isBuiltinClassType(TypeName(name))) {
		return TypeName(name), true
	}
	return typeUnknown, false
}

func appendUniqueType(types []TypeName, name TypeName) []TypeName {
	for _, existing := range types {
		if existing == name {
			return types
		}
	}
	return append(types, name)
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func isBuiltinClassType(name TypeName) bool {
	switch name {
	case TypeInteger, TypeFloat, TypeString, TypeBool, TypeNil, TypeSymbol, TypeArray, TypeDict, TypeRange, TypeBlock, TypeFuture, TypeFileStream:
		return true
	default:
		return false
	}
}
