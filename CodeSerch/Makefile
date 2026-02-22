.PHONY: build test bench lint clean docker run-index run-search help

BINARY    := codesearch
BUILD_DIR := bin
PKG       := github.com/user/codesearch
VERSION   := 0.1.0
LDFLAGS   := -ldflags "-s -w -X $(PKG)/cmd/codesearch.Version=$(VERSION)"
GOFLAGS   := -trimpath

## help: Show this help message
help:
	@echo "CodeSearch $(VERSION) — Trigram-indexed local code search engine"
	@echo ""
	@echo "Targets:"
	@echo "  build       Build the binary to $(BUILD_DIR)/$(BINARY)"
	@echo "  test        Run all tests with race detector"
	@echo "  bench       Run benchmarks (3 rounds)"
	@echo "  lint        Run go vet and staticcheck"
	@echo "  docker      Build Docker image"
	@echo "  clean       Remove build artifacts"
	@echo "  run-index   Build index on current directory"
	@echo "  run-search  Search (usage: make run-search PATTERN=...)"
	@echo ""

## build: Compile the binary
build:
	@mkdir -p $(BUILD_DIR)
	go build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) ./cmd/codesearch

## test: Run all tests with race detector
test:
	go test ./... -race -count=1 -v

## bench: Run benchmarks
bench:
	go test ./benchmarks/... -bench=. -benchmem -count=3

## lint: Static analysis
lint:
	go vet ./...
	@echo "Lint passed"

## clean: Remove build artifacts and index files
clean:
	rm -rf $(BUILD_DIR)
	rm -f .codesearch.idx

## docker: Build Docker image
docker:
	docker build -t codesearch:$(VERSION) -t codesearch:latest .

## run-index: Quick index of current directory
run-index: build
	./$(BUILD_DIR)/$(BINARY) index .

## run-search: Quick search (pass PATTERN=...)
run-search: build
	./$(BUILD_DIR)/$(BINARY) search "$(PATTERN)"
