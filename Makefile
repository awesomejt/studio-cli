BINARY     := studio
BUILD_DIR  := builds
MODULE     := github.com/jasongtaylor/studio-cli
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
VERSION    := $(shell git describe --tags --always 2>/dev/null || echo dev)
LDFLAGS    := -X $(MODULE)/commands.Version=$(VERSION) -X $(MODULE)/commands.Commit=$(COMMIT)

PLATFORMS  := linux/amd64 linux/arm64 darwin/arm64

.PHONY: all build test lint clean cross snapshot release

all: build

build: $(BUILD_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) .

$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)

test:
	go test ./...

lint:
	go vet ./...

cross: $(BUILD_DIR)
	$(foreach PAIR,$(PLATFORMS), \
		$(eval OS   := $(word 1,$(subst /, ,$(PAIR)))) \
		$(eval ARCH := $(word 2,$(subst /, ,$(PAIR)))) \
		GOOS=$(OS) GOARCH=$(ARCH) go build -ldflags "$(LDFLAGS)" \
			-o $(BUILD_DIR)/$(BINARY)-$(OS)-$(ARCH) . ; \
	)

clean:
	rm -rf $(BUILD_DIR) dist/

# Build snapshot archives via goreleaser (no git tag required)
snapshot:
	goreleaser release --snapshot --clean

# Cut a release (requires a git tag and GITHUB_TOKEN)
release:
	goreleaser release --clean
