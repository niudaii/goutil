.PHONY: check-ui

SECOPS_ROOT ?= $(abspath ../..)

check-ui:
	go test ./ui/...
	go run ./ui/cmd/csscheck -root "$(SECOPS_ROOT)"
