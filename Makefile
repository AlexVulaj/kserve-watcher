BINARY := kserve-watcher
GO := go

.PHONY: build run clean fmt vet

build:
	$(GO) build -o bin/$(BINARY) ./cmd/watcher

run: build
	./bin/$(BINARY)

clean:
	rm -rf bin/

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...
