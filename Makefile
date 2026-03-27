.PHONY: test test.unit test.nt test.mutation test.mutation.lexer test.mutation.parser build install clean

# Build
build:
	go build -o newtalk ./cmd/newtalk/

install:
	go install ./cmd/newtalk/

build.lsp:
	go build -o newtalk-lsp ./cmd/newtalk-lsp/

install.lsp:
	go install ./cmd/newtalk-lsp/

# Tests
test: test.unit

test.unit:
ifdef FILE
	go test -v -count=1 $(FILE)
else
	go test -v -count=1 ./...
endif

test.cover:
	go test -cover -count=1 ./...

# Run Newtalk test files
test.nt:
	go run ./cmd/newtalk/ test examples/calculator_test.nt examples/collections_test.nt examples/language_test.nt

test.nt.v:
	go run ./cmd/newtalk/ test examples/calculator_test.nt examples/collections_test.nt examples/language_test.nt -v

# Mutation testing (requires: go install github.com/avito-tech/go-mutesting/cmd/go-mutesting@latest)
test.mutation: test.mutation.lexer test.mutation.parser

test.mutation.lexer:
	go-mutesting ./internal/lexer/

test.mutation.parser:
	go-mutesting ./internal/parser/

# Formatting
fmt:
	gofmt -w .

fmt.nt:
	go run ./cmd/newtalk/ fmt examples/*.nt

check:
	go run ./cmd/newtalk/ check examples/*.nt

# Cleanup
clean:
	go clean ./...
