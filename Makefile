.PHONY: all build clean test gen-mocks check-mockery help

OUTPUT=./remedy
GO_SOURCES=$(shell find . -type f -name '*.go')
MOCKERY=mockery

.DEFAULT_GOAL := help

all: clean gen-mocks build test ## run everything

build: $(OUTPUT) ## build the project binary

test: ## run the project tests
	go test -v ./...

gen-mocks: ## generate the project mocks
	$(MOCKERY)

$(OUTPUT): $(GO_SOURCES)
	go build -gcflags="all=-N -l" ./cmd/remedy

clean: ## remove the binary
	rm -f $(OUTPUT)

# source: http://marmelab.com/blog/2016/02/29/auto-documented-makefile.html
help: ## Print help for each make target
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
