GO ?= go

.PHONY: build test check install uninstall
build:
	$(GO) build -o bin/ator ./cmd/ator

install: build
	@mkdir -p "$${PREFIX:-$$HOME/.local}/bin"
	cp bin/ator "$${PREFIX:-$$HOME/.local}/bin/ator"
	@echo "Installed ator to $${PREFIX:-$$HOME/.local}/bin/ator"

uninstall:
	rm -f "$${PREFIX:-$$HOME/.local}/bin/ator"
test:
	$(GO) test -race ./...
check:
	$(GO) vet ./...
	$(GO) test -race ./...
