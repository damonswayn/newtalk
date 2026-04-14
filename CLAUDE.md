# Newtalk

A Smalltalk-inspired programming language with C-family syntax, implemented in Go.

## Project Structure

```
cmd/newtalk/         — CLI entry point: lexes, parses, and interprets .nt files
internal/
  lexer/             — Hand-written lexer producing tokens
  parser/            — Recursive descent parser producing AST
  interpreter/       — Tree-walk interpreter
    interpreter.go   — Interpreter struct, Run, helpers
    eval.go          — Expression evaluation (literals, binary/unary, messages, blocks, match)
    exec.go          — Declaration and statement execution (classes, traits, control flow)
    errors.go        — RuntimeError, ReturnSignal, ThrowSignal, TailCallSignal
    callables.go     — Function/method invocation with trampoline for TCO
  runtime/           — Object model (no parser/interpreter dependency)
    object.go        — Object interface, NtInteger, NtFloat, NtString, NtBool, NtNil, NtSymbol
    class.go         — NtClass, NtMethod, NtInstance, NtTrait
    module.go        — NtModule (namespace with member dictionary)
    block.go         — NtBlock (closures), NtBuiltinFunc
    collection.go    — NtArray, NtDict, NtRange
    filestream.go    — NtFileStream, NtFileStreamClass (file I/O)
    env.go           — Scope chain with immutability tracking
    builtins.go      — print, println, Math module, FileStream, readLine, exit, clock
  sema/              — Semantic analysis (gradual type checking, unused vars, unreachable code)
    checker.go       — Checker with scope tracking, type inference, diagnostics
    diagnostic.go    — Diagnostic type with Severity (Error/Warning/Hint)
    methods.go       — Builtin method signature registry
  lsp/               — LSP server (JSON-RPC over stdio)
    server.go        — Request dispatch, handlers, LSP types
    diagnostics.go   — Parse + sema diagnostic pipeline
    symbols.go       — Symbol extraction, token lookup, find references
    builtins.go      — Builtin hover text and completion items
examples/            — .nt example programs
```

## Build and Test

```
make build           — Build the newtalk binary to ./newtalk
make install         — Install newtalk to $GOPATH/bin
make test            — Run all Go tests
make test.unit FILE=path — Run a specific Go test file
make test.cover      — Run Go tests with coverage
make test.nt         — Run all Newtalk example tests (dot output)
make test.nt.v       — Run all Newtalk example tests (verbose)
make build.lsp       — Build the newtalk-lsp binary
make install.lsp     — Install newtalk-lsp to $GOPATH/bin
make fmt             — Format Go code (gofmt)
make fmt.nt          — Format all Newtalk example files
make check           — Parse-check all Newtalk example files
```

## Running Programs

```
go run ./cmd/newtalk/ examples/hello.nt
```

## Language Features (implemented)

- Every value is an object, every operation is a message send
- let (immutable) / var (mutable) bindings
- Integer, float, string, boolean, nil, symbol literals
- Arrays, dicts, ranges
- Classes with single inheritance and trait mixins
- class func (metaclass methods) with inherited constructors
- doesNotUnderstand fallback for dynamic dispatch
- Blocks (closures) with arrow syntax: (x) => expr, (x) => { body }, { body }
- Control flow: if/else, while, for-in, match
- Short-circuit && and ||
- Modules as namespace objects, import for bringing names into scope
- Functional array methods: map, filter, reduce, first, last, isEmpty
- String utilities: split, trim, contains, toUpper, toLower, substring
- Numeric methods: abs, min, max on integers and floats
- Math module: pi, e, floor, ceil, round
- FileStream class: open, create, exists, contents, nextLine, write, writeLine, close
- Regex string methods: matchesRegex, findRegex, findAllRegex, replaceRegex
- I/O globals: readLine (from stdin), exit(code), clock() (seconds since epoch)
- print/println built-in functions
- String interpolation: "Hello, #{name}!" with arbitrary expressions
- Error handling: try/catch/throw/finally with non-resumable exceptions
- Call stack tracking with stack traces in error messages (max 256 frames)
- Type conversions: toString (all types), toInteger/toFloat (String/Integer/Float)
- Array: flatMap, contains, indexOf, reverse, zip, sort (natural and custom comparator)
- Dict: keys, values, merge, containsKey, remove
- String: < comparison operator
- Interactive REPL (no-args mode)
- Concurrency: spawn { body } for async tasks returning futures
- await expr to block on future resolution
- Actor declarations with mailbox-based sequential message dispatch
- Actor instance variables with initializers, init constructor
- Error propagation through futures (await re-throws)
- Thread-safe global environment (sync.RWMutex on Env)
- File imports: require "path/to/file.nt" with relative path resolution and load-once semantics
- Composite imports: import Foo.Bar from "file.nt", import { A, B } from "file.nt"
- Nil-safe navigation: obj?.method returns nil if obj is nil
- Default parameter values: func greet(name = "World")
- Pipe operator: value |> func for function chaining
- String utilities: startsWith, endsWith, replace, repeat, padLeft, padRight
- Math module: random, abs, min, max, pow (plus existing pi, e, floor, ceil, round)
- Array: take, drop, unique, chunk, join, eachWithIndex
- Dict: each, iterator (for-in support), map, filter
- JSON module: parse, stringify
- HTTP module: get, post
- Env module: get, set, all
- Process module: exec, args
- Iterable trait with iterator protocol (map, filter, reduce, flatMap, first, last, isEmpty, contains, indexOf, toArray)
- ArrayAccess trait for indexed access contracts
- Subscript syntax: expr[i] desugars to at, expr[i] = val desugars to atPut
- for-in works on any type responding to iterator/next
- Class reopening supports trait application
- Smalltalk-style image persistence: REPL auto-saves/loads interpreter state to ~/.newtalk/image.json
- :save, :load, :clear REPL commands; --image and --no-image CLI flags
- Serializes classes, traits, instances, closures (via AST printer), actors with state and mailbox
- SUnit-style testing: TestCase base class, assertEqual/assertTrue/assertThrows assertions
- Tail call optimization: tail-position return calls are trampolined, enabling deep recursion
- newtalk test subcommand with auto-discovery of *_test.nt files, -v for verbose, -filter for subset
- Test timing: per-test duration in verbose mode, total duration in summary
- Parser error recovery: collects up to 10 errors per file with sync at declaration/statement boundaries
- Semantic analysis: type mismatch errors, arity checking, unused variable warnings, unreachable code warnings
- LSP server (newtalk-lsp) with diagnostics, hover, go-to-definition, document symbols, completion, find references, rename
- VS Code extension with LSP client integration

## Conventions

- Go 1.22+, no external dependencies
- Hand-written lexer and parser (no generators)
- Tests use standard testing package, table-driven where appropriate
- Commit messages use Bram Moolenaar style: Problem: / Solution:
- Mutation testing via go-mutesting (run only when explicitly requested, it is slow)
