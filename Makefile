.PHONY: build test lint install
build:
	go build ./...
test:
	go test ./...
lint:
	go vet ./...
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
install:
	mkdir -p bin
	go build -o bin/workflow-tracker ./cmd/workflow-tracker
	bin/workflow-tracker install
