APP := svg2png
CMD := ./cmd/svg2png
BIN_DIR := bin
COVERAGE_FILE := coverage.out
COVERAGE_MIN ?= 80.0
INSTALL_DIR ?= /usr/local/bin
INSTALL_LINK := $(INSTALL_DIR)/$(APP)
INSTALL_SRC := $(abspath $(BIN_DIR)/$(APP))

.PHONY: fmt fmt-check vet test test-race coverage build ci link ci-install clean

fmt:
	go fmt ./...
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

fmt-check:
	@unformatted=$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*')); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files detected:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -race ./...

coverage:
	go test -coverprofile=$(COVERAGE_FILE) ./...
	@total=$$(go tool cover -func=$(COVERAGE_FILE) | awk '/^total:/ {gsub("%","",$$3); print $$3}'); \
	awk -v total="$$total" -v min="$(COVERAGE_MIN)" 'BEGIN { \
		if (total+0 < min+0) { \
			printf "coverage %.1f%% is below %.1f%%\n", total, min; \
			exit 1; \
		} \
		printf "coverage %.1f%% meets %.1f%%\n", total, min; \
	}'

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP) $(CMD)

ci: fmt-check vet test-race coverage build

link: build
	ln -sfn $(INSTALL_SRC) $(INSTALL_LINK)
	@echo "linked $(INSTALL_LINK) -> $(INSTALL_SRC)"

ci-install: ci link
	@echo "ci-install completed"

clean:
	rm -rf $(BIN_DIR) $(COVERAGE_FILE)
	@if [ -L "$(INSTALL_LINK)" ]; then \
		target=$$(readlink "$(INSTALL_LINK)"); \
		if [ "$$target" = "$(INSTALL_SRC)" ]; then \
			if [ -e "$(INSTALL_LINK)" ]; then \
				echo "symlink check: valid ($(INSTALL_LINK) -> $$target)"; \
			else \
				echo "symlink check: dangling ($(INSTALL_LINK) -> $$target)"; \
				echo "hint: run 'make ci-install' to rebuild and relink"; \
			fi; \
		else \
			echo "symlink check: points elsewhere ($(INSTALL_LINK) -> $$target)"; \
		fi; \
	elif [ -e "$(INSTALL_LINK)" ]; then \
		echo "symlink check: $(INSTALL_LINK) exists but is not a symlink"; \
	else \
		echo "symlink check: no symlink found at $(INSTALL_LINK)"; \
	fi
