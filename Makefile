.PHONY: test test-race test-coverage bench lint vet build clean docker

BINARY := pdf2txt
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

test:
	go test -v ./...

test-race:
	go test -v -race ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

bench:
	go test -bench=. -benchmem -run=^$$ ./...

lint:
	golangci-lint run ./...

vet:
	go vet ./...

build:
	CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(BINARY) ./cmd/pdf2txt

clean:
	rm -rf bin/ coverage.out

docker:
	docker build -t pdf2txt:latest .
