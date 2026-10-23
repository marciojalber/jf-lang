@echo off

set GOOS=windows
set GOARCH=amd64

go run src/cmd/app/main.go examples/create-curso.hcl json 1
