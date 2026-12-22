.PHONY: all linux windows clean test

all: linux

# GOAMD64=v3 enables AVX2 (Sandy Bridge+ / all modern x86-64); -s -w strips symbols.
GOFLAGS := -trimpath -ldflags="-s -w"
ARCH := GOAMD64=v3

linux:
	$(ARCH) go build $(GOFLAGS) -o ratratrat ./cmd/ratratrat
	$(ARCH) go build $(GOFLAGS) -o ratserver ./cmd/ratserver

windows:
	GOOS=windows GOARCH=amd64 $(ARCH) go build $(GOFLAGS) -o ratratrat.exe ./cmd/ratratrat
	GOOS=windows GOARCH=amd64 $(ARCH) go build $(GOFLAGS) -o ratserver.exe ./cmd/ratserver

test:
	go test ./...

clean:
	rm -f ratratrat ratserver ratratrat.exe ratserver.exe
