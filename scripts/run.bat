@echo off

set GOOS=windows
set GOARCH=amd64

::go run -gcflags=-m=2 src/cmd/app/main.go examples/config.jf json 1
go run src/cmd/app/main.go examples/config.jf json 1
