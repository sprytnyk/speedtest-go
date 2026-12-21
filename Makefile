.PHONY: build run clean screens

build:
	go build -trimpath -ldflags "-w -s -X main.version=$$(git describe --tags 2>/dev/null || echo dev)" -o speedtest-backend .

run: build
	./speedtest-backend $(ARGS)

clean:
	$(RM) speedtest-backend
	$(RM) -r dist

screens:
	node scripts/capture.mjs "$$(git describe --tags --abbrev=0 --match 'v[0-9]*')"
