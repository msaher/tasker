.PHONY: build
build:
	go build -o bin/tasker ./cmd/tasker

.PHONY: clean
clean:
	rm -rf bin

.PHONY: install
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
install: build
	go build -o $(DESTDIR)$(BINDIR)/tasker ./cmd/tasker
