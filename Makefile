PWD=$(shell pwd)
GOCMD=go
GOMOD=$(GOCMD) mod
GOBUILD=$(GOCMD) build
SRC_DIR=.
BUILD_DIR=./build
GO_BINARY_NAME=libgo-host.so
C_BINARY_NAME=c_host

all: build-plugins build-go-host build-c-host

clean:
	rm -rf $(BUILD_DIR)
	find $(SRC_DIR) -mindepth 2 -type f -name "Makefile" -execdir $(MAKE) clean \;

tidy:
	find $(SRC_DIR) -type f -name "go.mod" -execdir $(GOMOD) tidy \;

build-plugins:
	@find $(SRC_DIR)/plugins -maxdepth 2 -type f -name "go.mod" -execdir $(MAKE) all GOBUILD='$(GOBUILD)' BUILD_DIR='$(PWD)/$(BUILD_DIR)/plugins' GOMOD='$(GOMOD)' \;

build-go-host:
	cd go_host && $(MAKE) build GOBUILD='$(GOBUILD)' BUILD_DIR='$(PWD)/c_host' BINARY_NAME='$(GO_BINARY_NAME)' GOMOD='$(GOMOD)'
	cd go_host && $(MAKE) build GOBUILD='$(GOBUILD)' BUILD_DIR='$(PWD)/$(BUILD_DIR)' BINARY_NAME='$(GO_BINARY_NAME)' GOMOD='$(GOMOD)'

build-c-host:
	cd c_host && $(MAKE) build GOBUILD='$(GOBUILD)' BUILD_DIR='$(PWD)/$(BUILD_DIR)' BINARY_NAME='$(C_BINARY_NAME)'

run:
	cd $(BUILD_DIR) && GODEBUG=cgocheck=0 ./$(C_BINARY_NAME)
