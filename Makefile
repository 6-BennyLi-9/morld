GO ?= go
BINARY := bin/morld.exe

.PHONY: run build test tidy vet fmt clean

run:
	$(GO) run ./cmd/morld

build:
	$(GO) build -o $(BINARY) ./cmd/morld

test:
	$(GO) test ./...

tidy:
	$(GO) mod tidy

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

clean:
	$(GO) clean
	rm -rf bin
