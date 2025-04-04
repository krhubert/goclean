# SLQC_CONFIG_FILE is the path to the sqlc config file.
# 
# default is sqlc.yaml
SLQC_CONFIG_FILE ?= sqlc.yaml

# SLQC_GEN_PATH is the path for sqlc generateed code.
SLQC_GEN_PATH := $(shell yq '.sql[0].gen.go.out' $(SLQC_CONFIG_FILE))

.PHONY: sqlc/generate
sqlc/generate: ## run sqlc generate
	@rm -rf $(SLQC_GEN_PATH)/*
	sqlc -f $(SLQC_CONFIG_FILE) generate 
# sqlc doesn't support generic types in overrides,
# this is why goimports must be run after sqlc generate
#
# This is needed when sqlc config maps a postgres type to
# a Go generics which indludes another non-basic type.
#
# Example:
#
#  - db_type: "pg_catalog.timestamptz"
#    go_type:
#      type: "sql.Null[time.time]"
#
# for this setup sqlc imports only sql package, but not the time package.
#
# issue to track: https://github.com/sqlc-dev/sqlc/issues/1662
	goimports -w $(SLQC_GEN_PATH)

.PHONY: sqlc/diff
sqlc/diff: ## shows diff between generated files and the current one
	sqlc -f $(SLQC_CONFIG_FILE) diff

.PHONY: sqlc/vet
sqlc/vet: ## runs queries through a set of lint rules.
	sqlc -f $(SLQC_CONFIG_FILE) vet
