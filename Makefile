.PHONY: all linux windows clean test

all: linux

linux:
	go build -o ratratrat ./cmd/ratratrat
	go build -o ratserver ./cmd/ratserver

windows:
	GOOS=windows GOARCH=amd64 go build -o ratratrat.exe ./cmd/ratratrat
	GOOS=windows GOARCH=amd64 go build -o ratserver.exe ./cmd/ratserver

test:
	go test ./...

clean:
	rm -f ratratrat ratserver ratratrat.exe ratserver.exe
