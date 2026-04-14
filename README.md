# Newtalk

A Smalltalk-inspired programming language with C-family syntax, implemented in Go.

Every value is an object. Every operation is a message send. Newtalk combines Smalltalk's everything-is-an-object philosophy with syntax familiar to developers coming from JavaScript, Swift, or Kotlin.

## Quick Start

```bash
# Build
make build

# Run a program
go run ./cmd/newtalk/ examples/hello.nt

# Start the REPL
go run ./cmd/newtalk/
```

```
$ newtalk
Newtalk REPL (type :quit to exit)
>> 2 + 3
5
>> let name = "world"
>> "Hello, #{name}!"
Hello, world!
>> :quit
```

## Hello World

```newtalk
let greeting = "Hello, World!"
println(greeting)
```

## Language Overview

### Variables

```newtalk
let x = 42        // immutable
var y = 10         // mutable
y = y + 1          // OK
// x = 0           // error: cannot assign to immutable variable
```

### Types

```newtalk
42                 // Integer
3.14               // Float
"hello"            // String
true               // Bool
nil                // Nil
:ok                // Symbol
[1, 2, 3]          // Array
#{"a": 1, "b": 2}  // Dict
1..10              // Range (exclusive)
```

### String Interpolation

```newtalk
let name = "Newtalk"
let version = 1
println("Welcome to #{name} v#{version}!")
println("2 + 2 = #{2 + 2}")
```

### Functions

```newtalk
func greet(name) {
    return "Hello, #{name}!"
}

println(greet("World"))
```

### Blocks (Closures)

```newtalk
let double = (x) => x * 2
println(double.call(21))  // 42

let adder = (a, b) => a + b
println(adder.call(3, 4))  // 7

// Braced body for multiple statements
let greet = (name) => {
    let msg = "Hello, #{name}!"
    println(msg)
}
greet.call("World")

// Zero-arg blocks
let thunk = () => { println("hi") }
thunk.call()
```

### Control Flow

```newtalk
// if/else
if (x > 0) {
    println("positive")
} else {
    println("non-positive")
}

// while
var i = 0
while (i < 10) {
    println(i)
    i = i + 1
}

// for-in (arrays and ranges)
for (item in [1, 2, 3]) {
    println(item)
}

for (i in 0..5) {
    println(i)  // 0, 1, 2, 3, 4
}

// match
let result = match (value) {
    case 0 => "zero"
    case 1 => "one"
    case let x => "other: #{x}"
}
```

### Nil-Safe Navigation

```newtalk
let user = nil
println(user?.name)           // nil (no error)
println(user?.address?.city)  // nil (chained)
```

### Default Parameters

```newtalk
func greet(name = "World") {
    return "Hello, #{name}!"
}
println(greet())          // "Hello, World!"
println(greet("Newtalk")) // "Hello, Newtalk!"
```

### Pipe Operator

```newtalk
let result = 5
    |> (x) => x * 2
    |> (x) => x + 1
// result is 11

// Works with named functions too
func double(x) { return x * 2 }
func addOne(x) { return x + 1 }
let value = 5 |> double |> addOne  // 11
```

### Classes

```newtalk
class Point {
    let x: Number
    let y: Number

    class func new(x, y) {
        return self.alloc().init(x, y)
    }

    func init(x, y) {
        self.x = x
        self.y = y
        return self
    }

    func distanceTo(other: Point) {
        let dx = self.x - other.x
        let dy = self.y - other.y
        return (dx * dx + dy * dy).sqrt
    }

    func + (other: Point) {
        return Point.new(self.x + other.x, self.y + other.y)
    }

    func toString {
        return "(#{self.x}, #{self.y})"
    }
}

let p1 = Point.new(3, 4)
let p2 = Point.new(1, 2)
let p3 = p1 + p2
println(p1.distanceTo(other: Point.new(0, 0)))  // 5
```

### Inheritance

```newtalk
class Animal {
    let name: String

    class func new(name) { return self.alloc().init(name) }

    func init(name) {
        self.name = name
        return self
    }

    func speak { return self.name ++ " says " ++ self.sound }
    func sound { return "..." }
}

class Dog : Animal {
    func sound { return "woof" }
}

println(Dog.new("Rex").speak)  // "Rex says woof"
```

### Traits

```newtalk
trait Printable {
    require func toString
    func print { println(self.toString) }
}

class Pair : Printable {
    let first, second: Any

    class func new(a, b) { return self.alloc().init(a, b) }
    func init(a, b) { self.first = a; self.second = b; return self }
    func toString { return "(#{self.first}, #{self.second})" }
}

Pair.new(1, 2).print  // "(1, 2)"
```

### Modules

```newtalk
module Geometry {
    class Circle {
        let radius: Number
        class func new(r) { return self.alloc().init(r) }
        func init(r) { self.radius = r; return self }
        func area { return Math.pi * self.radius * self.radius }
    }
}

import Geometry.Circle
let c = Circle.new(5)
println(c.area)
```

### File Imports

```newtalk
// lib/math.nt
func square(n) { return n * n }

// main.nt
require "lib/math.nt"
println(square(5))  // 25
```

`require` loads a `.nt` file and evaluates it in the current scope. Paths are relative to the requiring file. Each file is loaded at most once.

You can also combine file loading and selective imports in one statement:

```newtalk
import Geometry.Point from "geometry.nt"
import { StringUtils.shout, MathUtils.double } from "utils.nt"

let p = Point.new(3, 4)
println(shout("hello"))
```

### Iterators and Custom Collections

Any type that responds to `iterator` (returning an object with `next`) works with `for-in` and gains functional methods via the `Iterable` trait:

```newtalk
class Countdown {
    let n: Number
    class func new(n) { return self.alloc().init(n) }
    func init(n) { self.n = n; return self }
    func iterator { return CountdownIter.new(self.n) }
}

class CountdownIter {
    var current: Number
    class func new(n) { return self.alloc().init(n) }
    func init(n) { self.current = n; return self }
    func next {
        if (self.current <= 0) { return nil }
        let val = self.current
        self.current = self.current - 1
        return val
    }
}

class Countdown : Iterable {}

for (n in Countdown.new(3)) { println(n) }  // 3, 2, 1
Countdown.new(5).map((x) => x * 10)         // [50, 40, 30, 20, 10]
```

Subscript syntax desugars to message sends:

```newtalk
let arr = [10, 20, 30]
println(arr[1])       // 20 (same as arr.at(1))
arr[1] = 99           // same as arr.atPut(1, 99)

let d = #{"key": "val"}
d["key"] = "new"      // works on dicts too
```

### Error Handling

```newtalk
func divide(a, b) {
    if (b == 0) { throw "division by zero" }
    return a / b
}

try {
    divide(10, 0)
} catch (e) {
    println("Error: #{e}")
} finally {
    println("cleanup done")
}
```

### Actors and Concurrency

```newtalk
// Async tasks
let future = spawn { expensive_work() }
// ... do other things ...
let result = await future

// Actors: concurrent objects with isolated state
actor Counter {
    var count = 0

    func increment() { count = count + 1 }
    func get() { return count }
}

let c = Counter.new()
c.increment()
c.increment()
println(await c.get())  // 2
```

Actors run on their own goroutine. Method calls are asynchronous and return futures. Messages are processed sequentially, so actor state is never accessed concurrently.

```newtalk
actor BankAccount {
    var balance

    func init(initial) { balance = initial }
    func deposit(amount) { balance = balance + amount }
    func withdraw(amount) {
        if (amount > balance) { throw "insufficient funds" }
        balance = balance - amount
    }
    func get() { return balance }
}

let account = BankAccount.new(100)
account.deposit(50)
account.withdraw(30)
println("Balance: #{await account.get()}")  // 120
```

### Tail Call Optimization

Functions and methods with a `return` call in tail position are automatically optimized, allowing unbounded recursion:

```newtalk
func factorial(n, acc = 1) {
    if (n <= 1) { return acc }
    return factorial(n - 1, n * acc)   // tail call, no stack growth
}
println(factorial(100000))  // works fine
```

This applies to self-recursion, mutual recursion, and method calls. Non-tail calls (like `return 1 + f(n-1)`) still use the 256-frame stack limit.

### File I/O

```newtalk
// Write
let out = FileStream.create("/tmp/hello.txt")
out.writeLine("Hello from Newtalk!")
out.close

// Read
let reader = FileStream.open("/tmp/hello.txt")
let content = reader.contents
reader.close
println(content)

// Check existence
println(FileStream.exists("/tmp/hello.txt"))
```

### Regex

```newtalk
let text = "Contact: alice@example.com"
println(text.matchesRegex("[a-z]+@[a-z.]+"))  // true
println(text.findRegex("[a-z]+@[a-z.]+"))     // alice@example.com
println(text.replaceRegex("@", " at "))       // Contact: alice at example.com
```

### Persistent Workspace

The REPL automatically saves your workspace when you exit and restores it on startup:

```
$ newtalk
>> class Point {
..     let x: Number
..     let y: Number
..     class func new(x, y) { return self.alloc().init(x, y) }
..     func init(x, y) { self.x = x; self.y = y; return self }
.. }
>> let origin = Point.new(0, 0)
>> :quit
Saved image to ~/.newtalk/image.json
```

```
$ newtalk
Loaded image from ~/.newtalk/image.json
>> origin
(0, 0)
```

Commands: `:save [path]`, `:load [path]`, `:clear`. Flags: `--image path.json`, `--no-image`.

Everything is serialized — classes, instances, closures, actor state, even pending actor messages. The image is a readable JSON file at `~/.newtalk/image.json`.

### Testing

Newtalk includes an SUnit-style testing framework. Test cases are classes that extend `TestCase`:

```newtalk
class CalculatorTest : TestCase {
    var calc

    func setUp {
        self.calc = Calculator.new()
    }

    func testAddition {
        self.assertEqual(self.calc.add(2, 3), 5)
    }

    func testDivideByZero {
        self.assertThrows(() => { self.calc.divide(1, 0) })
    }
}
```

Run tests:

```bash
newtalk test calculator_test.nt       # run specific file
newtalk test calculator_test.nt -v    # verbose output with per-test timing
newtalk test                          # discover and run all *_test.nt files
newtalk test -filter testAdd          # run only tests matching "testAdd"
newtalk test -filter Calculator       # run only tests in matching class
newtalk test -filter Calculator.test  # match against "ClassName.methodName"
```

Assertions: `assertEqual`, `assertTrue`, `assertFalse`, `assertNil`, `assertThrows`, `assertContains`.

## Standard Library Reference

For the complete builtin inventory, including runtime-only objects and stdlib reopenings, see [docs/builtin-reference.md](docs/builtin-reference.md).

### Reflection

| Method | Description |
|--------|-------------|
| `respondsTo(selector)` | True if the receiver understands the selector |
| `perform(selector, ...)` | Dynamically send a selector with inline arguments |
| `performWithArguments(selector, args)` | Dynamically send a selector with an argument array |
| `className` | User-facing runtime type name |
| `selectors` | Array of symbols understood by the receiver |
| `name` | Name of a class or module |
| `superclass` | Superclass of a class object, or nil |
| `instanceSelectors` | Instance-side selectors defined by a class |
| `classSelectors` | Class-side selectors defined by a class |
| `protocols` | Declared protocol names adopted by a class |
| `methodSource(selector)` | Source for an instance method, or nil if unavailable |
| `classMethodSource(selector)` | Source for a class-side method, or nil if unavailable |
| `defines(selector)` | True if the instance method is defined directly on this class |
| `definesClass(selector)` | True if the class-side method is defined directly on this class |

### Array

| Method | Description |
|--------|-------------|
| `at(index)` | Get element at index |
| `length` | Number of elements |
| `push(value)` | Append element (mutates, returns self) |
| `each(block)` | Iterate with a block |
| `map(block)` | Transform each element |
| `filter(block)` | Keep elements where block returns true |
| `reject(block)` | Keep elements where block returns false |
| `reduce(initial, block)` | Fold into a single value |
| `inject(initial, block)` | Alias for `reduce` |
| `flatMap(block)` | Map then flatten one level |
| `first` | First element or nil |
| `last` | Last element or nil |
| `isEmpty` | True if length is 0 |
| `contains(value)` | True if value is in the array |
| `detect(block)` | First element where block returns true, or nil |
| `anySatisfy(block)` | True if any element satisfies the block |
| `allSatisfy(block)` | True if every element satisfies the block |
| `indexOf(value)` | Index of first occurrence, or -1 |
| `reverse` | New array in reverse order |
| `zip(other)` | Pair elements from two arrays |
| `sort()` | Natural ordering (integers, floats, strings) |
| `take(n)` | First n elements |
| `drop(n)` | All elements after the first n |
| `unique` | Remove duplicates (by string representation) |
| `chunk(n)` | Split into arrays of size n |
| `join(sep)` | Join elements into a string with separator |
| `eachWithIndex(block)` | Iterate with `(item, index)` |
| `sort(block)` | Custom comparator: `(a, b) => a > b` |

### Dict

| Method | Description |
|--------|-------------|
| `at(key)` | Get value for key, or nil |
| `length` | Number of entries |
| `keys` | Array of all keys |
| `values` | Array of all values |
| `containsKey(key)` | True if key exists |
| `merge(other)` | New dict with other's entries merged in |
| `remove(key)` | New dict without the given key |
| `each(block)` | Iterate with `(key, value)` |
| `iterator` | Returns iterator yielding `[key, value]` pairs |

### String

| Method | Description |
|--------|-------------|
| `length` | Number of characters (runes) |
| `++` | Concatenation operator |
| `<` | Lexicographic comparison |
| `split(sep)` | Split into array of strings |
| `trim` | Remove leading/trailing whitespace |
| `contains(sub)` | True if substring is present |
| `toUpper` | Uppercase copy |
| `toLower` | Lowercase copy |
| `substring(start, end)` | Substring by rune indices |
| `matchesRegex(pattern)` | True if regex matches |
| `findRegex(pattern)` | First match or nil |
| `findAllRegex(pattern)` | Array of all matches |
| `replaceRegex(pattern, replacement)` | Replace all matches |
| `toInteger` | Parse as integer, nil on failure |
| `toFloat` | Parse as float, nil on failure |
| `startsWith(prefix)` | True if string starts with prefix |
| `endsWith(suffix)` | True if string ends with suffix |
| `replace(old, new)` | Replace all occurrences |
| `repeat(n)` | Repeat string n times |
| `padLeft(width, char)` | Pad on the left to width |
| `padRight(width, char)` | Pad on the right to width |

### Integer and Float

| Method | Description |
|--------|-------------|
| `abs` | Absolute value |
| `min(other)` | Smaller of the two |
| `max(other)` | Larger of the two |
| `sqrt` | Square root (returns Float) |
| `toFloat` | Convert Integer to Float |
| `toInteger` | Convert Float to Integer (truncates) |

### Math Module

| Member | Description |
|--------|-------------|
| `Math.pi` | 3.141592653589793 |
| `Math.e` | 2.718281828459045 |
| `Math.floor(n)` | Round down to integer |
| `Math.ceil(n)` | Round up to integer |
| `Math.round(n)` | Round to nearest integer |
| `Math.abs(n)` | Absolute value |
| `Math.min(a, b)` | Smaller of two numbers |
| `Math.max(a, b)` | Larger of two numbers |
| `Math.pow(base, exp)` | Exponentiation |
| `Math.random()` | Random float in [0, 1) |

### JSON Module

| Method | Description |
|--------|-------------|
| `JSON.parse(string)` | Parse JSON string to Dict/Array/primitive |
| `JSON.stringify(value)` | Convert value to JSON string |

### HTTP Module

| Method | Description |
|--------|-------------|
| `HTTP.get(url)` | GET request, returns `#{"status": int, "body": string}` |
| `HTTP.post(url, body, contentType?)` | POST request, same return format |

### Env Module

| Method | Description |
|--------|-------------|
| `Env.get(name)` | Get environment variable, nil if not set |
| `Env.set(name, value)` | Set environment variable |
| `Env.all()` | Dict of all environment variables |

### Process Module

| Method | Description |
|--------|-------------|
| `Process.exec(command)` | Run shell command, returns `#{"stdout", "stderr", "exitCode"}` |
| `Process.args()` | Array of command-line arguments |

### All Types

| Method | Description |
|--------|-------------|
| `toString` | String representation |

### Future

| Method | Description |
|--------|-------------|
| `done` | True if resolved (non-blocking) |
| `toString` | `"<future>"` or `"<future:resolved>"` |

Use `await future` to block on the result. If the spawned work threw an exception, `await` re-throws it.

### Globals

| Function | Description |
|----------|-------------|
| `print(args...)` | Print without newline |
| `println(args...)` | Print with newline |
| `readLine` | Read a line from stdin |
| `clock()` | Seconds since epoch (float) |
| `exit(code)` | Exit with status code |

### FileStream

| Method | Description |
|--------|-------------|
| `FileStream.open(path)` | Open for reading |
| `FileStream.create(path)` | Create/truncate for writing |
| `FileStream.exists(path)` | Check if file exists |
| `stream.contents` | Read entire file as string |
| `stream.nextLine` | Read next line, nil at EOF |
| `stream.write(text)` | Write string |
| `stream.writeLine(text)` | Write string + newline |
| `stream.close` | Close the stream |

## Tooling

### Formatting and Checking

```bash
newtalk fmt                    # format all .nt files in current directory
newtalk fmt file.nt            # format specific file
newtalk check file.nt          # check for parse errors and semantic issues
```

`newtalk check` reports both parse errors (up to 10 per file) and semantic warnings. Parse errors and type mismatches cause a non-zero exit code. Warnings (unused variables, unreachable code) are printed but don't fail the check.

## Building from Source

Requires Go 1.22+. No external dependencies.

```bash
git clone https://github.com/damonswayn/newtalk.git
cd newtalk
make build
make test
```

## Editor Support

### VS Code

The `editors/vscode-newtalk/` extension provides:
- Syntax highlighting (TextMate grammar)
- Real-time diagnostics via LSP (parse errors, type mismatches, unused variables, unreachable code)
- Hover information (function signatures, class names, builtin docs)
- Go-to-definition for symbols in the same file
- Find all references for any identifier
- Rename symbol across the current file (builtins are protected)
- Auto-completion for builtins, symbols, and module members
- Document symbol outline

Setup:

```bash
# Build the LSP server
make build.lsp

# Ensure newtalk-lsp is in your PATH
export PATH="$PATH:$(pwd)"

# Install the extension (symlink)
ln -s $(pwd)/editors/vscode-newtalk ~/.vscode/extensions/newtalk

# Build the extension (requires Node.js)
cd editors/vscode-newtalk
npm install
npm run compile
```

Reload VS Code and open any `.nt` file. The LSP path is configurable via `newtalk.lsp.path` in VS Code settings.

## Examples

The `examples/` directory contains programs demonstrating each feature:

| File | Demonstrates |
|------|-------------|
| `hello.nt` | Variables, string concatenation |
| `point.nt` | Classes, operator overloading, keyword messages |
| `fibonacci.nt` | Blocks, recursion, while loops |
| `animals.nt` | Inheritance, method overriding |
| `control_flow.nt` | if/else, while, for-in, match, blocks |
| `collections.nt` | Arrays, dicts, ranges |
| `modules.nt` | Modules, imports, functional operations |
| `print_demo.nt` | print/println with various types |
| `filestream.nt` | File I/O, regex, timing |
| `error_handling.nt` | try/catch/throw, interpolation, stdlib |
| `actors.nt` | spawn, await, actor declarations |
| `require/` | Multi-file imports with require |
| `custom_collection.nt` | Iterable/ArrayAccess traits, subscript syntax |
| `calculator_test.nt` | SUnit-style testing with TestCase |
| `collections_test.nt` | Array, Dict, String test suites |
| `language_test.nt` | Inheritance, control flow, closures, error handling |
