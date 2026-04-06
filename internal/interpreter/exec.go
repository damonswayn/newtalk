package interpreter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// execDecl executes a top-level declaration.
func (interp *Interpreter) execDecl(decl parser.Decl, env *runtime.Env) error {
	switch node := decl.(type) {
	case *parser.LetDecl:
		if env.IsDefined(node.Name) {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("variable %q already defined in this scope", node.Name)}
		}
		// Recursive block fix: define a placeholder first so the block
		// can reference itself via the variable name, then overwrite.
		if _, isBlock := node.Value.(*parser.BlockLit); isBlock {
			env.Define(node.Name, runtime.NtNilValue, false)
			val, err := interp.eval(node.Value, env)
			if err != nil {
				return err
			}
			env.Define(node.Name, val, false) // overwrite placeholder
			return nil
		}
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		env.Define(node.Name, val, false)
		return nil

	case *parser.VarDecl:
		if env.IsDefined(node.Name) {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("variable %q already defined in this scope", node.Name)}
		}
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		env.Define(node.Name, val, true)
		return nil

	case *parser.MethodDecl:
		params := node.Params
		body := node.Body
		definingEnv := env
		declPos := node.Pos()
		fnName := node.Selector
		fn := runtime.NewBuiltinFunc(node.Selector, func(args []runtime.Object) (runtime.Object, error) {
			if pushErr := interp.pushFrame(fnName, declPos); pushErr != nil {
				return nil, pushErr
			}
			childEnv := runtime.NewEnv(definingEnv)
			childEnv.Define("self", runtime.NtNilValue, false)
			for i, param := range params {
				if i < len(args) {
					childEnv.Define(param.Name, args[i], false)
				} else if param.Default != nil {
					defVal, defErr := interp.eval(param.Default, childEnv)
					if defErr != nil {
						interp.popFrame()
						return nil, defErr
					}
					childEnv.Define(param.Name, defVal, false)
				} else {
					childEnv.Define(param.Name, runtime.NtNilValue, false)
				}
			}
			result, err := interp.execBody(body, childEnv)
			if err != nil {
				if re, ok := err.(*RuntimeError); ok && re.Stack == nil {
					re.Stack = interp.snapshotStack()
				}
			}
			interp.popFrame()
			return result, err
		})
		env.Define(node.Selector, fn, false)
		return nil

	case *parser.StmtDecl:
		return interp.execStmt(node.Stmt, env)

	case *parser.ClassDecl:
		return interp.execClassDecl(node, env)

	case *parser.TraitDecl:
		return interp.execTraitDecl(node, env)

	case *parser.ModuleDecl:
		mod := runtime.NewModule(node.Name)
		childEnv := runtime.NewEnv(env)
		for _, d := range node.Decls {
			if err := interp.execDecl(d, childEnv); err != nil {
				return err
			}
		}
		for name, val := range childEnv.AllBindings() {
			mod.Define(name, val)
		}
		env.Define(node.Name, mod, false)
		return nil

	case *parser.ImportDecl:
		segments := strings.Split(node.Path, ".")
		val, err := env.Get(segments[0])
		if err != nil {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("unknown module %q", segments[0])}
		}
		if len(segments) == 1 {
			env.Define(segments[0], val, false)
			return nil
		}
		current := val
		for _, seg := range segments[1:] {
			mod, ok := current.(*runtime.NtModule)
			if !ok {
				return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%q is not a module", seg)}
			}
			member, found := mod.Get(seg)
			if !found {
				return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("module %s has no member %q", mod.Name, seg)}
			}
			current = member
		}
		env.Define(segments[len(segments)-1], current, false)
		return nil

	case *parser.ImportFromDecl:
		// Load the file (same as require)
		requireNode := &parser.RequireDecl{Path: node.Path, DeclPos: node.DeclPos}
		if err := interp.execRequireDecl(requireNode); err != nil {
			return err
		}
		// Import each named path (same as regular import)
		for _, name := range node.Names {
			importNode := &parser.ImportDecl{Path: name, DeclPos: node.DeclPos}
			if err := interp.execDecl(importNode, env); err != nil {
				return err
			}
		}
		return nil

	case *parser.RequireDecl:
		return interp.execRequireDecl(node)

	case *parser.ActorDecl:
		return interp.execActorDecl(node, env)

	case *parser.ExportDecl:
		return interp.execDecl(node.Inner, env)

	default:
		return &RuntimeError{
			Pos:     decl.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", decl),
		}
	}
}

// execClassDecl evaluates a class declaration: resolves superclass, creates
// metaclass, registers methods, and defines the class in the environment.
func (interp *Interpreter) execClassDecl(node *parser.ClassDecl, env *runtime.Env) error {
	// Class reopening: if the class already exists, merge new methods.
	if existingVal, err := env.Get(node.Name); err == nil {
		if existingCls, ok := existingVal.(*runtime.NtClass); ok {
			return interp.reopenClass(existingCls, node, env)
		}
	}

	// Resolve superclass. If the name resolves to a trait instead of a class,
	// treat it as the first trait (no superclass).
	var super *runtime.NtClass
	allTraits := make([]string, 0, len(node.Traits)+1)
	if node.Superclass != "" {
		superVal, err := env.Get(node.Superclass)
		if err != nil {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("unknown superclass %q", node.Superclass)}
		}
		switch sv := superVal.(type) {
		case *runtime.NtClass:
			super = sv
		case *runtime.NtTrait:
			allTraits = append(allTraits, node.Superclass)
		default:
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%q is not a class or trait", node.Superclass)}
		}
	}
	allTraits = append(allTraits, node.Traits...)

	var superMeta *runtime.NtClass
	if super != nil {
		superMeta = super.MetaClass
	}
	meta := runtime.NewClass(node.Name+" metaclass", superMeta, nil)
	cls := runtime.NewClass(node.Name, super, meta)

	meta.Define("alloc", &runtime.NtMethod{
		Name: "alloc",
		Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
			return runtime.NewInstance(cls), nil
		},
	})

	definingEnv := env
	for i := range node.Methods {
		md := &node.Methods[i]
		methodParams := md.Params
		methodBody := md.Body
		methodDeclPos := md.Pos()
		methodFrameName := node.Name + "." + md.Selector

		ntMethod := &runtime.NtMethod{
			Name:   md.Selector,
			Source: parser.PrintMethodDecl(md),
			Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
				if pushErr := interp.pushFrame(methodFrameName, methodDeclPos); pushErr != nil {
					return nil, pushErr
				}
				childEnv := runtime.NewEnv(definingEnv)
				childEnv.Define("self", self, false)
				for j, param := range methodParams {
					if j < len(args) {
						childEnv.Define(param.Name, args[j], false)
					} else if param.Default != nil {
						defVal, defErr := interp.eval(param.Default, childEnv)
						if defErr != nil {
							interp.popFrame()
							return nil, defErr
						}
						childEnv.Define(param.Name, defVal, false)
					} else {
						childEnv.Define(param.Name, runtime.NtNilValue, false)
					}
				}
				result, err := interp.execBody(methodBody, childEnv)
				if err != nil {
					if re, ok := err.(*RuntimeError); ok && re.Stack == nil {
						re.Stack = interp.snapshotStack()
					}
				}
				interp.popFrame()
				return result, err
			},
		}

		if md.IsClassFunc {
			meta.Define(md.Selector, ntMethod)
		} else {
			cls.Define(md.Selector, ntMethod)
		}
	}

	// Mix in traits: copy provided methods (don't overwrite class-defined ones),
	// then verify all required methods are satisfied.
	for _, traitName := range allTraits {
		traitVal, err := env.Get(traitName)
		if err != nil {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("unknown trait %q", traitName)}
		}
		trait, ok := traitVal.(*runtime.NtTrait)
		if !ok {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%q is not a trait", traitName)}
		}
		for sel, method := range trait.ProvidedMethods {
			if _, exists := cls.Methods[sel]; !exists {
				cls.Define(sel, method)
			}
		}
		for _, required := range trait.RequiredMethods {
			if _, found := cls.Lookup(required); !found {
				return &RuntimeError{
					Pos:     node.Pos(),
					Message: fmt.Sprintf("class %q does not implement required method %q from trait %q", node.Name, required, traitName),
				}
			}
		}
		cls.Traits = append(cls.Traits, traitName)
	}

	env.Define(node.Name, cls, false)
	return nil
}

// reopenClass merges methods from a second class declaration into an existing
// class, allowing Ruby-style class reopening.
func (interp *Interpreter) reopenClass(cls *runtime.NtClass, node *parser.ClassDecl, env *runtime.Env) error {
	definingEnv := env
	for i := range node.Methods {
		md := &node.Methods[i]
		methodParams := md.Params
		methodBody := md.Body
		methodDeclPos := md.Pos()
		methodFrameName := node.Name + "." + md.Selector

		ntMethod := &runtime.NtMethod{
			Name:   md.Selector,
			Source: parser.PrintMethodDecl(md),
			Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
				if pushErr := interp.pushFrame(methodFrameName, methodDeclPos); pushErr != nil {
					return nil, pushErr
				}
				childEnv := runtime.NewEnv(definingEnv)
				childEnv.Define("self", self, false)
				for j, param := range methodParams {
					if j < len(args) {
						childEnv.Define(param.Name, args[j], false)
					} else if param.Default != nil {
						defVal, defErr := interp.eval(param.Default, childEnv)
						if defErr != nil {
							interp.popFrame()
							return nil, defErr
						}
						childEnv.Define(param.Name, defVal, false)
					} else {
						childEnv.Define(param.Name, runtime.NtNilValue, false)
					}
				}
				result, err := interp.execBody(methodBody, childEnv)
				if err != nil {
					if re, ok := err.(*RuntimeError); ok && re.Stack == nil {
						re.Stack = interp.snapshotStack()
					}
				}
				interp.popFrame()
				return result, err
			},
		}

		if md.IsClassFunc {
			if cls.MetaClass != nil {
				cls.MetaClass.Define(md.Selector, ntMethod)
			}
		} else {
			cls.Define(md.Selector, ntMethod)
		}
	}

	// Apply traits from the reopening declaration.
	allTraits := make([]string, 0)
	if node.Superclass != "" {
		superVal, err := env.Get(node.Superclass)
		if err == nil {
			if _, ok := superVal.(*runtime.NtTrait); ok {
				allTraits = append(allTraits, node.Superclass)
			}
		}
	}
	allTraits = append(allTraits, node.Traits...)

	for _, traitName := range allTraits {
		traitVal, err := env.Get(traitName)
		if err != nil {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("unknown trait %q", traitName)}
		}
		trait, ok := traitVal.(*runtime.NtTrait)
		if !ok {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%q is not a trait", traitName)}
		}
		for sel, method := range trait.ProvidedMethods {
			if _, exists := cls.Methods[sel]; !exists {
				cls.Define(sel, method)
			}
		}
		for _, required := range trait.RequiredMethods {
			if _, found := cls.Lookup(required); !found {
				return &RuntimeError{
					Pos:     node.Pos(),
					Message: fmt.Sprintf("class %q does not implement required method %q from trait %q", node.Name, required, traitName),
				}
			}
		}
		cls.Traits = append(cls.Traits, traitName)
	}

	return nil
}

// execTraitDecl evaluates a trait declaration: creates method closures for
// provided methods, collects required method selectors, and stores the trait.
func (interp *Interpreter) execTraitDecl(node *parser.TraitDecl, env *runtime.Env) error {
	trait := &runtime.NtTrait{
		Name:            node.Name,
		ProvidedMethods: make(map[string]*runtime.NtMethod),
	}

	definingEnv := env
	traitName := node.Name
	for i := range node.ProvidedMethods {
		md := &node.ProvidedMethods[i]
		methodParams := md.Params
		methodBody := md.Body
		methodDeclPos := md.Pos()
		methodFrameName := traitName + "." + md.Selector

		trait.ProvidedMethods[md.Selector] = &runtime.NtMethod{
			Name:   md.Selector,
			Source: parser.PrintMethodDecl(md),
			Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
				if pushErr := interp.pushFrame(methodFrameName, methodDeclPos); pushErr != nil {
					return nil, pushErr
				}
				childEnv := runtime.NewEnv(definingEnv)
				childEnv.Define("self", self, false)
				for j, param := range methodParams {
					if j < len(args) {
						childEnv.Define(param.Name, args[j], false)
					} else if param.Default != nil {
						defVal, defErr := interp.eval(param.Default, childEnv)
						if defErr != nil {
							interp.popFrame()
							return nil, defErr
						}
						childEnv.Define(param.Name, defVal, false)
					} else {
						childEnv.Define(param.Name, runtime.NtNilValue, false)
					}
				}
				result, err := interp.execBody(methodBody, childEnv)
				if err != nil {
					if re, ok := err.(*RuntimeError); ok && re.Stack == nil {
						re.Stack = interp.snapshotStack()
					}
				}
				interp.popFrame()
				return result, err
			},
		}
	}

	for i := range node.RequiredMethods {
		trait.RequiredMethods = append(trait.RequiredMethods, node.RequiredMethods[i].Selector)
	}

	env.Define(node.Name, trait, false)
	return nil
}

// execStmt executes a statement node.
func (interp *Interpreter) execStmt(stmt parser.Stmt, env *runtime.Env) error {
	switch node := stmt.(type) {
	case *parser.LetDecl:
		return interp.execDecl(node, env)

	case *parser.VarDecl:
		return interp.execDecl(node, env)

	case *parser.ExprStmt:
		_, err := interp.eval(node.Expr, env)
		return err

	case *parser.IfStmt:
		condVal, err := interp.eval(node.Condition, env)
		if err != nil {
			return err
		}
		if isTruthy(condVal) {
			childEnv := runtime.NewEnv(env)
			for _, s := range node.Then {
				if err := interp.execStmt(s, childEnv); err != nil {
					return err
				}
			}
		} else {
			childEnv := runtime.NewEnv(env)
			for _, s := range node.Else {
				if err := interp.execStmt(s, childEnv); err != nil {
					return err
				}
			}
		}
		return nil

	case *parser.WhileStmt:
		for {
			condVal, err := interp.eval(node.Condition, env)
			if err != nil {
				return err
			}
			if !isTruthy(condVal) {
				break
			}
			childEnv := runtime.NewEnv(env)
			for _, s := range node.Body {
				if err := interp.execStmt(s, childEnv); err != nil {
					return err
				}
			}
		}
		return nil

	case *parser.ForStmt:
		collVal, err := interp.eval(node.Collection, env)
		if err != nil {
			return err
		}
		iter, err := collVal.Send("iterator", nil)
		if err != nil {
			return &RuntimeError{
				Pos:     node.Pos(),
				Message: fmt.Sprintf("for-in requires an iterable (must respond to 'iterator'): %s", err.Error()),
			}
		}
		for {
			item, err := iter.Send("next", nil)
			if err != nil {
				return &RuntimeError{Pos: node.Pos(), Message: err.Error()}
			}
			if item == nil || item == runtime.NtNilValue {
				break
			}
			childEnv := runtime.NewEnv(env)
			childEnv.Define(node.VarName, item, false)
			for _, s := range node.Body {
				if err := interp.execStmt(s, childEnv); err != nil {
					return err
				}
			}
		}
		return nil

	case *parser.ReturnStmt:
		if node.Value == nil {
			return &ReturnSignal{Value: runtime.NtNilValue}
		}
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		return &ReturnSignal{Value: val}

	case *parser.AssignStmt:
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		switch target := node.Target.(type) {
		case *parser.Ident:
			if setErr := env.Set(target.Name, val); setErr != nil {
				return &RuntimeError{Pos: node.Pos(), Message: setErr.Error()}
			}
			return nil
		case *parser.MessageSend:
			if target.Selector == "at" && len(target.Args) == 1 {
				receiver, err := interp.eval(target.Receiver, env)
				if err != nil {
					return err
				}
				index, err := interp.eval(target.Args[0], env)
				if err != nil {
					return err
				}
				_, sendErr := receiver.Send("atPut", []runtime.Object{index, val})
				if sendErr != nil {
					return &RuntimeError{Pos: node.Pos(), Message: sendErr.Error()}
				}
				return nil
			}
			// Instance field assignment.
			receiver, err := interp.eval(target.Receiver, env)
			if err != nil {
				return err
			}
			inst, ok := receiver.(*runtime.NtInstance)
			if !ok {
				return &RuntimeError{Pos: node.Pos(), Message: "can only assign fields on instances"}
			}
			inst.Fields[target.Selector] = val
			return nil
		default:
			return &RuntimeError{
				Pos:     node.Pos(),
				Message: fmt.Sprintf("invalid assignment target: %T", node.Target),
			}
		}

	case *parser.ThrowStmt:
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		return &ThrowSignal{
			Value: val,
			Pos:   node.Pos(),
			Stack: interp.snapshotStack(),
		}

	case *parser.TryStmt:
		return interp.execTryStmt(node, env)

	default:
		return &RuntimeError{
			Pos:     stmt.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", stmt),
		}
	}
}

func (interp *Interpreter) execTryStmt(node *parser.TryStmt, env *runtime.Env) error {
	// Step 1: Execute try body.
	tryEnv := runtime.NewEnv(env)
	var savedErr error
	tryErr := interp.execStmtList(node.Body, tryEnv)

	if ts, ok := tryErr.(*ThrowSignal); ok {
		// Step 2: ThrowSignal caught -- run catch body.
		catchEnv := runtime.NewEnv(env)
		catchEnv.Define(node.CatchName, ts.Value, false)
		savedErr = interp.execStmtList(node.CatchBody, catchEnv)
	} else {
		// Not a ThrowSignal -- could be nil, ReturnSignal, or RuntimeError.
		savedErr = tryErr
	}

	// Step 3: Execute finally if present.
	if len(node.FinalBody) > 0 {
		finalEnv := runtime.NewEnv(env)
		finalErr := interp.execStmtList(node.FinalBody, finalEnv)
		if finalErr != nil {
			return finalErr // finally error wins
		}
	}

	return savedErr
}

// execStmtList runs statements without catching any signals.
// Unlike execBody, this does NOT catch ReturnSignal -- all signals propagate.
// This is critical for try/catch/finally semantics.
func (interp *Interpreter) execStmtList(stmts []parser.Stmt, env *runtime.Env) error {
	for _, stmt := range stmts {
		if err := interp.execStmt(stmt, env); err != nil {
			return err
		}
	}
	return nil
}

// execActorDecl registers an actor class in the environment. The metaclass
// provides a "new" method that spawns a fresh actor goroutine each time it is
// called.
func (interp *Interpreter) execActorDecl(node *parser.ActorDecl, env *runtime.Env) error {
	actorName := node.Name
	methods := node.Methods
	vars := node.InstanceVars
	definingEnv := env

	meta := runtime.NewClass(actorName+" metaclass", nil, nil)
	cls := runtime.NewClass(actorName, nil, meta)

	meta.Define("new", &runtime.NtMethod{
		Name: "new",
		Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
			return interp.spawnActor(actorName, vars, methods, args, definingEnv)
		},
	})

	env.Define(actorName, cls, false)
	return nil
}

// spawnActor creates a new actor instance: clones the interpreter for isolated
// execution, sets up instance variables, builds method closures from the raw
// AST, starts the actor goroutine via NewActorRef, and optionally runs init.
func (interp *Interpreter) spawnActor(
	name string,
	vars []parser.ActorVar,
	methods []parser.MethodDecl,
	ctorArgs []runtime.Object,
	definingEnv *runtime.Env,
) (runtime.Object, error) {
	actorInterp := interp.clone()
	actorEnv := runtime.NewEnv(definingEnv)

	// Initialize actor instance variables.
	for _, v := range vars {
		if v.Value != nil {
			val, err := actorInterp.eval(v.Value, actorEnv)
			if err != nil {
				return nil, err
			}
			actorEnv.Define(v.Name, val, true)
		} else {
			actorEnv.Define(v.Name, runtime.NtNilValue, true)
		}
	}

	// Build method closures from AST, closing over actorInterp and actorEnv.
	methodMap := make(map[string]func(self runtime.Object, args []runtime.Object) (runtime.Object, error))
	for i := range methods {
		md := &methods[i]
		methodParams := md.Params
		methodBody := md.Body
		methodName := name + "." + md.Selector

		methodMap[md.Selector] = func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
			childEnv := runtime.NewEnv(actorEnv)
			childEnv.Define("self", self, false)
			for j, param := range methodParams {
				if j < len(args) {
					childEnv.Define(param.Name, args[j], false)
				} else if param.Default != nil {
					defVal, defErr := actorInterp.eval(param.Default, childEnv)
					if defErr != nil {
						return nil, defErr
					}
					childEnv.Define(param.Name, defVal, false)
				} else {
					childEnv.Define(param.Name, runtime.NtNilValue, false)
				}
			}
			if err := actorInterp.pushFrame(methodName, md.DeclPos); err != nil {
				return nil, err
			}
			result, err := actorInterp.execBody(methodBody, childEnv)
			actorInterp.popFrame()
			return result, err
		}
	}

	// Create the actor (starts its goroutine).
	ref := runtime.NewActorRef(name, methodMap)
	ref.Env = actorEnv

	// Run init if present, passing constructor args.
	if _, hasInit := methodMap["init"]; hasInit {
		initFuture, err := ref.SendMessage("init", ctorArgs)
		if err != nil {
			return nil, err
		}
		if _, err := initFuture.Await(); err != nil {
			return nil, err
		}
	}

	return ref, nil
}

// execRequireDecl loads and executes a file at the given path (relative to the
// current file's directory), guarding against duplicate loads.
func (interp *Interpreter) execRequireDecl(node *parser.RequireDecl) error {
	baseDir := "."
	if len(interp.fileStack) > 0 {
		baseDir = interp.fileStack[len(interp.fileStack)-1]
	}
	resolved := filepath.Join(baseDir, node.Path)
	absPath, err := filepath.Abs(resolved)
	if err != nil {
		return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("cannot resolve path %q: %v", node.Path, err)}
	}

	if interp.isRequiring(absPath) {
		return nil
	}

	for {
		wait, loaded, finish := interp.loader.begin(absPath)
		if loaded {
			return nil
		}
		if wait != nil {
			<-wait
			continue
		}

		runErr := interp.runRequiredFile(node, absPath)
		finish(runErr == nil)
		return runErr
	}
}

func (interp *Interpreter) runRequiredFile(node *parser.RequireDecl, absPath string) error {
	source, err := os.ReadFile(absPath)
	if err != nil {
		return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("cannot read %q: %v", node.Path, err)}
	}

	tokens, err := lexer.Tokenize(string(source))
	if err != nil {
		return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%s: %v", node.Path, err)}
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%s: %v", node.Path, err)}
	}

	interp.requireStack = append(interp.requireStack, absPath)
	interp.fileStack = append(interp.fileStack, filepath.Dir(absPath))
	defer func() {
		interp.requireStack = interp.requireStack[:len(interp.requireStack)-1]
		interp.fileStack = interp.fileStack[:len(interp.fileStack)-1]
	}()

	if runErr := interp.Run(prog); runErr != nil {
		if re, ok := runErr.(*RuntimeError); ok {
			re.Message = fmt.Sprintf("%s: %s", node.Path, re.Message)
			return re
		}
		return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%s: %v", node.Path, runErr)}
	}
	return nil
}
