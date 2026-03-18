# Makefile
BUILD_DIR=build
GO_BUILD=go build

# Web assembly
GOOS=js
GOARCH=wasm
WEB_OUTPUT=build/web/gobcodec.wasm
PKG=./wasm
WASM_EXEC=$(shell go env GOROOT)/lib/wasm/wasm_exec.js

#Android
ANDROID_OUT=$(BUILD_DIR)/android
MOBILE_DIR=mobile
ANDROID_ARCH=arm64

# build web assembly
.PHONY: web
web:
	@echo "clean old file"
	rm -rf build/web

	@echo "Building web gobcodec.wasm..."
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(WEB_OUTPUT) $(PKG)
	cp $(WASM_EXEC) build/web/

.PHONY: clean-web
clean-web:
	rm -rf $(WEB_OUTPUT) wasm_exec.js


# ----------------------
# Android build
.PHONY: android
android:
	@echo "clean old file"
	rm -rf build/android

	@echo "Building Android gobcodec.aar..."
	mkdir -p build/android
	# Install gomobile if not already
	go get golang.org/x/mobile/bind
	gomobile init
	gomobile bind -target=android -o build/android/gobcodec.aar ./mobile
	@echo "Done! Output: build/android/gobcodec.aar"


# ----------------------
# iOS build
.PHONY: ios
ios:
	@echo "clean old file"
	rm -rf build/ios

	@echo "Building iOS gobcodec.aar..."
	mkdir -p build/android
	# Install gomobile if not already
	go get golang.org/x/mobile/bind
	GOARCH=arm64 gomobile bind -target=ios -o build/ios/gobcodec.xcframework ./mobile



.PHONY: mac
mac:
	@echo "clean old file"
	rm -rf build/macos

	@echo "Building macOS gobcodec..."
	mkdir -p build/macos
	# Install gomobile if not already
	go get golang.org/x/mobile/bind
	gomobile bind -target=macos -o build/macos/gobcodec.xcframework ./mobile

