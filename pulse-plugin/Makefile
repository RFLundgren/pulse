# Makefile for Navidrome Pulse Plugin

PLUGIN_NAME = pulse
WASM_FILE = plugin.wasm
MANIFEST = manifest.json
NDP_FILE = $(PLUGIN_NAME).ndp

.PHONY: all build package clean

all: build package

build:
	@echo "Building Wasm module..."
	tinygo build -o $(WASM_FILE) -target wasip1 -buildmode=c-shared -scheduler=none .

package: build
	@echo "Packaging into $(NDP_FILE)..."
	powershell.exe -NoProfile -Command "Add-Type -AssemblyName System.IO.Compression.FileSystem; if (Test-Path '$(NDP_FILE)') { Remove-Item '$(NDP_FILE)' }; \$$z = [System.IO.Compression.ZipFile]::Open('$(NDP_FILE)', 'Create'); [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile(\$$z, '$(WASM_FILE)', '$(WASM_FILE)') | Out-Null; [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile(\$$z, '$(MANIFEST)', '$(MANIFEST)') | Out-Null; \$$z.Dispose()"

clean:
	@echo "Cleaning up..."
	@if exist $(WASM_FILE) del $(WASM_FILE)
	@if exist $(NDP_FILE) del $(NDP_FILE)
