#!/usr/bin/env bash
# init
go vet
go run tools/packres/main.go

# main
go run main.go
