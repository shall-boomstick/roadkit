# roadkit - GitHub roadmap sync CLI
# Run: make build, make test, make lint

.PHONY: build test lint clean

build:
	go build -o roadkit ./cmd/roadkit

test:
	go test ./...

lint:
	golangci-lint run ./...

clean:
	rm -f roadkit
