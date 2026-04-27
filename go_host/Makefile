GOCMD=go
GOBUILD=$(GOCMD) build
SRC_DIR=.
BUILD_DIR=./build
BINARY_NAME=libgo-host.so

clean:
	-rm -rf $(BUILD_DIR)

build:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -buildmode=c-shared $(SRC_DIR)