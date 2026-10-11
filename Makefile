APP=lyrify
CMD=./cmd/lyrify

# Tray backend: newest available on this machine (Ubuntu 20–26).
# Override: make build TRAY=glib|ayatana3|legacy|none
TRAY ?= $(shell \
	if pkg-config --exists ayatana-appindicator-glib 2>/dev/null; then echo glib; \
	elif pkg-config --exists ayatana-appindicator3-0.1 2>/dev/null; then echo ayatana3; \
	elif pkg-config --exists appindicator3-0.1 2>/dev/null; then echo legacy; \
	else echo none; fi)

ifeq ($(TRAY),glib)
TRAY_TAG=tray_glib
else ifeq ($(TRAY),legacy)
TRAY_TAG=tray_legacy
else ifeq ($(TRAY),none)
TRAY_TAG=tray_none
else
TRAY_TAG=tray_ayatana3
endif

GO_TAGS=$(TRAY_TAG)

.PHONY: build run run-overlay run-cli run-cli-stub test tidy pack-gnome-ext tray-info icons release

icons:
	python3 scripts/gen_icons.py

release:
	bash packaging/release.sh


tray-info:
	@echo "TRAY=$(TRAY) GO_TAGS=$(GO_TAGS)"
	@pkg-config --exists ayatana-appindicator-glib && echo "  glib: yes" || echo "  glib: no"
	@pkg-config --exists ayatana-appindicator3-0.1 && echo "  ayatana3: yes" || echo "  ayatana3: no"
	@pkg-config --exists appindicator3-0.1 && echo "  legacy: yes" || echo "  legacy: no"

build:
	@echo "lyrify: compilando con bandeja=$(TRAY) (-tags $(GO_TAGS))"
	go build -tags '$(GO_TAGS)' -o bin/$(APP) $(CMD)

pack-gnome-ext:
	cd extensions/gnome/lyrify@lyrify && gnome-extensions pack --force

# Default: overlay always-on-top (solo letra; hover = tema + controles)
run run-overlay:
	go run -tags '$(GO_TAGS)' $(CMD) --overlay --source=auto --lyrics=lrclib

run-overlay-controls:
	go run -tags '$(GO_TAGS)' $(CMD) --overlay --controls --source=auto --lyrics=lrclib

run-cli:
	go run -tags '$(GO_TAGS)' $(CMD) --cli --source=auto --lyrics=lrclib

run-cli-stub:
	go run -tags '$(GO_TAGS)' $(CMD) --cli --source=stub --lyrics=stub

test:
	go test -tags '$(GO_TAGS)' ./...

tidy:
	go mod tidy
