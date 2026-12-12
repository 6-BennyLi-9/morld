GO ?= go
BINARY := bin/morld.exe

.PHONY: run build test tidy vet fmt clean

run:
	$(GO) run .

build:
	$(GO) build -o $(BINARY) .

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
