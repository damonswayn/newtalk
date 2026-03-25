.PHONY: test test.unit test.mutation test.mutation.lexer test.mutation.parser build clean

# Build
build:
	go build ./...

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

# Mutation testing (requires: go install github.com/avito-tech/go-mutesting/cmd/go-mutesting@latest)
test.mutation: test.mutation.lexer test.mutation.parser

test.mutation.lexer:
	go-mutesting ./internal/lexer/

test.mutation.parser:
	go-mutesting ./internal/parser/

# Formatting
fmt:
	gofmt -w .

# Cleanup
clean:
	go clean ./...
