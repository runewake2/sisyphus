.PHONY: build install web test run dev

build: web
	go build -o .bin/sisyphus-dash .

# install puts sisyphus-dash in $(go env GOBIN), where sisyphus dashboard finds it on PATH.
install: web
	go install .

web: web/node_modules
	cd web && npm run build

web/node_modules: web/package.json
	cd web && npm install
	touch $@

test:
	go test . ../../internal/dash/...
	cd web && npm run check

run: build
	.bin/sisyphus-dash

# dev serves the API on :8484 and the Vite dev server, with hot reload, on :5173.
dev:
	go run . -addr 127.0.0.1:8484 & cd web && npm run dev
