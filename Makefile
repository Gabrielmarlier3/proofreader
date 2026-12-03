VERSION ?= $(shell cat VERSION)
HALF := $(shell expr $$(nproc) / 2)
OUT := dist/release
STAGE := dist/stage
WINRES := github.com/tc-hib/go-winres@v0.3.3
LDFLAGS := -X main.version=$(VERSION)

export GOMAXPROCS := $(HALF)
export GOTOOLCHAIN := local

.PHONY: dist windows linux extension script sums clean

dist: clean windows linux extension script sums

windows:
	mkdir -p $(OUT)
	cd server && go run $(WINRES) simply --arch amd64,arm64 --out cmd/quindim/rsrc --manifest cli \
		--icon ../extension/static/icons/128.png --product-name Quindim --file-description "Quindim helper" \
		--original-filename quindim.exe --copyright "Copyright (c) 2026 Gabriel Marliere de Souza" \
		--file-version $(VERSION) --product-version $(VERSION)
	for arch in amd64 arm64; do \
		(cd server && CGO_ENABLED=0 GOOS=windows GOARCH=$$arch go build -p $(HALF) -trimpath -ldflags "$(LDFLAGS)" \
			-o ../$(OUT)/quindim-windows-$$arch.exe ./cmd/quindim) || exit 1; \
	done
	rm -f server/cmd/quindim/rsrc_windows_*.syso

linux:
	mkdir -p $(OUT)
	for arch in amd64 arm64; do \
		dir=$(STAGE)/quindim-linux-$$arch; \
		mkdir -p $$dir && cp LICENSE $$dir/ || exit 1; \
		(cd server && CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -p $(HALF) -trimpath -ldflags "$(LDFLAGS)" \
			-o ../$$dir/quindim ./cmd/quindim) || exit 1; \
		tar -C $(STAGE) -czf $(OUT)/quindim-linux-$$arch.tar.gz quindim-linux-$$arch || exit 1; \
	done

extension:
	mkdir -p $(OUT)
	cd extension && PROOFREADER_VERSION=$(VERSION) node build.mjs
	cd extension/dist && zip -qr ../../$(OUT)/quindim-extension.zip .

script:
	mkdir -p $(OUT)
	cp scripts/install.sh $(OUT)/install.sh

sums:
	cd $(OUT) && sha256sum * > SHA256SUMS

clean:
	rm -rf dist
