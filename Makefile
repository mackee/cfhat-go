.PHONY: dev
dev:
	npx wrangler dev

.PHONY: build
build: clean
	go tool workers-assets-gen
	tinygo build -o ./build/app.wasm -target wasm -no-debug ./

.PHONY: generate
generate:
	go generate ./...

.PHONY: deploy
deploy:
	npx wrangler deploy

.PHONY: init-db
init-db:
	npx wrangler d1 execute ChatDB --remote --file=./schema.sql

.PHONY: init-db-local
init-db-local:
	npx wrangler d1 execute ChatDB --local --file=./schema.sql

.PHONY: clean
clean:
	rm -rf ./build
