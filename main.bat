@echo off
go vet
go run tools/packres/main.go
go run main.go
