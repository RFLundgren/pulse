# Makefile for Navidrome Pulse Plugin

PLUGIN_NAME = pulse
WASM_FILE = $(PLUGIN_NAME).wasm
MANIFEST = manifest.json
NDP_FILE = $(PLUGIN_NAME).ndp

.PHONY: all build package clean

all: build package

build:
	@echo "Building Wasm module with TinyGo..."
	tinygo build -o $(WASM_FILE) -target=wasi main.go

package: build
	@echo "Packaging into $(NDP_FILE)..."
	powershell.exe -NoProfile -Command "Compress-Archive -Path $(WASM_FILE), $(MANIFEST) -DestinationPath $(NDP_FILE) -Force"

clean:
	@echo "Cleaning up..."
	@if exist $(WASM_FILE) del $(WASM_FILE)
	@if exist $(NDP_FILE) del $(NDP_FILE)
