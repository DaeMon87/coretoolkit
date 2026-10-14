PRIVATE := GOPRIVATE=github.com/*

.PHONY: help
help: # Show this message
	@grep -E '^[a-zA-Z_-]+:.*?# .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?# "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: add-deps
add-deps: # Add a dependency (make add-deps dep=<dependency>)
	${PRIVATE} go get -v $(dep)
	go mod tidy

.PHONY: upgrade-deps
upgrade-deps: # upgrade all dependencies to latest
	${PRIVATE} go get -u -t -v all
	go mod tidy

.PHONY: audit
audit: # run quality control checks
	go mod verify
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest -show=verbose ./...
	go test -race -buildvcs -vet=off ./...

.PHONY: build
build:
	go build ./...

.PHONY: test
test:
	go test -v ./...
