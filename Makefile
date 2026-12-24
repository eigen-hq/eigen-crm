# The only entry point. `make help` lists the targets.
.PHONY: help setup dev demo gen check evals e2e image kit
version := $(shell node -p 'require("./package.json").version' 2>/dev/null)

help: ## This list
	@grep -hE '^[a-z0-9]+:.*##' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/' | expand -t 10

setup: ## Install what the page needs (Go fetches its own)
	npm ci --no-audit --no-fund

demo: dist/index.html ## The example company at http://localhost:8080, nothing leaves this machine
	go run . demo

dev: ## The same with the page rebuilt as you type, at http://localhost:5230
	@trap 'kill 0' EXIT; go run . demo & npm run -s dev

gen: ## The page's types from the operations
	npm run -s gen

check: gen ## Format, vet, tests of program and kit, types, build
	@test -z "$$(gofmt -l main.go internal kit)" || { gofmt -l main.go internal kit; exit 1; }
	npm run -s build
	go vet ./... && (cd kit && go vet ./...)
	go test ./... && (cd kit && go test ./...)
	npm run -s check
	@grep -q "version: '$(version)'" cell.yaml || { echo "cell.yaml names another version than package.json ($(version))"; exit 1; }

evals: ## Mails, talks and a search with a real model, costs tokens (MODEL_URL, MODEL_KEY, MODEL_DEFAULT, MODEL_FAST)
	go test ./internal/crm -run TestModel -count=1 -v -timeout 40m

e2e: ## The pages in a browser (CHROMIUM=<path> uses one that is there)
	npm run -s build && npm run -s e2e

image: ## The container image
	docker build --build-arg VERSION=$(version) -t crm:$(version) .

kit: ## Copy the kit into another app: make kit TO=../eigen-erp
	scripts/kit.sh $(TO)

dist/index.html:
	npm run -s build
