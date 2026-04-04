default: build

build:
	go build -v ./...

test:
	go test -v -cover -timeout=120s -parallel=4 ./...

testacc:
	TF_ACC=1 go test -v -cover -timeout 120m ./...

fmt:
	gofmt -s -w -e .

lint:
	golangci-lint run

.PHONY: build test testacc fmt lint
