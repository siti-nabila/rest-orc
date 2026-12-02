BINARY_NAME := rest-orc
BIN_DIR := bin
MAIN_FILE := cmd/api/main.go
BINARY := $(BIN_DIR)/$(BINARY_NAME)
LOCAL_BINARY := $(BIN_DIR)/rest-orc-local

.PHONY: all build run clean

all: clean run

build:
	@echo "🚧 Building $(BINARY_NAME)..."
	@mkdir -p $(BIN_DIR)
	go build -o $(BINARY) $(MAIN_FILE)
	go build -o $(LOCAL_BINARY) ./cmd/local

run: build
	@echo "🚀 Running $(BINARY_NAME)..."
	@set -a; \
	if [ -f .env ]; then . ./.env || exit $$?; fi; \
	set +a; \
	case "$${LOCAL_HTTPS_PROXY_ENABLED:-false}" in \
	  true) exec "./$(LOCAL_BINARY)" --app "./$(BINARY)" ;; \
	  false) exec "./$(BINARY)" ;; \
	  *) echo "LOCAL_HTTPS_PROXY_ENABLED must be true or false" >&2; exit 1 ;; \
	esac

clean:
	@echo "🧹 Cleaning build..."
	@rm -f $(BINARY) $(LOCAL_BINARY)
