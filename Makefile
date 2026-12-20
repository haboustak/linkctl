.PHONY: build
build:
	go build -v .

.PHONY: check
check: fmt tidy vet staticcheck vulncheck

.PHONY: fmt
fmt:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$${unformatted}" ]; then \
		echo "Files need gofmt:"; \
		echo "$${unformatted}"; \
		exit 1; \
	fi

.PHONY: tidy
tidy:
	go mod tidy -diff

.PHONY: vet
vet:
	go vet ./...

.PHONY: staticcheck
staticcheck:
	go run honnef.co/go/tools/cmd/staticcheck@latest ./...

.PHONY: vulncheck
vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
