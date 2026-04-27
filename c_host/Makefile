CC=gcc
SRC_DIR=.
BUILD_DIR=./build
BINARY_NAME=c_host

clean:
	-rm -rf $(BUILD_DIR)

build:
	$(CC) -o $(BUILD_DIR)/$(BINARY_NAME) $(SRC_DIR)/main.c -L./ -lgo-host -ldl -Wl,-rpath,$(BUILD_DIR)

run:
	GODEBUG=cgocheck=0 ./$(BINARY_NAME)