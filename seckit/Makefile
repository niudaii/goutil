.PHONY: check-ui

SECOPS_ROOT ?= $(abspath ../..)

check-ui:
	SECOPS_ROOT="$(SECOPS_ROOT)" go test ./ui/...
	go run ./ui/cmd/csscheck -root "$(SECOPS_ROOT)"
