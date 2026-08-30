.PHONY: help generate build test sam-local playwright clean

help:
	@echo "NOTAM Explorer - Go + HTMX + Templ + Lambda"
	@echo ""
	@echo "make generate     - Generate templ files"
	@echo "make build        - Build for Lambda (arm64)"
	@echo "make test         - Run Go unit tests"
	@echo "make sam-local    - Run locally with AWS SAM"
	@echo "make playwright   - Run E2E tests with Playwright"
	@echo "make clean        - Remove build artifacts"

generate:
	templ generate

build: generate
	GOOS=linux GOARCH=arm64 go build -o bootstrap ./cmd/server
	zip -j function.zip bootstrap

test: generate
	go test -v ./...

sam-local: generate
	sam local start-api --port 8080

playwright: generate
	cd tests && npm test

clean:
	rm -f bootstrap function.zip
	rm -rf tests/node_modules tests/package-lock.json