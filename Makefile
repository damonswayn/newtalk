.PHONY: test test.unit test.cover test.race test.nt test.mutation test.mutation.lexer test.mutation.parser test.mutation.gremlins.runtime.dry test.mutation.gremlins.runtime build install clean

GO_MUTATION_CACHE := /tmp/newtalk-gotest-cache
GO_MUTATION_MODCACHE := /tmp/newtalk-gomod-cache
GREMLINS_RUNTIME_SPIKE_OUTPUT := mutation-reports/gremlins-runtime-spike.json
GREMLINS_RUNTIME_SPIKE_EXCLUDES := '(builtins|collection|image|image_load|image_types|object)\.go$$'
GREMLINS_TIMEOUT_COEFFICIENT ?= 20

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

test.race:
	go test -race -count=1 ./...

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

# Gremlins mutation testing spike (requires: gremlins)
# This is intentionally bounded to avoid the large runtime hotspots during evaluation.
test.mutation.gremlins.runtime.dry:
	GOCACHE=$(GO_MUTATION_CACHE) GOMODCACHE=$(GO_MUTATION_MODCACHE) gremlins unleash ./internal/runtime --dry-run --timeout-coefficient $(GREMLINS_TIMEOUT_COEFFICIENT) --output $(GREMLINS_RUNTIME_SPIKE_OUTPUT) --exclude-files $(GREMLINS_RUNTIME_SPIKE_EXCLUDES)

test.mutation.gremlins.runtime:
	GOCACHE=$(GO_MUTATION_CACHE) GOMODCACHE=$(GO_MUTATION_MODCACHE) gremlins unleash ./internal/runtime --timeout-coefficient $(GREMLINS_TIMEOUT_COEFFICIENT) --output $(GREMLINS_RUNTIME_SPIKE_OUTPUT) --exclude-files $(GREMLINS_RUNTIME_SPIKE_EXCLUDES)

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
