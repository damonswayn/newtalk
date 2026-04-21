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
