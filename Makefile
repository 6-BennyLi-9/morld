GO ?= go
BINARY := bin/morld.exe
PAK := bin/assets.pak
LDFLAGS := -s -w -buildid=

.PHONY: run build build-debug release test tidy vet fmt clean pack

# 将源资源打包为可执行文件同目录的外部资源包
pack:
	$(GO) run ./tools/packres -src assets -out $(PAK)

run: pack
	$(GO) run .

# 使用去符号表和 trimpath, 显著减小发布包体积
build: pack
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

# 保留符号与 DWARF, 便于调试
build-debug: pack
	$(GO) build -o $(BINARY) .

test:
	$(GO) test ./...

tidy:
	$(GO) mod tidy

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

clean:
	$(GO) clean
	rm -rf bin
