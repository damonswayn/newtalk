package interpreter

import "testing"

// TestActorInstanceVarsUseBareName documents that inside actor methods
// instance variables are referred to by bare name, not via self.
// self.x sends a message to the actor ref and returns a future.
func TestActorInstanceVarsUseBareName(t *testing.T) {
	source := `
actor Counter {
    var count = 0
    func bump { count = count + 1 }
    func value { return count }
}
let c = Counter.new
c.bump
c.bump
c.bump
let _r = await c.value
`
	assertInt(t, evalProgram(t, source), 3)
}

// TestSpawnThrowIsCatchableOnAwait confirms that an uncaught exception
// from a spawned block propagates through the future and is raised at
// the await site, where a surrounding try/catch can intercept it.
func TestSpawnThrowIsCatchableOnAwait(t *testing.T) {
	source := `
let f = spawn { throw "spawn-boom" }
var caught = "nope"
try { let x = await f }
catch (e) { caught = e }
let _r = caught
`
	assertString(t, evalProgram(t, source), "spawn-boom")
}

// TestDoubleAwaitOnSameFutureIdempotent documents that awaiting the same
// resolved future twice yields the same value both times — the future
// does not consume its value.
func TestDoubleAwaitOnSameFutureIdempotent(t *testing.T) {
	source := `
let f = spawn { 42 }
let a = await f
let b = await f
let _r = a + b
`
	assertInt(t, evalProgram(t, source), 84)
}

// TestNestedSpawn confirms that a spawn inside a spawn can await its
// inner future and add a value to it, and the outer await sees the
// composed result.
func TestNestedSpawn(t *testing.T) {
	source := `
let outer = spawn {
    let inner = spawn { 10 }
    await inner + 5
}
let _r = await outer
`
	assertInt(t, evalProgram(t, source), 15)
}

// TestActorSurvivesMethodThrow documents that a throw inside one of an
// actor's methods is scoped to that message — the actor's goroutine
// continues processing its mailbox, and subsequent messages still
// succeed. The throw propagates to the caller through the method's
// reply future as a ThrowSignal that try/catch can intercept.
func TestActorSurvivesMethodThrow(t *testing.T) {
	source := `
actor Fragile {
    var count = 0
    func explode { throw "self-destruct" }
    func ping {
        count = count + 1
        return count
    }
}
let a = Fragile.new
var first = "nope"
try { let x = await a.explode } catch (e) { first = e }
let second = await a.ping
let third = await a.ping
var fourth = "nope"
try { let x = await a.explode } catch (e) { fourth = e }
let _r = first ++ "/" ++ second ++ "/" ++ third ++ "/" ++ fourth
`
	assertString(t, evalProgram(t, source), "self-destruct/1/2/self-destruct")
}

// NOTE: Actor self-await (an actor method calling self.otherMethod and
// awaiting the result from within the actor's own goroutine) is a
// fundamental actor-model deadlock — the actor can't process the new
// message because it's blocked waiting on its reply. Go's runtime
// detects this as "all goroutines asleep" and crashes the process
// rather than raising an error. There is no test for this case because
// triggering it crashes the test binary. The safe pattern is to split
// logic into non-message helpers (blocks or regular funcs), not
// self-sending.

// TestActorMessagesAreSequential confirms that messages to the same
// actor are processed one at a time — interleaved bumps from multiple
// spawned goroutines still produce a consistent count.
func TestActorMessagesAreSequential(t *testing.T) {
	source := `
actor Counter {
    var count = 0
    func bump { count = count + 1 }
    func value { return count }
}
let c = Counter.new
let s1 = spawn {
    var i = 0
    while (i < 50) {
        c.bump
        i = i + 1
    }
    "done"
}
let s2 = spawn {
    var i = 0
    while (i < 50) {
        c.bump
        i = i + 1
    }
    "done"
}
let _ = await s1
let _x = await s2
let _r = await c.value
`
	assertInt(t, evalProgram(t, source), 100)
}
