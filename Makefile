# This is main makefile for the project.
.DEFAULT_GOAL := help

include compose/Makefile
include makes/help.mk
include makes/mise.mk

# This Makefile uses a pattern of defining targets
# that operate on multiple directories.
#
# target definitions using define xzy-target
# helps produce the best/most comprehensible 
# output by far (e.g. compared to a shell loop).
#
# IMPORTANT:
# everything between define and endef must not use tabs,
# otherwise make will fail. Use 4 spaces instead.
#
# foo:: # help msg
# define foo-target
#    foo:: ; cd $1 && command
# endef
# $(foreach var,$(array),$(eval $(call foo-target,$(var))))

# each directory of a submodule in the go workspace.
# go commands provide no built-in way to get all 
# workspace submodules.
#
# Make sure paths are relative to the current directory, 
# so the output of other commands is shorter and more readable.
submodules := $(shell go list -f '{{.Dir}}' -m | xargs -I {} realpath {})

# Bin directory for internal tools
BIN=$(PWD)/.bin

.PHONY: init
init: ## initialize local development setup
init: git/setup
init: mise/trust
init: mise/install
init: mod-download
init: tools/build
init: compose/pull
init: compose/build

.PHONY: git/setup
git/setup: ## set git hooks path to repo .githooks dir
	git config --local core.hooksPath .githooks/

.PHONY: mod-download
mod-download:: ## download go dependencies for all go modules
define mod-download-target
    mod-download:: ; go -C $1 mod download
endef
$(foreach mod,$(submodules),$(eval $(call mod-download-target,$(mod))))

.PHONY: test
test:: ## run `go test` for all submodules
define test-target
    test:: ; go -C $1 test ./... -timeout 2m
endef
$(foreach mod,$(submodules),$(eval $(call test-target,$(mod))))

.PHONY: tidy
tidy:: ## run `go mod tidy` for all submodules
define tidy-target
    tidy:: ; go -C $1 mod tidy
endef
$(foreach mod,$(submodules),$(eval $(call tidy-target,$(mod))))

.PHONY: generate
generate:: ## run `go generate` for all submodules
define generate-target
    generate:: ; go -C $1 generate ./...
endef
$(foreach mod,$(submodules),$(eval $(call generate-target,$(mod))))

.PHONY: fmt
fmt: ## run known formatters
fmt: golangci/fmt

.PHONY: golangci/fmt
golangci/fmt:: ## run golangci-lint fmt for all submodules
define golangci/fmt-target
    golangci/fmt:: ; cd $1 && golangci-lint fmt ./...
endef
$(foreach mod,$(submodules),$(eval $(call golangci/fmt-target,$(mod))))

.PHONY: lint
lint: ## run all linters for all submodules
lint: golangci/lint
lint: golangci-custom/lint

.PHONY: golangci/lint
golangci/lint:: ## run golangci-lint for all submodules
define golangci/lint-target
    golangci/lint:: ; cd $1 && golangci-lint run --path-prefix $1 ./...
endef
$(foreach mod,$(submodules),$(eval $(call golangci/lint-target,$(mod))))

.PHONY: golangci-custom/lint
golangci-custom/lint:: ## run golangci-custom-lint for all submodules
define golangci-custom/lint-target
    golangci-custom/lint:: ; cd $1 && golangci-custom-lint ./...
endef
$(foreach mod,$(submodules),$(eval $(call golangci-custom/lint-target,$(mod))))

.PHONY: fix
fix: ## run all fixers for all submodules
fix: golangci/fix
fix: golangci-custom/fix

.PHONY: golangci/fix
golangci/fix:: ## run golangci-lint --fix for all submodules
define golangci/fix-target
    golangci/fix:: ; cd $1 && golangci-lint run --path-prefix $1 --fix ./...
endef
$(foreach mod,$(submodules),$(eval $(call golangci/fix-target,$(mod))))

.PHONY: golangci-custom/fix
golangci-custom/fix:: ## run golangci-custom-lint --fix for all
define golangci-custom/fix-target
    golangci-custom/fix:: ; cd $1 && golangci-custom-lint --fix ./...
endef
$(foreach mod,$(submodules),$(eval $(call golangci-custom/fix-target,$(mod))))

.PHONY: gowrench/mod-sync
gowrench/mod-sync: ## synchronize go version in all go.mod files with go.work
	gowrench mod -sync

.PHONY: gowrench/mod-submodule
gowrench/mod-submodule: ## make sure go.mod submodules uses v0.0.0 version
	gowrench mod -submodule


# TODO: make this configurable (even with yqlib? in cody)
# detect if override file is present and pass shared dir as an argument
.PHONY: configs/setup
configs/setup:
	yq ea '. as $item ireduce ({}; . * $item )' ./configs/.golangci.yml shared/.golangci.override.yml > shared/.golangci.yml

.PHONY: tools/build
tools/build: ## build all external and internal go tools
tools/build: tools/build/golangci-custom-lint
tools/build: tools/build/gowrench
tools/build: tools/build/migrate

.PHONY: tools/build/golangci-custom-lint
tools/build/golangci-custom-lint: ## build golangci-custom-lint tool
	go build -o $(BIN)/golangci-custom-lint ./tools/golangci-custom-lint/cmd/golangci-custom-lint/main.go

.PHONY: tools/build/gowrench
tools/build/gowrench: ## build gowrench tool
	go build -o $(BIN)/gowrench ./tools/gowrench/cmd/gowrench/main.go

.PHONY: tools/build/migrate
tools/build/migrate: ## build migrate tool
	go build -o $(BIN)/migrate ./tools/migrate/cmd/migrate/main.go
