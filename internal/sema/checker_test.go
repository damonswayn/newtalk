package sema

import (
	"strings"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

func mustParseProgram(t *testing.T, source string) *parser.Program {
	t.Helper()

	tokens, err := lexer.Tokenize(source)
	if err != nil {
		t.Fatalf("Tokenize: %v", err)
	}

	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("Parse: %v", errs[0])
	}

	return prog
}

func requireSingleDiagnostic(t *testing.T, diags []Diagnostic) Diagnostic {
	t.Helper()

	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d: %v", len(diags), diags)
	}

	return diags[0]
}

func newTestChecker() (*checker, *scope, *typeScope) {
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
	rootTypes := newTypeScope(nil)
	c.installBuiltinBindings(rootScope)
	return c, rootScope, rootTypes
}

func TestAnalyzeAcceptsAnnotatedBindingsAndReturns(t *testing.T) {
	prog := mustParseProgram(t, `
let count: Integer = 1
let ratio: Number = 3.14

func increment(x: Integer = 1) -> Integer {
    let next: Integer = x + 1
    return next
}
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestCollectDeclBindingsRegistersTopLevelCallable(t *testing.T) {
	prog := mustParseProgram(t, `func greet(name: String) -> String { return name }`)

	c, rootScope, rootTypes := newTestChecker()
	for _, decl := range prog.Decls {
		c.collectDeclTypeNames(decl, rootTypes)
	}
	for _, decl := range prog.Decls {
		c.collectDeclBindings(decl, rootScope, rootTypes)
	}

	callableType, ok := rootScope.lookup("greet:name:")
	if !ok {
		t.Fatal("expected greet:name: binding")
	}
	if displayTypeName(callableType) != "greet:name:" {
		t.Fatalf("unexpected callable type: %q", callableType)
	}

	sig, ok := c.lookupMethod(callableType, "call", nil)
	if !ok {
		t.Fatal("expected greet.call signature")
	}
	if !sig.acceptsArity(1) {
		t.Fatal("expected greet.call to accept 1 arg")
	}
}

func TestCollectDeclBindingsRegistersModuleMembers(t *testing.T) {
	prog := mustParseProgram(t, `
module Utils {
    let version: Integer = 1
    func parse(text: String) -> Integer {
        return text.length
    }
}
`)

	c, rootScope, rootTypes := newTestChecker()
	for _, decl := range prog.Decls {
		c.collectDeclTypeNames(decl, rootTypes)
	}
	for _, decl := range prog.Decls {
		c.collectDeclBindings(decl, rootScope, rootTypes)
	}

	utilsType, ok := rootScope.lookup("Utils")
	if !ok {
		t.Fatal("expected Utils binding")
	}

	parseType, ok := c.lookupMember(utilsType, "parse:text:")
	if !ok {
		t.Fatal("expected Utils.parse:text: member")
	}
	if displayTypeName(parseType) != "Utils.parse:text:" {
		t.Fatalf("unexpected parse member type: %q", parseType)
	}

	versionType, ok := c.lookupMember(utilsType, "version")
	if !ok {
		t.Fatal("expected Utils.version member")
	}
	if versionType != TypeInteger {
		t.Fatalf("version type = %q, want Integer", versionType)
	}
}

func TestCollectDeclBindingsRegistersNamedClassMethods(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {
    class func new(x, y) { return self.alloc().init(x, y) }
    func distanceTo(other: Point) -> Float { return 1.0 }
}
`)

	c, rootScope, rootTypes := newTestChecker()
	for _, decl := range prog.Decls {
		c.collectDeclTypeNames(decl, rootTypes)
	}
	for _, decl := range prog.Decls {
		c.collectDeclBindings(decl, rootScope, rootTypes)
	}

	classObjectType, ok := rootScope.lookup("Point")
	if !ok {
		t.Fatal("expected Point class binding")
	}
	if displayTypeName(classObjectType) != "Point" {
		t.Fatalf("unexpected class object type: %q", classObjectType)
	}

	newSig, ok := c.lookupMethod(classObjectType, "new", nil)
	if !ok {
		t.Fatal("expected Point.new signature")
	}
	if !newSig.acceptsArity(2) {
		t.Fatal("expected Point.new to accept 2 args")
	}

	allocSig, ok := c.lookupMethod(classObjectType, "alloc", nil)
	if !ok {
		t.Fatal("expected Point.alloc signature")
	}
	if !allocSig.acceptsArity(0) {
		t.Fatal("expected Point.alloc to accept 0 args")
	}

	distanceSig, ok := c.lookupMethod(TypeName("Point"), "distanceTo:other:", nil)
	if !ok {
		t.Fatal("expected Point instance method signature")
	}
	if !distanceSig.acceptsArity(1) {
		t.Fatal("expected Point.distanceTo:other: to accept 1 arg")
	}
}

func TestAnalyzeLetAnnotationMismatch(t *testing.T) {
	prog := mustParseProgram(t, `let x: Integer = "no"`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "cannot assign String to Integer") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeAssignmentMismatch(t *testing.T) {
	prog := mustParseProgram(t, `
var x: Integer = 1
x = "no"
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "cannot assign String to Integer") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeParameterDefaultMismatch(t *testing.T) {
	prog := mustParseProgram(t, `func greet(name: String = 42) {}`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "default value for parameter \"name\"") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeReturnMismatch(t *testing.T) {
	prog := mustParseProgram(t, `func value -> String { return 42 }`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "cannot return Integer from String function") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeMethodBindingUsesSelfType(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {
    func bad {
        let name: String = self
        println(name)
    }
}
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "cannot assign Point to String") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeUnknownAnnotationType(t *testing.T) {
	prog := mustParseProgram(t, `let x: Missing = 1`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "unknown type \"Missing\"") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeBuiltinUnknownSelector(t *testing.T) {
	prog := mustParseProgram(t, `let x = 42.length`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Integer does not understand "length"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeBuiltinRespondsToAcceptsSelectorLiterals(t *testing.T) {
	prog := mustParseProgram(t, `
let ok = "hello".respondsTo(:toUpper)
let alsoOk = "hello".respondsTo("toUpper")
let value = "hello".perform(:toUpper)
let sameValue = "hello".performWithArguments(:toUpper, [])
let name: String = "hello".className
let selectors: Array = "hello".selectors
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeBuiltinRespondsToRejectsWrongArgType(t *testing.T) {
	prog := mustParseProgram(t, `let ok = "hello".respondsTo(1)`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `String "respondsTo" argument 1 expects Selector`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzePerformWithArgumentsRejectsNonArrayArgs(t *testing.T) {
	prog := mustParseProgram(t, `let ok = "hello".performWithArguments(:toUpper, 1)`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `String "performWithArguments" argument 2 expects Array`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeCascadeBuiltinMessages(t *testing.T) {
	prog := mustParseProgram(t, `let size = [1, 2].push(3); push(4); length`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeCascadeUnknownSelector(t *testing.T) {
	prog := mustParseProgram(t, `let size = [1, 2].push(3); missing`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Array does not understand "missing"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeBuiltinWrongArity(t *testing.T) {
	prog := mustParseProgram(t, `let x = "hello".substring(1)`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `"substring" expects 2 arguments, got 1`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeMessageTypeSelectors(t *testing.T) {
	prog := mustParseProgram(t, `
class Proxy {
	func doesNotUnderstand(message: Message) -> String {
		let selector: Selector = message.selector
		let args: Array = message.arguments
		let forwarded = message.sendTo(self)
		let _ = forwarded
		return message.selectorString ++ args.length.toString ++ selector.toString
	}
}
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeBuiltinReturnTypeInference(t *testing.T) {
	prog := mustParseProgram(t, `
let size: Integer = "hello".length
let joined: String = [1, 2].join(",")
let future = spawn { 1 }
let done: Bool = future.done
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeIterableSelectors(t *testing.T) {
	prog := mustParseProgram(t, `
let rejected: Array = [1, 2, 3].reject((x) => x == 2)
let anyBig: Bool = [1, 2, 3].anySatisfy((x) => x > 2)
let allBig: Bool = [1, 2, 3].allSatisfy((x) => x > 0)
let found = [1, 2, 3].detect((x) => x > 1)
let total = [1, 2, 3].inject(0, (acc, x) => acc + x)
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeAwaitRequiresFuture(t *testing.T) {
	prog := mustParseProgram(t, `let x = await 123`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "await expects Future, got Integer") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeDynamicReceiverSkipsBuiltinSendChecks(t *testing.T) {
	prog := mustParseProgram(t, `
let x: Dynamic = 42
let y = x.length
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeBuiltinReopenMethodIsRecognized(t *testing.T) {
	prog := mustParseProgram(t, `
class Integer {
    func double -> Integer {
        return self + self
    }
}

let x: Integer = 2.double
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeNamedClassMethodsAndConstructors(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {
    class func new(x, y) { return self.alloc().init(x, y) }
    func init(x, y) { return self }
    func distanceTo(other: Point) -> Float { return 1.0 }
}

let p: Point = Point.new(1, 2)
let q: Point = Point.alloc().init(0, 0)
let d: Float = p.distanceTo(other: q)
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeNamedClassWrongArity(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {
    class func new(x, y) { return self.alloc() }
}

let p = Point.new(1)
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Point "new" expects 2 arguments, got 1`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeNamedClassUnknownSelector(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {}

let p = Point.missing()
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Point does not understand "missing"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeNamedClassArgumentMismatch(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {
    func distanceTo(other: Point) -> Float { return 1.0 }
}

let p: Point = Point.alloc()
let d = p.distanceTo(other: 1)
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Point "distanceTo:other:" argument 1 expects Point, got Integer`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeSuperclassMethodsAreInherited(t *testing.T) {
	prog := mustParseProgram(t, `
class Animal {
    func speak -> String { return "sound" }
}

class Dog : Animal {}

let dog: Dog = Dog.alloc()
let sound: String = dog.speak
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeTraitProvidedMethodsAreAvailable(t *testing.T) {
	prog := mustParseProgram(t, `
trait Printable {
    require func toString
    func print { println(self.toString) }
}

class Pair : Printable {
    func toString -> String { return "pair" }
}

let pair: Pair = Pair.alloc()
pair.print
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeTraitRequirementCanBeSatisfiedBySuperclass(t *testing.T) {
	prog := mustParseProgram(t, `
trait Printable {
    require func toString
}

class Base {
    func toString -> String { return "base" }
}

class Pair : Base + Printable {}
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeTraitMissingRequiredMethod(t *testing.T) {
	prog := mustParseProgram(t, `
trait Printable {
    require func toString
    func print { println(self.toString) }
}

class Pair : Printable {}
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `class "Pair" does not implement required method "toString" from trait "Printable"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeInheritedConstructorsReturnSubclass(t *testing.T) {
	prog := mustParseProgram(t, `
class Animal {
    class func new(name) { return self.alloc().init(name) }
    func init(name) { return self }
}

class Dog : Animal {}

let a: Animal = Animal.new("Animal")
let d: Dog = Dog.new("Rex")
let e: Dog = Dog.alloc().init("Buddy")
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeTraitBodiesCanUseRequiredAndProvidedMethods(t *testing.T) {
	prog := mustParseProgram(t, `
trait Printable {
    require func toString -> String
    func print -> String { return self.toString }
    func loud -> String { return self.print }
}
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeTraitBodiesRejectUnknownSelfSelector(t *testing.T) {
	prog := mustParseProgram(t, `
trait Broken {
    func print { return self.missing }
}
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Broken does not understand "missing"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeProtocolAssignabilityAndReceiverSends(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

class Pair implements Printable {
    func toString -> String { return "pair" }
}

let p: Printable = Pair.alloc()
let s: String = p.toString
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeProtocolConformanceMissingMethod(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

class Pair implements Printable {}
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `class "Pair" does not implement required method "toString" from protocol "Printable"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeProtocolConformanceBadSignature(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

class Pair implements Printable {
    func toString -> Integer { return 1 }
}
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `class "Pair" method "toString" does not satisfy protocol "Printable"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeProtocolParameterType(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Greeter {
    func greet(name: String) -> String
}

class Hello implements Greeter {
    func greet(name: String) -> String { return name }
}

func run(g: Greeter) -> String {
    return g.greet(name: "world")
}
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeProtocolInheritanceReceiverSends(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

protocol PrettyPrintable : Printable {
    func prettyPrint -> String
}

class Pair implements PrettyPrintable {
    func toString -> String { return "pair" }
    func prettyPrint -> String { return self.toString }
}

let p: PrettyPrintable = Pair.alloc()
let parent: Printable = Pair.alloc()
let s: String = p.toString
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeProtocolInheritanceRequiresParentMethods(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

protocol PrettyPrintable : Printable {
    func prettyPrint -> String
}

class Pair implements PrettyPrintable {
    func prettyPrint -> String { return "pair" }
}
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `class "Pair" does not implement required method "toString" from protocol "PrettyPrintable"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeProtocolStructuralConformanceWithoutImplements(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

class Pair {
    func toString -> String { return "pair" }
}

let p: Printable = Pair.alloc()
let s: String = p.toString
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeProtocolStructuralConformanceViaSuperclass(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

class BasePair {
    func toString -> String { return "pair" }
}

class Pair : BasePair {}

let p: Printable = Pair.alloc()
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeProtocolStructuralConformanceRejectsMissingSelector(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

class Pair {}

let p: Printable = Pair.alloc()
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "cannot assign Pair to Printable") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeProtocolStructuralConformanceRejectsBadSignature(t *testing.T) {
	prog := mustParseProgram(t, `
protocol Printable {
    func toString -> String
}

class Pair {
    func toString -> Integer { return 1 }
}

let p: Printable = Pair.alloc()
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, "cannot assign Pair to Printable") {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeClassAndModuleBrowserMessages(t *testing.T) {
	prog := mustParseProgram(t, `
module Tools {
    func run { return nil }
}

class Animal {
    func speak { return "?" }
}

class Dog : Animal {
    class func species { return "dog" }
}

let className: String = Dog.name
let instanceMethods: Array = Dog.instanceSelectors
let classMethods: Array = Dog.classSelectors
let superClass = Dog.superclass
let protocols: Array = Dog.protocols
let barkSource = Dog.methodSource(:bark)
let speciesSource = Dog.classMethodSource(:species)
let definesBark: Bool = Dog.defines(:bark)
let definesSpecies: Bool = Dog.definesClass(:species)
let moduleName: String = Tools.name
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeGlobalCallableArgumentType(t *testing.T) {
	prog := mustParseProgram(t, `
func greet(name: String) -> String {
    return "hi " ++ name
}

let x = greet(name: 1)
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `greet:name: "call" argument 1 expects String, got Integer`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeBuiltinModuleArgumentType(t *testing.T) {
	prog := mustParseProgram(t, `let x = Math.abs("no")`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Math.abs "call" argument 1 expects Number, got String`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeBuiltinModulePropertyAccess(t *testing.T) {
	prog := mustParseProgram(t, `let x: Float = Math.pi`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeBuiltinModulePropertyNotCallable(t *testing.T) {
	prog := mustParseProgram(t, `let x = Math.pi()`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Math member "pi" is not callable`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeBuiltinGlobalArity(t *testing.T) {
	prog := mustParseProgram(t, `let x = clock(1)`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `"call" expects 0 arguments, got 1`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeCallablePropertyUnknownSelector(t *testing.T) {
	prog := mustParseProgram(t, `let x = print.foo`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `print does not understand "foo"`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeBuiltinModulePropertyCallableValue(t *testing.T) {
	prog := mustParseProgram(t, `
let absFn = Math.abs
let x: Number = absFn.call(1)
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeBuiltinModulePropertyCallableValueArgumentMismatch(t *testing.T) {
	prog := mustParseProgram(t, `
let parseFn = JSON.parse
let x = parseFn.call(1)
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `JSON.parse "call" argument 1 expects String, got Integer`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeModuleDeclMemberTyping(t *testing.T) {
	prog := mustParseProgram(t, `
module Utils {
    let version: Integer = 1
    func parse(text: String) -> Integer {
        return text.length
    }
}

let version: Integer = Utils.version
let parsed: Integer = Utils.parse(text: "abc")
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestAnalyzeModuleDeclCallableArgumentMismatch(t *testing.T) {
	prog := mustParseProgram(t, `
module Utils {
    func parse(text: String) -> Integer {
        return text.length
    }
}

let parsed = Utils.parse(text: 1)
`)

	diag := requireSingleDiagnostic(t, Analyze(prog))
	if !strings.Contains(diag.Message, `Utils.parse:text: "call" argument 1 expects String, got Integer`) {
		t.Fatalf("unexpected diagnostic: %q", diag.Message)
	}
}

func TestAnalyzeFileStreamBuiltinTyping(t *testing.T) {
	prog := mustParseProgram(t, `
let stream: FileStream = FileStream.open("README.md")
let contents: String = stream.contents
`)

	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestDiagnosticSeverityOnTypeMismatch(t *testing.T) {
	prog := mustParseProgram(t, `let x: Integer = "hello"`)
	diags := Analyze(prog)
	d := requireSingleDiagnostic(t, diags)
	if d.Severity != SeverityError {
		t.Fatalf("expected SeverityError (%d), got %d", SeverityError, d.Severity)
	}
}

func TestDiagnosticSeverityOnArityError(t *testing.T) {
	prog := mustParseProgram(t, `let x = Math.floor(1, 2, 3)`)
	diags := Analyze(prog)
	d := requireSingleDiagnostic(t, diags)
	if d.Severity != SeverityError {
		t.Fatalf("expected SeverityError (%d), got %d", SeverityError, d.Severity)
	}
}

func TestNoDiagnosticOnDynamicReceiver(t *testing.T) {
	prog := mustParseProgram(t, `
func process(x) {
	x.unknownMethod()
}
`)
	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics on dynamic receiver, got %d: %v", len(diags), diags)
	}
}

func TestDiagnosticOnKnownReceiver(t *testing.T) {
	prog := mustParseProgram(t, `
let x: Integer = 42
x.nonExistentMethod()
`)
	diags := Analyze(prog)
	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d: %v", len(diags), diags)
	}
	if !strings.Contains(diags[0].Message, "does not understand") {
		t.Fatalf("expected 'does not understand', got %q", diags[0].Message)
	}
}

func TestUnusedVariableWarning(t *testing.T) {
	prog := mustParseProgram(t, `
func foo() {
	let x = 1
}
`)
	diags := Analyze(prog)
	d := requireSingleDiagnostic(t, diags)
	if d.Severity != SeverityWarning {
		t.Fatalf("expected SeverityWarning (%d), got %d", SeverityWarning, d.Severity)
	}
	if !strings.Contains(d.Message, "declared but not used") {
		t.Fatalf("expected 'declared but not used', got %q", d.Message)
	}
}

func TestUnusedUnderscoreNoWarning(t *testing.T) {
	prog := mustParseProgram(t, `
func foo() {
	let _ = 1
}
`)
	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for _ variable, got %d: %v", len(diags), diags)
	}
}

func TestUnusedParameterNoWarning(t *testing.T) {
	prog := mustParseProgram(t, `
func foo(x) {
	return 1
}
`)
	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for unused param, got %d: %v", len(diags), diags)
	}
}

func TestUsedVariableNoWarning(t *testing.T) {
	prog := mustParseProgram(t, `
func foo() {
	let x = 1
	println(x)
}
`)
	diags := Analyze(prog)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics for used variable, got %d: %v", len(diags), diags)
	}
}

func TestUnreachableCodeAfterReturn(t *testing.T) {
	prog := mustParseProgram(t, `
func foo() {
	return 1
	let x = 2
}
`)
	diags := Analyze(prog)
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "unreachable code") {
			if d.Severity != SeverityWarning {
				t.Fatalf("expected SeverityWarning, got %d", d.Severity)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected unreachable code warning, got %v", diags)
	}
}

func TestUnreachableCodeAfterThrow(t *testing.T) {
	prog := mustParseProgram(t, `
func foo() {
	throw "error"
	let x = 2
}
`)
	diags := Analyze(prog)
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "unreachable code") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected unreachable code warning, got %v", diags)
	}
}

func TestNoFalsePositiveConditionalReturn(t *testing.T) {
	prog := mustParseProgram(t, `
func foo(x) {
	if (x) {
		return 1
	}
	return 2
}
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if strings.Contains(d.Message, "unreachable code") {
			t.Fatalf("unexpected unreachable code warning: %v", d)
		}
	}
}
