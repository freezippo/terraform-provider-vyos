BINARY := bin/terraform-provider-vyos

.PHONY: build gen test testacc lint

build:
	go build -o $(BINARY) .

gen:
	go run ./cmd/gen

test:
	go test -race ./...

# Needs VYOS_URL and VYOS_API_KEY. See docs/development.md.
testacc:
	TF_ACC=1 go test ./internal/provider/ -run '^TestAcc' -count=1 -v -timeout 30m

lint:
	go vet ./...
	@files="$$(gofmt -l .)"; if [ -n "$$files" ]; then echo "$$files"; exit 1; fi
