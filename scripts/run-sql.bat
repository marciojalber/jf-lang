set GOOS=windows
set GOARCH=amd64
cls

go run src/cmd/app/main.go --fname examples/sql/_sql.jf --format json --debug 1
