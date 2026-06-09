.PHONY: build test clean install help run

BINARY_NAME=vibecopy
VERSION=0.1.0
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags "-X main.Version=$(VERSION)"

help:
	@echo "vibecopy - Smart Clipboard Formatter"
	@echo ""
	@echo "Usage:"
	@echo "  make build          - Build binary for current platform"
	@echo "  make build-macos    - Build for macOS (x86_64 and arm64)"
	@echo "  make build-app      - Build macOS .app bundle (VibecopyMenu + vibecopy)"
	@echo "  make build-swift    - Build Swift menu bar binary only"
	@echo "  make test           - Run tests"
	@echo "  make install        - Install binary to ~/.local/bin"
	@echo "  make install-system - Install binary to /usr/local/bin (requires sudo)"
	@echo "  make install-app    - Install .app bundle to /Applications/Vibecopy.app"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make run            - Run without installing"
	@echo ""
	@echo "Daemon lifecycle (launchd-managed):"
	@echo "  make daemon-install   - Install .app + load launchd + start"
	@echo "  make daemon-start     - Start the daemon"
	@echo "  make daemon-stop      - Stop the daemon"
	@echo "  make daemon-restart   - Rebuild .app + restart (use this during dev)"
	@echo "  make daemon-status    - Show daemon state + recent logs"
	@echo "  make daemon-uninstall - Remove launchd plist (leaves .app)"
	@echo "  make reset            - Full reset to vanilla (wipes app, plist, TCC grants)"
	@echo ""
	@echo "Code signing:"
	@echo "  make sign-setup       - Create self-signed cert (one-time; AX grant survives rebuilds)"
	@echo "  (without sign-setup, build-app uses ad-hoc; AX re-grant required per rebuild)"
	@echo ""

build:
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME) .

build-macos:
	GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME)-amd64 .
	GOOS=darwin GOARCH=arm64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME)-arm64 .

test:
	$(GO) test $(GOFLAGS) -cover ./...

test-verbose:
	$(GO) test $(GOFLAGS) -cover -v ./...

test-coverage:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

build-swift:
	@echo "Building Swift menu bar app..."
	swiftc -O \
		swift/main.swift \
		swift/AppDelegate.swift \
		swift/MenuBarController.swift \
		swift/PreviewWindow.swift \
		swift/StateWatcher.swift \
		-framework Cocoa -framework SwiftUI \
		-target arm64-apple-macos11 \
		-o Vibecopy.app/Contents/MacOS/VibecopyMenu
	@echo "Built VibecopyMenu"

SIGN_IDENTITY=Vibecopy Dev
KEYCHAIN=$(HOME)/Library/Keychains/login.keychain-db

# Create a self-signed code signing cert "Vibecopy Dev" in the login keychain.
# Stable identity across rebuilds, so macOS TCC accessibility grants survive
# every `make daemon-restart`. Free; no Apple Developer ID required.
# Run once — subsequent build-app invocations detect the cert and sign with it.
sign-setup:
	@if security find-certificate -c "$(SIGN_IDENTITY)" "$(KEYCHAIN)" >/dev/null 2>&1; then \
		echo "✓ '$(SIGN_IDENTITY)' cert already exists in login keychain"; \
	else \
		echo "Creating self-signed '$(SIGN_IDENTITY)' code-signing certificate..."; \
		printf '%s\n' \
			'[ req ]' \
			'distinguished_name = req_dn' \
			'prompt = no' \
			'x509_extensions = v3_ca' \
			'[ req_dn ]' \
			'CN = $(SIGN_IDENTITY)' \
			'O = Vibecopy' \
			'[ v3_ca ]' \
			'basicConstraints = critical, CA:TRUE' \
			'keyUsage = critical, digitalSignature' \
			'extendedKeyUsage = codeSigning' \
			> /tmp/vibecopy-cert.conf; \
		openssl req -x509 -newkey rsa:2048 -keyout /tmp/vibecopy.key \
			-out /tmp/vibecopy.crt -days 3650 -nodes \
			-config /tmp/vibecopy-cert.conf 2>/dev/null; \
		openssl pkcs12 -export -inkey /tmp/vibecopy.key -in /tmp/vibecopy.crt \
			-out /tmp/vibecopy.p12 -password pass:vibecopy -legacy 2>/dev/null; \
		security import /tmp/vibecopy.p12 -k "$(KEYCHAIN)" -P vibecopy \
			-T /usr/bin/codesign 2>&1; \
		rm -f /tmp/vibecopy.key /tmp/vibecopy.crt /tmp/vibecopy.p12 /tmp/vibecopy-cert.conf; \
		echo ""; \
		echo "✓ Cert installed. build-app will now sign with stable identity."; \
		echo "  AX grant should persist across rebuilds from this point on."; \
	fi

build-app: build-go-daemon build-swift
	@echo "Writing Info.plist and PkgInfo..."
	printf '%s\n' '<?xml version="1.0" encoding="UTF-8"?>' \
		'<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' \
		'<plist version="1.0">' \
		'<dict>' \
		'    <key>CFBundleDevelopmentRegion</key>' \
		'    <string>en</string>' \
		'    <key>CFBundleExecutable</key>' \
		'    <string>VibecopyMenu</string>' \
		'    <key>CFBundleIdentifier</key>' \
		'    <string>com.vibecopy.daemon</string>' \
		'    <key>CFBundleInfoDictionaryVersion</key>' \
		'    <string>6.0</string>' \
		'    <key>CFBundleName</key>' \
		'    <string>Vibecopy</string>' \
		'    <key>CFBundleDisplayName</key>' \
		'    <string>Vibecopy</string>' \
		'    <key>CFBundlePackageType</key>' \
		'    <string>APPL</string>' \
		'    <key>CFBundleShortVersionString</key>' \
		'    <string>$(VERSION)</string>' \
		'    <key>CFBundleVersion</key>' \
		'    <string>$(VERSION)</string>' \
		'    <key>CFBundleSignature</key>' \
		'    <string>????</string>' \
		'    <key>LSMinimumSystemVersion</key>' \
		'    <string>11.0</string>' \
		'    <key>LSUIElement</key>' \
		'    <true/>' \
		'    <key>NSHighResolutionCapable</key>' \
		'    <true/>' \
		'    <key>NSPrincipalClass</key>' \
		'    <string>NSApplication</string>' \
		'</dict>' \
		'</plist>' > Vibecopy.app/Contents/Info.plist
	printf 'APPL????' > Vibecopy.app/Contents/PkgInfo
	@if security find-certificate -c "$(SIGN_IDENTITY)" "$(KEYCHAIN)" >/dev/null 2>&1; then \
		codesign --force --deep --sign "$(SIGN_IDENTITY)" Vibecopy.app 2>/dev/null \
			&& echo "Signed Vibecopy.app with '$(SIGN_IDENTITY)' (stable identity — AX grant persists across rebuilds)" \
			|| (echo "WARN: signing with '$(SIGN_IDENTITY)' failed, falling back to ad-hoc" && codesign --force --deep --sign - Vibecopy.app 2>/dev/null); \
	else \
		codesign --force --deep --sign - Vibecopy.app 2>/dev/null && echo "Ad-hoc signed Vibecopy.app (run 'make sign-setup' for stable identity that survives rebuilds)" || echo "WARN: codesign failed (continuing)"; \
	fi
	@echo "Built Vibecopy.app (VibecopyMenu + vibecopy)"

build-go-daemon:
	rm -rf Vibecopy.app
	mkdir -p Vibecopy.app/Contents/MacOS
	mkdir -p Vibecopy.app/Contents/Resources
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o Vibecopy.app/Contents/MacOS/vibecopy .

clean:
	$(GO) clean
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-amd64
	rm -f $(BINARY_NAME)-arm64
	rm -rf Vibecopy.app
	rm -f coverage.out coverage.html
	rm -f swift/*.o swift/*.d  # Swift intermediate objects (if any)

install: build
	mkdir -p ~/.local/bin
	cp $(BINARY_NAME) ~/.local/bin/
	@echo "Installed to ~/.local/bin/$(BINARY_NAME)"

install-system: build
	sudo mkdir -p /usr/local/bin
	sudo cp $(BINARY_NAME) /usr/local/bin/
	@echo "Installed to /usr/local/bin/$(BINARY_NAME)"

install-app: build-app
	rm -rf /Applications/Vibecopy.app
	cp -R Vibecopy.app /Applications/Vibecopy.app
	@echo "Installed to /Applications/Vibecopy.app"
	@echo "Launch with: open /Applications/Vibecopy.app"
	@echo "launchd will run VibecopyMenu, which spawns the Go daemon as a child"

run: build
	./$(BINARY_NAME)

# --- Daemon lifecycle (launchd-managed; same path brew services will use) ---
PLIST_SRC=LaunchAgents/com.vibecopy.daemon.plist
PLIST_DST=$(HOME)/Library/LaunchAgents/com.vibecopy.daemon.plist
LAUNCHD_LABEL=gui/$(shell id -u)/com.vibecopy.daemon

daemon-install: install-app
	@mkdir -p $(HOME)/Library/LaunchAgents
	@cp $(PLIST_SRC) $(PLIST_DST)
	@launchctl bootstrap gui/$(shell id -u) $(PLIST_DST) 2>/dev/null || true
	@launchctl kickstart -k $(LAUNCHD_LABEL)
	@echo "Daemon installed and started via launchd. View logs: tail -f /tmp/vibecopy.log"

daemon-start:
	@launchctl bootstrap gui/$(shell id -u) $(PLIST_DST) 2>/dev/null || true
	@launchctl kickstart $(LAUNCHD_LABEL)
	@echo "Daemon started"

daemon-stop:
	@launchctl bootout $(LAUNCHD_LABEL) 2>/dev/null || true
	@echo "Daemon stopped"

daemon-restart: build-app
	@rm -rf /Applications/Vibecopy.app
	@cp -R Vibecopy.app /Applications/Vibecopy.app
	@launchctl kickstart -k $(LAUNCHD_LABEL) || ( \
		launchctl bootstrap gui/$(shell id -u) $(PLIST_DST) && \
		launchctl kickstart $(LAUNCHD_LABEL) )
	@echo "Daemon restarted (rebuilt .app + kickstart -k)"

daemon-status:
	@launchctl print $(LAUNCHD_LABEL) 2>/dev/null | grep -E "state|pid|last exit" | head -5 || echo "Daemon not loaded"
	@echo "--- last 10 log lines ---"
	@tail -n 10 /tmp/vibecopy.log 2>/dev/null || echo "(no log yet)"

daemon-uninstall:
	@launchctl bootout $(LAUNCHD_LABEL) 2>/dev/null || true
	@rm -f $(PLIST_DST)
	@echo "Daemon uninstalled (plist removed, .app left in place)"

# Full reset to vanilla state — useful for testing the first-run flow from scratch
# Wipes: launchd entry, plist, .app, accessibility grant, input-monitoring grant,
# sentinel files. Leaves: the dev binary in the repo, logs, build artifacts.
reset:
	@echo "Stopping daemon..."
	@launchctl bootout $(LAUNCHD_LABEL) 2>/dev/null || true
	@echo "Resetting Accessibility grant for com.vibecopy.daemon..."
	@tccutil reset Accessibility com.vibecopy.daemon || echo "  (tccutil could not resolve — bundle may already be missing)"
	@echo "Resetting Input Monitoring (ListenEvent) grant for com.vibecopy.daemon..."
	@tccutil reset ListenEvent com.vibecopy.daemon || echo "  (tccutil could not resolve — bundle may already be missing)"
	@echo "Removing launchd plist..."
	@rm -f $(PLIST_DST)
	@echo "Removing /Applications/Vibecopy.app..."
	@rm -rf /Applications/Vibecopy.app
	@echo "Removing log files..."
	@rm -f /tmp/vibecopy.log
	@echo ""
	@echo "✓ Grants cleared. Opening Accessibility settings — if you want"
	@echo "  the Vibecopy row gone entirely, select it and click −"
	@echo "  (Apple doesn't expose a programmatic API to remove the row)."
	@open "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"
	@echo ""
	@echo "Next:  make daemon-install"

review: build
	@for f in testdata/*.txt; do \
		name=$$(basename $$f .txt); \
		echo ""; \
		printf '=%.0s' {1..60}; echo ""; \
		echo "fixture: $$name"; \
		printf '=%.0s' {1..60}; echo ""; \
		./$(BINARY_NAME) --fixture $$name --print; \
		echo ""; \
	done

deps:
	$(GO) mod download
	$(GO) mod tidy

fmt:
	$(GO) fmt ./...

lint:
	golangci-lint run ./...

vet:
	$(GO) vet ./...

dev-setup: deps
	@echo "Development environment ready"
	@echo "Run 'make test' to verify everything works"

.PHONY: all build build-macos build-app build-go-daemon build-swift test test-verbose test-coverage clean install install-system install-app run review deps fmt lint vet dev-setup help daemon-install daemon-start daemon-stop daemon-restart daemon-status daemon-uninstall reset
