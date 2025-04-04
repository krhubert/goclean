ifndef MISE_MK_INCLUDED # do not include this file more than once
MISE_MK_INCLUDED := 1

.PHONY: mise/install
mise/install: ## Installs tools from mise config file
	mise install

.PHONY: mise/trust
mise/trust: ## Trusts mise config file
	mise trust

.PHONY: mise/latest
mise/latest: ## Show the latest version of all installed tools
	@mise ls --current | awk '{print $$1}' | xargs -I {} sh -c 'echo "{}@$$(mise latest {})"'


endif # MISE_MK_INCLUDED
