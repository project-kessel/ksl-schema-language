VERSION=$(shell git describe --tags --always)

# build
.PHONY: build
build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -gcflags "all=-N -l" -o ./bin/ ./cmd/ksl/...

# run all tests
.PHONY: test
test:
	@echo ""
	@echo "Running tests."
	go test ./... -count=1

# ANTLR is downloaded at make time and verified against the committed checksum
# before it is executed. See external/antlr-$(ANTLR_VERSION)-complete.jar.sha256.
ANTLR_VERSION=4.13.1
ANTLR_JAR=external/antlr-$(ANTLR_VERSION)-complete.jar
# Maven Central serves the canonical artifact; the committed checksum pins it.
ANTLR_JAR_URL=https://repo1.maven.org/maven2/org/antlr/antlr4/$(ANTLR_VERSION)/antlr4-$(ANTLR_VERSION)-complete.jar
ANTLR_JAR_SHA256_FILE=$(ANTLR_JAR).sha256

$(ANTLR_JAR): $(ANTLR_JAR_SHA256_FILE)
	mkdir -p external
	curl -fSL --retry 3 -o "$@.tmp" "$(ANTLR_JAR_URL)"
	EXPECTED=$$(tr -d '[:space:]' < "$(ANTLR_JAR_SHA256_FILE)") && \
		if command -v shasum >/dev/null; then \
			ACTUAL=$$(shasum -a 256 "$@.tmp" | awk '{print $$1}'); \
		elif command -v sha256sum >/dev/null && sha256sum --version 2>&1 | grep -qi GNU; then \
			ACTUAL=$$(sha256sum "$@.tmp" | awk '{print $$1}'); \
		else \
			echo "no working sha256 tool found (need shasum or GNU sha256sum)" >&2; exit 1; \
		fi && \
		if [ "$$EXPECTED" != "$$ACTUAL" ]; then \
			rm -f "$@.tmp"; \
			echo "checksum mismatch for $(ANTLR_JAR) (expected $$EXPECTED, got $$ACTUAL); refusing to use it" >&2; \
			exit 1; \
		fi && \
		mv "$@.tmp" "$@"

# regenerate ANTLR code
.PHONY: antlr
antlr: $(ANTLR_JAR)
	java -jar $(ANTLR_JAR) -o "$(realpath pkg/ksl/gen)" -visitor -lib "$(realpath pkg/ksl)" -Dlanguage=Go "$(realpath pkg/ksl/ksl.g4)"
