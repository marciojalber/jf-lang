@echo off

set GOOS=windows
set GOARCH=amd64

go build -ldflags="-s -w" -o dist/windows-amd64/4dml-parser.exe src/cmd/app/main.go

set GOOS=linux
set GOARCH=amd64

go build -ldflags="-s -w" -o dist/linux-amd64/4dml-parser src/cmd/app/main.go
