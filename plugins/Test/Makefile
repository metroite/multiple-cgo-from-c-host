PWD=$(shell pwd)
GOCMD=go
GOBUILD=$(GOCMD) build
GOLIST=$(GOCMD) list -mod=mod -m -f '{{if and (not .Indirect) (not .Main)}}{{.Path}}{{end}}' all
SRC_DIR=.
BUILD_DIR=./build

PLUGIN_NAME = $(notdir $(PWD))

all: all-symbols all-plugin
all-symbols: prep-symbols build-symbols
all-plugin: prep-plugin build-plugin

clean:
	rm -rf $(BUILD_DIR)
	rm -rf $(SRC_DIR)/symbols

prep-plugin:
	@if [ ! -f $(SRC_DIR)/go.mod ]; then \
		cd $(SRC_DIR) && go mod init $(PLUGIN_NAME); \
	fi
	@if [ ! -f $(SRC_DIR)/main.go ]; then \
		printf "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hi\")\n}\n" > $(SRC_DIR)/main.go; \
	fi
	@cd $(SRC_DIR) && go mod tidy

build-plugin:
	@find $(SRC_DIR) -path $(SRC_DIR)/symbols -prune -o -type f -name "*.go" -exec cp {} $(BUILD_DIR)/$(PLUGIN_NAME)/ > /dev/null 2>&1 \;

prep-symbols:
	@echo DO NOT USE SYMBOLS IF YOU MUST NOT
	@if [ -f "$(SRC_DIR)/symbols/go.mod" ]; then rm $(SRC_DIR)/symbols/go.mod; fi
	@mkdir -p $(SRC_DIR)/symbols

	@if [ ! -f $(SRC_DIR)/symbols/manifest.go ]; then \
		printf "package main\n\nimport \"C\"\nimport \"reflect\"\nimport \"unsafe\"\nimport \"runtime\"\n\nvar pinner runtime.Pinner\nvar Symbols = map[string]map[string]reflect.Value{}\n\n//export GetSymbols\nfunc GetSymbols() unsafe.Pointer {\n\tpinner.Pin(&Symbols)\n\treturn unsafe.Pointer(&Symbols)\n}\n\nfunc main() {}\n" > $(SRC_DIR)/symbols/manifest.go; \
	fi

	@echo Extracting Symbols...
	@$(GOLIST) | xargs -I {} bash -c 'cd $(SRC_DIR)/symbols && echo -e "\t$$0" && yaegi extract -name main "$$0"' {}
	@bash -c "cd $(SRC_DIR)/symbols && $(GOCMD) mod init symbols" > /dev/null 2>&1
	@bash -c "cd $(SRC_DIR)/symbols && go mod tidy" > /dev/null 2>&1

build-symbols:
	@mkdir -p $(BUILD_DIR)/$(PLUGIN_NAME)
	OUT=$(abspath $(BUILD_DIR)/$(PLUGIN_NAME)/symbols); \
	cd $(SRC_DIR)/symbols && $(GOBUILD) -o $$OUT -buildmode=c-shared .
