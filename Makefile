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
	cd server && go run $(WINRES) simply --arch amd64,arm64 --out cmd/proofreader/rsrc --manifest cli \
		--icon ../extension/static/icons/128.png --product-name Proofreader --file-description "Proofreader helper" \
		--original-filename proofreader.exe --copyright "Copyright (c) 2026 Gabriel Marliere de Souza" \
		--file-version $(VERSION) --product-version $(VERSION)
	for arch in amd64 arm64; do \
		(cd server && CGO_ENABLED=0 GOOS=windows GOARCH=$$arch go build -p $(HALF) -trimpath -ldflags "$(LDFLAGS)" \
			-o ../$(OUT)/proofreader-windows-$$arch.exe ./cmd/proofreader) || exit 1; \
	done
	rm -f server/cmd/proofreader/rsrc_windows_*.syso

linux:
	mkdir -p $(OUT)
	for arch in amd64 arm64; do \
		dir=$(STAGE)/proofreader-linux-$$arch; \
		mkdir -p $$dir && cp LICENSE $$dir/ || exit 1; \
		(cd server && CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -p $(HALF) -trimpath -ldflags "$(LDFLAGS)" \
			-o ../$$dir/proofreader ./cmd/proofreader) || exit 1; \
		tar -C $(STAGE) -czf $(OUT)/proofreader-linux-$$arch.tar.gz proofreader-linux-$$arch || exit 1; \
	done

extension:
	mkdir -p $(OUT)
	cd extension && PROOFREADER_VERSION=$(VERSION) node build.mjs
	cd extension/dist && zip -qr ../../$(OUT)/proofreader-extension.zip .

script:
	mkdir -p $(OUT)
	cp scripts/install.sh $(OUT)/install.sh

sums:
	cd $(OUT) && sha256sum * > SHA256SUMS

clean:
	rm -rf dist
