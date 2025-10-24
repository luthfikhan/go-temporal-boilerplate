BINARY=engine

dev: setup-githook generate
	go run github.com/air-verse/air

run: generate
	go run .

dev: setup-githook generate
	go run github.com/air-verse/air

build:
	go build -o ${BINARY} .

clean:
	@if [ -f ${BINARY} ] ; then rm ${BINARY} ; fi
	@find . -name *mock* -delete
	@rm -rf .cover wire_gen.go docs

lint-prepare:
	@echo "Installing golangci-lint" 
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin latest

lint:
	golangci-lint run ./...
	
lint-fix:
	golangci-lint run ./... --fix

generate:
	go generate -skip="mockgen" ./... 

generate-mock:
	go generate -run="mockgen" ./...

setup-githook:
	git config core.hooksPath .githooks

.PHONY: dev run build clean lint lint-prepare lint-fix generate generate-mock setup-githook