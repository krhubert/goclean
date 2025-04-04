# This file is included by the main Makefile to provide help targets.

ifndef HELP_MK_INCLUDED # do not include this file more than once
HELP_MK_INCLUDED := 1

.PHONY: help
help: ALIGN=32
help: ## print this help
	@echo ''
	@for file in $(MAKEFILE_LIST); do \
		if grep -q "::* *##" $$file; then \
			echo "Makefile: $$file\n"; \
			awk -F '::? .*## ' -- "/^[^':]+::? .*## /"' { printf "'$$(tput bold)'  %-$(ALIGN)s'$$(tput sgr0)' %s\n", $$1, $$2  }' $$file; \
			echo ''; \
		fi; \
	done

endif # HELP_MK_INCLUDED
