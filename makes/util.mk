# helper functions to validate variables
 
ifndef UTIL_MK_INCLUDED # do not include this file more than once
UTIL_MK_INCLUDED := 1

# ndef - check if a variable is not defined
ndef=$(if $(value $(1)),,$(error $(1) not set))

# eq - check if a variable is equal to a value
eq=$(if $(value $(1)),$(2)$(error $(1) not equal to $(2)))

endif # UTIL_MK_INCLUDED
