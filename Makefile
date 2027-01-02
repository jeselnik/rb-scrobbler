.PHONY: build install get clean test vet fmt embed-keys release $(DISTS) static

API_KEY := ${key}
API_SECRET := ${secret}

DISTS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64/.exe windows/arm64/.exe
TEMP = $(subst /, ,$@)
OS = $(word 1, $(TEMP))
ARCH = $(word 2, $(TEMP))
EXT = $(word 3, $(TEMP))

EXECUTABLE := rb-scrobbler
BUILD_DIR := build
INSTALL_DIR := /usr/local/bin

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/${EXECUTABLE} ./cmd

install: build
	install -m 755 $(BUILD_DIR)/${EXECUTABLE} ${INSTALL_DIR}

get:
	go mod download

clean:
	rm -rf $(BUILD_DIR)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

embed-keys:
	sed -e "s/key/${API_KEY}/g" -e "s/secret/${API_SECRET}/g" -i cmd/api-keys.go

release: clean get $(DISTS) static

$(DISTS):
	mkdir -p $(BUILD_DIR)
	GOOS=$(OS) GOARCH=$(ARCH) go build -o $(BUILD_DIR)/${EXECUTABLE}-$(OS)-$(ARCH)$(EXT) ./cmd

static:
	mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS='linux' GOARCH='amd64' go build -o $(BUILD_DIR)/${EXECUTABLE}-linux-amd64-static ./cmd 
