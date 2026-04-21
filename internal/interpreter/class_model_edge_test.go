package interpreter

import "testing"

// TestTraitConflictFirstTraitWins documents that when multiple traits
// applied to a class define the same selector, the first trait listed
// in the class declaration wins. Reversing the trait order reverses the
// winner.
func TestTraitConflictFirstTraitWins(t *testing.T) {
	source := `
trait T1 { func greet { return "T1" } }
trait T2 { func greet { return "T2" } }
class Multi    : T1 + T2 { }
class MultiRev : T2 + T1 { }
let _r = Multi.alloc().greet ++ "/" ++ MultiRev.alloc().greet
`
	assertString(t, evalProgram(t, source), "T1/T2")
}

// TestClassFuncSelfRefersToClass confirms that `self` inside a `class
// func` body refers to the class object itself, not an instance. The
// class object's reflection className is "Class" (all metaclass
// instances report this).
func TestClassFuncSelfRefersToClass(t *testing.T) {
	source := `
class Foo {
    class func selfClassName { return self.className }
    class func selfName { return self.name }
}
let _r = Foo.selfClassName ++ "/" ++ Foo.selfName
`
	assertString(t, evalProgram(t, source), "Class/Foo")
}

// TestReopenBuiltinArrayAddsMethod confirms that reopening the Array
// class injects new instance methods visible on every array, not just
// freshly constructed ones.
func TestReopenBuiltinArrayAddsMethod(t *testing.T) {
	source := `
class Array {
    func shout { return "ARRAY-" ++ self.length }
}
let _r = [1, 2, 3].shout
`
	assertString(t, evalProgram(t, source), "ARRAY-3")
}

// TestDoesNotUnderstandReceivesMessage confirms that a user
// doesNotUnderstand handler receives an NtMessage whose selectorString
// matches the attempted selector, and whose arguments are preserved.
func TestDoesNotUnderstandReceivesMessage(t *testing.T) {
	source := `
class Proxy {
    var log
    class func new {
        let p = self.alloc()
        p.log = []
        return p
    }
    func doesNotUnderstand(msg) {
        self.log.push(msg.selectorString)
        return msg.arguments.length
    }
}
let p = Proxy.new
let r1 = p.oneArg("hello")
let r2 = p.twoArgs(1, 2)
let _r = p.log.at(0) ++ "/" ++ p.log.at(1) ++ "/" ++ r1 ++ "/" ++ r2
`
	assertString(t, evalProgram(t, source), "oneArg/twoArgs/1/2")
}

// TestDoesNotUnderstandCanSwallowSelectors documents that a DNU handler
// returning a value stops the default "does not understand" error
// path. Combined with a log, this is a common dynamic-dispatch pattern.
func TestDoesNotUnderstandCanSwallowSelectors(t *testing.T) {
	source := `
class Silent {
    func doesNotUnderstand(msg) { return "swallowed" }
}
let s = Silent.alloc()
let _r = s.a ++ "/" ++ s.b ++ "/" ++ s.c
`
	assertString(t, evalProgram(t, source), "swallowed/swallowed/swallowed")
}

// TestSelfParentClassIsRejected confirms that a class cannot declare
// itself as its own superclass — sema reports "unknown superclass"
// because the declaration hasn't finished registering when the super
// reference is resolved.
func TestSelfParentClassIsRejected(t *testing.T) {
	source := `
class Foo : Foo {
    func kind { return "self-parent" }
}
let _r = "unreached"
`
	_, err := tryEvalProgram(source)
	if err == nil {
		t.Fatal("expected error for self-parent class")
	}
}

// TestMethodShadowsInstanceVarSameName documents the resolution order
// when an instance var and a method share a selector: the method wins
// when the selector is sent, because .name is a message send that goes
// through the method lookup, not field lookup.
func TestMethodShadowsInstanceVarSameName(t *testing.T) {
	source := `
class Thing {
    let name
    func name { return "method-name" }
}
let t = Thing.alloc()
let _r = t.name
`
	assertString(t, evalProgram(t, source), "method-name")
}

// TestReopenBuiltinArrayWithTraitRequired confirms that traits can be
// applied to builtin classes via reopening, including satisfying their
// required methods. This was a partial-failure case (class funcs don't
// work, see TestReopenUserClassDefinesClassFunc) so pinning instance-
// method trait mixins keeps us honest about what works.
func TestReopenBuiltinArrayWithTraitRequired(t *testing.T) {
	source := `
trait Greeter {
    require func name
    func hello { return "Hello, " ++ self.name }
}
class Array : Greeter {
    func name { return "array-name" }
}
let a = [1, 2, 3]
let _r = a.hello
`
	assertString(t, evalProgram(t, source), "Hello, array-name")
}

// TestReopenUserClassDefinesClassFunc confirms that class-level methods
// can be added via class reopening for user-defined classes. Reopening
// a builtin with a class func is a silent no-op today — builtin
// classes lack metaclasses, so this test stays on a user class.
func TestReopenUserClassDefinesClassFunc(t *testing.T) {
	source := `
class Widget { func kind { return "original" } }
class Widget {
    class func factory { return self.alloc() }
    func kind { return "reopened" }
}
let _r = Widget.factory.kind
`
	assertString(t, evalProgram(t, source), "reopened")
}
