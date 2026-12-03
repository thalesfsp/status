###
# Params.
###

PROJECT_FULL_NAME := status
GOLANGCI_VERSION := v2.15.0
CI_TARGETS := lint test coverage

HAS_GODOC := $(shell command -v godoc;)
HAS_DOCKER_COMPOSE := $(shell command -v docker-compose;)

default: ci

.NOTPARALLEL:

###
# Entries.
###

ci: $(CI_TARGETS)

coverage: test
	@go tool cover -func=coverage.out && echo "Coverage OK"

deps:
	@go install golang.org/x/tools/cmd/godoc@latest

doc:
ifndef HAS_GODOC
	@echo "Could not find godoc, installing it and any other missing tool(s)"
	@make deps
endif
	@echo "Open localhost:6060/pkg/github.com/thalesfsp/$(PROJECT_FULL_NAME)/ in your browser\n"
	@godoc -http :6060

lint:
	@go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION) run --timeout 10m -v -c .golangci.yml && echo "Lint OK"

test:
	@ENVIRONMENT="testing" go test -timeout 30s -short -v -race -cover -coverprofile=coverage.out ./... && echo "Test OK"

.PHONY: ci \
	ci-integration \
	coverage \
	deps \
	doc \
	lint \
	test
