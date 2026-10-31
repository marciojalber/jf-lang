@echo off

set GOOS=windows
set GOARCH=amd64

::go run src/cmd/app/main.go examples/schema.sql sql2json 1
go run src/cmd/app/main.go examples/schema.jf json 1
