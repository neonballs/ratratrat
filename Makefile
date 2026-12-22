.PHONY: all linux windows install desktop undesktop clean test

all: linux install desktop

# GOAMD64=v3 enables AVX2 (Sandy Bridge+ / all modern x86-64); -s -w strips symbols.
GOFLAGS := -trimpath -ldflags="-s -w"
ARCH := GOAMD64=v3

linux:
	$(ARCH) go build $(GOFLAGS) -o ratratrat ./cmd/ratratrat
	$(ARCH) go build $(GOFLAGS) -o ratserver ./cmd/ratserver

windows:
	GOOS=windows GOARCH=amd64 $(ARCH) go build $(GOFLAGS) -o ratratrat.exe ./cmd/ratratrat
	GOOS=windows GOARCH=amd64 $(ARCH) go build $(GOFLAGS) -o ratserver.exe ./cmd/ratserver

# Install the binaries into ~/.local/bin (put it on PATH to run "ratratrat").
BIN_DIR := $(HOME)/.local/bin

install: linux
	@mkdir -p "$(BIN_DIR)"
	@cp -f ratratrat "$(BIN_DIR)/ratratrat"
	@cp -f ratserver "$(BIN_DIR)/ratserver"
	@chmod 755 "$(BIN_DIR)/ratratrat" "$(BIN_DIR)/ratserver"
	@echo "installed $(BIN_DIR)/ratratrat and $(BIN_DIR)/ratserver"

uninstall:
	@rm -f "$(BIN_DIR)/ratratrat" "$(BIN_DIR)/ratserver"
	@echo "removed from $(BIN_DIR)"

# Install a .desktop entry so the game shows up in the application launcher.
DESKTOP_DIR  := $(HOME)/.local/share/applications
DESKTOP_FILE := $(DESKTOP_DIR)/ratratrat.desktop

desktop: linux
	@mkdir -p "$(DESKTOP_DIR)"
	@printf '%s\n' \
		'[Desktop Entry]' \
		'Type=Application' \
		'Name=Ratratrat' \
		'Comment=Low-poly rat arena shooter' \
		'Exec=$(BIN_DIR)/ratratrat' \
		'Path=$(CURDIR)' \
		'TryExec=$(BIN_DIR)/ratratrat' \
		'Icon=$(CURDIR)/assets/ratratrat.png' \
		'Terminal=false' \
		'Categories=Game;ActionGame;' \
		'Keywords=rat;fps;shooter;quake;arena;' \
		'StartupNotify=false' \
		> "$(DESKTOP_FILE)"
	@chmod 644 "$(DESKTOP_FILE)"
	@if command -v desktop-file-validate >/dev/null 2>&1; then desktop-file-validate "$(DESKTOP_FILE)" && echo "desktop file OK"; fi
	@if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database "$(DESKTOP_DIR)" >/dev/null 2>&1 || true; fi
	@echo "installed $(DESKTOP_FILE)"

undesktop:
	@rm -f "$(DESKTOP_FILE)"
	@echo "removed $(DESKTOP_FILE)"

test:
	go test ./...

clean:
	rm -f ratratrat ratserver ratratrat.exe ratserver.exe
