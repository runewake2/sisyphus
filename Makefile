# The commands of the three projects: sisyphus (sisyphus, sisyphus-mcp), hephaestus, and sisyphus-dash.
# sisyphus-dash embeds its Svelte front end, so its targets build the front end with npm first.

BIN := .bin
DASH := cmd/sisyphus-dash
WEB := $(DASH)/web
COMMANDS := sisyphus sisyphus-mcp hephaestus sisyphus-dash

# Every target is phony: the directory hephaestus/ would otherwise make the target hephaestus up to date.
.PHONY: build install test web dev dashboard clean $(COMMANDS)

build: $(COMMANDS)

sisyphus sisyphus-mcp hephaestus:
	go build -o $(BIN)/$@ ./cmd/$@

sisyphus-dash: web
	go build -o $(BIN)/$@ ./$(DASH)

# install puts every command in $(go env GOBIN), where sisyphus dashboard finds sisyphus-dash on PATH.
install: web
	go install $(addprefix ./cmd/,$(COMMANDS))

test: $(WEB)/node_modules
	go test ./...
	cd $(WEB) && npm run check

web: $(WEB)/node_modules
	cd $(WEB) && npm run build

$(WEB)/node_modules: $(WEB)/package.json $(WEB)/package-lock.json
	cd $(WEB) && npm ci
	touch $@

# dashboard serves the dashboard of this repo on http://127.0.0.1:8484.
dashboard: sisyphus sisyphus-dash
	PATH="$(CURDIR)/$(BIN):$$PATH" $(BIN)/sisyphus dashboard

# dev serves the API of the dashboard on :8484, and the Vite dev server, with hot reload, on :5173.
dev: $(WEB)/node_modules
	go run ./$(DASH) -issues $(CURDIR)/issues -addr 127.0.0.1:8484 & cd $(WEB) && npm run dev

clean:
	rm -rf $(BIN)
	find $(WEB)/dist -mindepth 1 ! -name .gitkeep -exec rm -rf {} +
