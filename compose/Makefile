# This Makefile is used to manage the docker-compose services for the project.
.DEFAULT_GOAL := help

# include
GIT_ROOT := $(shell git rev-parse --show-toplevel)
include $(GIT_ROOT)/makes/util.mk

# COMPOSE_PROJECT_NAME is a project name for docker compose
COMPOSE_PROJECT_NAME=goclean

# COMPOSE_FILES is a configurable list of docker-compose files to be used
export COMPOSE_FILE ?= compose/docker-compose.postgres.yml:compose/docker-compose.temporal.yml:compose/docker-compose.lgtm.yml

.PHONY: compose/up
compose/up: ## start compose services (set COMPOSE_FILES to use different compose files)
	docker compose \
	  --project-name $(COMPOSE_PROJECT_NAME) \
	  up \
	  --build \
	  --force-recreate \
	  --renew-anon-volumes \
	  --remove-orphans

.PHONY: compose/restart
compose/restart: ## restart a docker compose service
	$(call ndef,service)
	@docker compose \
	  --project-name $(COMPOSE_PROJECT_NAME) \
	  restart \
	  $(service)

.PHONY: compose/postgres/dbdump
compose/postgres/dbdump: ## dump the postgres database
	@docker compose \
	  --project-name $(COMPOSE_PROJECT_NAME) \
	  --file docker-compose.postgres.yml \
	  exec postgres pg_dump \
	    --username todouser \
	    --dbname todo \
	    --format custom \
	    --file /docker-entrypoint-initdb.d/todo.pgdump

.PHONY: compose/pull
compose/pull: ## pull all docker compose services images
	docker compose pull

.PHONY: compose/build
compose/build: ## build compose services
	docker compose build

.PHONY: compose/ports
compose/ports: ## show the ports of the compose services
	@docker compose \
	  --project-name $(COMPOSE_PROJECT_NAME) \
	  ps --format 'table {{index (split .Image ":") 0}}\t\t{{.Ports}}'
