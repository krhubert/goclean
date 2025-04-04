# This Makefile provides terminal control sequences for formatting output

ifndef TERMINAL_MK_INCLUDED # do not include this file more than once
TERMINAL_MK_INCLUDED := 1

# If both termout and termerr are set, we assume we are in a terminal
# but if at least one of them is not set, let's assume we are not in a terminal
IS_TERMINAL := $(if $(and $(MAKE_TERMOUT),$(MAKE_TERMERR)),1,0)

# conditionally define the text-style function
ifeq ($(IS_TERMINAL),1)
  text-style = $(shell tput $1)$2$(shell tput sgr0)
else
  text-style = $2
endif

# define colors
red := setaf 1
green := setaf 2
yellow := setaf 3
blue := setaf 4
magenta := setaf 5
cyan := setaf 6
white := setaf 7
purple := setaf 99
orange := setaf 208

# list of all colors
colors := red green yellow blue magenta cyan white purple orange

# define styles
bold := bold
underline := smul

# list of all styles
styles := bold underline

# define the text-style function helpers
# in a format:
# text-<color>, text-<style>
$(foreach color,$(colors),$(eval text-$(color) = $$(call text-style,$$($(color)),$$(1))))
$(foreach style,$(styles),$(eval text-$(style) = $$(call text-style,$$($(style)),$$(1))))

.PHONY: terminal/demo
terminal/demo: # prints terminal control sequences, and show how to use them
	@echo '$(call text-red,red)'
	@echo '$(call text-green,green)'
	@echo '$(call text-yellow,yellow)'
	@echo '$(call text-blue,blue)'
	@echo '$(call text-magenta,magenta)'
	@echo '$(call text-cyan,cyan)'
	@echo '$(call text-white,white)'
	@echo '$(call text-bold,bold)'
	@echo '$(call text-underline,underline)'
	@echo '$(call text-white,$(call text-bold,white bold))'
	@echo '$(call text-white,$(call text-underline,white bold))'

endif # TERMINAL_MK_INCLUDED
