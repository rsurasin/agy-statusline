BINARY    := agy-statusline
INSTALL   := $(HOME)/.gemini/antigravity-cli/$(BINARY)

.PHONY: build fmt vet install test coverage clean

build:
	go build -ldflags="-s -w" -o $(BINARY) .

fmt:
	go fmt ./...

vet:
	go vet ./...

install: build
	mkdir -p $(HOME)/.gemini/antigravity-cli
	cp $(BINARY) $(INSTALL)
	chmod +x $(INSTALL)
	@echo ""
	@echo "Installed to $(INSTALL)"
	@echo ""
	@echo "Add this to ~/.gemini/antigravity-cli/settings.json:"
	@echo '  {'
	@echo '    "statusLine": {'
	@echo '      "type": "command",'
	@echo '      "command": "$(INSTALL)"'
	@echo '    }'
	@echo '  }'
	@echo ""
	@echo "Or run inside agy:"
	@echo "  /statusline ~/.gemini/antigravity-cli/$(BINARY)"

test: build
	go test -v -count=1 -cover ./...
	./test.sh

coverage:
	go test -coverprofile=cover.out ./...
	go tool cover -html=cover.out -o cover.html
	@echo "Coverage report: cover.html"

clean:
	rm -f $(BINARY)
	rm -f cover.out cover.html
