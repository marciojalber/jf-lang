@echo off

set GOOS=windows
set GOARCH=amd64

go run src/cmd/app/main.go --fname examples/render/_render.jf --format json --debug 1
