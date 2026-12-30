APP      := pumlv
FRONTEND := internal/frontend
GOLANGCI_LINT := bin/golangci-lint-custom

default: test

ci: generate lint test

generate: frontend-assets
	go generate .

frontend-assets:
	go generate ./internal/static

build: generate
	go build -trimpath -o $(APP) .

dev: generate
	@trap 'kill 0' EXIT; \
	go run . --no-open --port 8765 ./examples & \
	cd $(FRONTEND) && pnpm dev

test: test-frontend test-backend

test-frontend: test-frontend-unit test-frontend-integration

test-frontend-unit: $(FRONTEND)/node_modules
	cd $(FRONTEND) && pnpm test:unit

test-frontend-integration: $(FRONTEND)/node_modules
	cd $(FRONTEND) && pnpm test:integration

test-backend:
	go test -race -coverprofile=coverage.out -covermode=atomic ./...

e2e: build
	cd $(FRONTEND) && pnpm test:e2e

screenshot: build
	cd $(FRONTEND) && pnpm screenshots

lint: lint-frontend lint-backend

lint-frontend: fmt-check-frontend
	cd $(FRONTEND) && pnpm lint

lint-backend: fmt-check-backend $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run --timeout=5m

$(GOLANGCI_LINT): .custom-gcl.yml .golangci-lint-version
	GOTOOLCHAIN=auto golangci-lint custom

fmt: fmt-frontend fmt-backend

fmt-frontend: $(FRONTEND)/node_modules
	cd $(FRONTEND) && pnpm fmt

fmt-backend:
	go fmt ./...

fmt-check: fmt-check-frontend fmt-check-backend

fmt-check-frontend: $(FRONTEND)/node_modules
	cd $(FRONTEND) && pnpm fmt:check

fmt-check-backend:
	test -z "$$(go fmt ./... | tee /dev/stderr)"

$(FRONTEND)/node_modules: $(FRONTEND)/pnpm-lock.yaml
	cd $(FRONTEND) && pnpm install --frozen-lockfile
	@touch $@

credits: frontend-assets
	go generate .

prerelease_for_tagpr: credits
	git add credits go.sum

release-snapshot: generate
	goreleaser release --snapshot --clean

clean:
	rm -f $(APP)
	rm -rf internal/static/dist
	rm -rf images
	rm -rf dist
	rm -rf bin

.PHONY: default ci generate frontend-assets build dev \
	test test-frontend test-frontend-unit test-frontend-integration test-backend \
	e2e screenshot \
	lint lint-frontend lint-backend \
	fmt fmt-frontend fmt-backend \
	fmt-check fmt-check-frontend fmt-check-backend \
	credits prerelease_for_tagpr release-snapshot clean
