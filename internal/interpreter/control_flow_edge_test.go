package interpreter

import "testing"

// TestFinallyReturnBeatsCatchReturn pins down the semantics of
// overlapping returns in try/catch/finally: a return inside finally
// overrides the value the catch arm would have returned.
func TestFinallyReturnBeatsCatchReturn(t *testing.T) {
	source := `
func f {
    try { throw "boom" }
    catch (e) { return "catch-returned" }
    finally { return "finally-returned" }
}
let _r = f()
`
	assertString(t, evalProgram(t, source), "finally-returned")
}

// TestFinallyThrowReplacesInnerReturn covers what happens when the try
// body returned cleanly but the finally throws: the throw must unwind
// past the inner return and be caught by the outer try.
func TestFinallyThrowReplacesInnerReturn(t *testing.T) {
	source := `
func f {
    try {
        try { return "try-returned" }
        catch (e) { return "inner-catch-" ++ e }
        finally { throw "finally-threw" }
    }
    catch (e) { return "outer-caught: " ++ e }
}
let _r = f()
`
	assertString(t, evalProgram(t, source), "outer-caught: finally-threw")
}

// TestRethrowWithModification confirms a catch arm can throw a new
// exception value and the outer handler sees the modified message.
func TestRethrowWithModification(t *testing.T) {
	source := `
func f {
    try {
        try { throw "original" }
        catch (e) { throw "rethrown: " ++ e }
    }
    catch (e) { return e }
}
let _r = f()
`
	assertString(t, evalProgram(t, source), "rethrown: original")
}

// TestFinallyRunsOnRethrownExceptionFromCatch verifies the finally
// clause still executes when the catch arm decides to rethrow.
func TestFinallyRunsOnRethrownExceptionFromCatch(t *testing.T) {
	source := `
var finallyRan = false
func f {
    try {
        try { throw "uncaught" }
        catch (e) { throw e }
        finally { finallyRan = true }
    }
    catch (e) { return e }
}
let _ = f()
let _r = finallyRan
`
	assertBool(t, evalProgram(t, source), true)
}

// TestThrowFromIteratorNextIsCatchable confirms the recently-added
// wrapSendError coverage for iterator.next also catches throws from
// user-defined iterators in for-in loops.
func TestThrowFromIteratorNextIsCatchable(t *testing.T) {
	source := `
class BadIter { func next { throw "iter-boom" } }
class BadIterable { func iterator { return BadIter.alloc() } }
var result = "not caught"
try {
    for (x in BadIterable.alloc()) { println(x) }
}
catch (e) { result = e }
let _r = result
`
	assertString(t, evalProgram(t, source), "iter-boom")
}

// TestMutationDuringEachSeesOriginalElementsOnly documents that Array
// mutation via push during .each iteration does not re-visit new
// elements — the iterator captures a length snapshot, not a live view.
func TestMutationDuringEachSeesOriginalElementsOnly(t *testing.T) {
	source := `
let xs = [1, 2, 3, 4, 5]
var visitedCount = 0
xs.each((x) => {
    visitedCount = visitedCount + 1
    xs.push(x * 10)
})
let _r = visitedCount
`
	assertInt(t, evalProgram(t, source), 5)
}

// TestMutationDuringEachGrowsOriginalArray is the complement of the
// above: even though .each only visits originals, the array itself
// does grow because push is live mutation.
func TestMutationDuringEachGrowsOriginalArray(t *testing.T) {
	source := `
let xs = [1, 2, 3, 4, 5]
xs.each((x) => { xs.push(x * 10) })
let _r = xs.length
`
	assertInt(t, evalProgram(t, source), 10)
}
