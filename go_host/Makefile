PWD=$(shell pwd)
GOCMD=go
GOMOD=$(GOCMD) mod
GOBUILD=$(GOCMD) build
GOROOT=$(shell $(GOCMD) env GOROOT)
SRC_DIR=.
BUILD_DIR=./build
BINARY_NAME=go-host
TMP_DIR=$(BUILD_DIR)/internal_patches

define patch_go
	echo "Patching local go: $(1) to $(2)..."
	mkdir -p $(TMP_DIR)/$(2)
	cp -r $(GOROOT)/src/$(1)/* $(TMP_DIR)/$(2)
	cd $(TMP_DIR)/$(2) && $(GOMOD) init $(2)
	find $(TMP_DIR) -type f -name "*.go" -exec sed -i 's|$(1)|$(2)|g' {} +
	$(GOMOD) edit -replace $(2)=$(PWD)/$(TMP_DIR)/$(2)
	$(GOMOD) edit -require $(2)@v0.0.0
endef

clean:
	-rm -rf $(BUILD_DIR)
	-rm -rf $(GOROOT)/src/cmd/objfile

prepare-go:
	$(call patch_go,cmd/internal,cmd/objfile)
	$(call patch_go,internal/abi,ext/abi)
	$(call patch_go,internal/goarch,ext/goarch)
	$(call patch_go,internal/xcoff,ext/xcoff)
	$(call patch_go,internal/buildcfg,ext/buildcfg)
	$(call patch_go,internal/bisect,ext/bisect)
	$(call patch_go,internal/saferio,ext/saferio)
	$(call patch_go,internal/goexperiment,ext/goexperiment)
	$(GOMOD) tidy

patch-go:
	sudo cp -r $(GOROOT)/src/cmd/internal $(GOROOT)/src/cmd/objfile

build:
	@echo Compiling go-host...
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) --ldflags="-checklinkname=0" $(SRC_DIR)

.PHONY: build patch-go prepare-go clean
