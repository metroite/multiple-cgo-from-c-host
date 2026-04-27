PWD=$(shell pwd)
GOCMD=go
GOMOD=$(GOCMD) mod
GOBUILD=$(GOCMD) build
GOLIST=$(GOCMD) list
GOTOOL=$(GOCMD) tool
SRC_DIR=.
BUILD_DIR=./build

PLUGIN_NAME = $(notdir $(PWD))

all: all-symbols all-plugin
all-symbols: prep-symbols build-symbols
all-plugin: prep-plugin build-plugin

clean:
	-rm -rf $(BUILD_DIR)
	-rm -rf $(SRC_DIR)/symbols

prep-plugin:
	@if [ ! -f $(SRC_DIR)/go.mod ]; then \
		cd $(SRC_DIR) && $(GOMOD) init $(PLUGIN_NAME); \
	fi
	@if [ ! -f $(SRC_DIR)/main.go ]; then \
		printf "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hi\")\n}\n" > $(SRC_DIR)/main.go; \
	fi
	@cd $(SRC_DIR) && $(GOMOD) tidy

build-plugin:
	@find $(SRC_DIR) -path $(SRC_DIR)/symbols -prune -o -type f -name "*.go" -exec cp {} $(BUILD_DIR)/$(PLUGIN_NAME)/ > /dev/null 2>&1 \;

prep-symbols:
	@echo DO NOT USE SYMBOLS IF YOU MUST NOT

	-@rm -rf $(SRC_DIR)/symbols
	@mkdir -p $(SRC_DIR)/symbols
	@printf "package main\n\nimport \"fmt\"\nimport \"reflect\"\n\nvar Symbols = map[string]map[string]reflect.Value{}\n\nfunc GetSymbols() *map[string]map[string]reflect.Value {\n\treturn &Symbols\n}\n\nfunc main() { fmt.Println(\"symbols loaded\") }\n" > $(SRC_DIR)/symbols/manifest.go; \

	@echo Extracting Symbols in Plugin: $(PLUGIN_NAME)...
	@$(GOLIST) -mod=mod -m -f '{{if and (not .Indirect) (not .Main)}}{{.Path}}{{end}}' all | xargs -I {} bash -c 'cd $(SRC_DIR)/symbols && echo -e "\t$$0" && yaegi extract -name main "$$0"' {}
	@bash -c "cd $(SRC_DIR)/symbols && $(GOMOD) init symbols" > /dev/null 2>&1
	@bash -c "cd $(SRC_DIR)/symbols && $(GOMOD) tidy" > /dev/null 2>&1

build-symbols:
	@mkdir -p $(BUILD_DIR)/$(PLUGIN_NAME)
	@echo Compiling Symbols for Plugin: $(PLUGIN_NAME)...
	@cd $(SRC_DIR)/symbols && GO111MODULE=on $(GOLIST) -export -deps -f '{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}' . > importcfg
	@OUT=$(abspath $(BUILD_DIR)/$(PLUGIN_NAME)/symbols.o); \
	cd $(SRC_DIR)/symbols && GO111MODULE=on $(GOTOOL) compile -o $$OUT -importcfg importcfg manifest.go
	@rm $(SRC_DIR)/symbols/importcfg
