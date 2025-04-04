# This file contains Makefile rules for go project.

ifndef GO_MK_INCLUDED # do not include this file more than once
GO_MK_INCLUDED := 1

.PHONY: generate
generate: ## run go generate ./...
	go generate ./...

.PHONY: build
build: ## build the project
	go build -o tmp/app .

.PHONY: test
test: ## run all tests
test: test/unit

.PHONY: test/unit
test/unit: ## run unit tests
	go test -v ./...

endif # GO_MK_INCLUDED
