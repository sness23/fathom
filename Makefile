.PHONY: build install test clean deps

# Build all binaries
build: deps
	go build -o bin/fathom ./cmd/fathom
	go build -o bin/fathom-agent ./cmd/fathom-agent
	go build -o bin/fathom-server ./cmd/fathom-server

# Install to $GOPATH/bin
install: deps
	go install ./cmd/fathom
	go install ./cmd/fathom-agent
	go install ./cmd/fathom-server

# Run tests
test:
	go test -v ./...

# Download dependencies
deps:
	go mod download
	go mod tidy

# Remove build artifacts
clean:
	rm -rf bin/
	rm -f fathom fathom-agent fathom-server

# Build only the CLI
fathom: deps
	go build -o bin/fathom ./cmd/fathom

# Build only the agent
agent: deps
	go build -o bin/fathom-agent ./cmd/fathom-agent

# Build only the test server
server: deps
	go build -o bin/fathom-server ./cmd/fathom-server
