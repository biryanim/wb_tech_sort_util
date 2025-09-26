BINARY_NAME=sort
MAIN_FILE=main.go
PKG_DIR=pkg/sort
LOCAL_BIN=$(CURDIR)/bin

all: check build test

build:
	go build -o $(LOCAL_BIN)/$(BINARY_NAME) $(MAIN_FILE)

test:
	cd $(PKG_DIR) && go test -v

vet:
	go vet ./...

lint:
	$(LOCAL_BIN)/golint ./...

fmt:
	go fmt ./...

check: fmt vet lint

install-deps:
	GOBIN=$(LOCAL_BIN) go install golang.org/x/lint/golint@latest