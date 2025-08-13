# Aether Build System

CC := gcc
CXX := g++
CLANG := clang
CFLAGS := -Wall -O2 -g
BPF_CFLAGS := -target bpf -O2 -g

# Directories
SRC_DIR := src
BUILD_DIR := build
DAEMON_DIR := $(SRC_DIR)/daemon
EBPF_DIR := $(SRC_DIR)/ebpf
LIB_DIR := $(SRC_DIR)/lib
CLI_DIR := $(SRC_DIR)/cli

# Create build directory
$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)

# eBPF targets
.PHONY: ebpf
ebpf: $(BUILD_DIR)
	@echo "Building eBPF programs..."
	@mkdir -p $(BUILD_DIR)/ebpf
	$(MAKE) -C $(EBPF_DIR)
	-cp $(EBPF_DIR)/*.bpf.o $(BUILD_DIR)/ebpf/ 2>/dev/null || true
	cp $(EBPF_DIR)/process_monitor_simple $(BUILD_DIR)/ebpf/ || true

# Daemon target
.PHONY: daemon
daemon: $(BUILD_DIR)
	@echo "Building aetherd..."
	@mkdir -p $(BUILD_DIR)/daemon
	go build -o $(BUILD_DIR)/daemon/aetherd ./src/daemon

# CLI tools
.PHONY: cli
cli: $(BUILD_DIR)
	@echo "Building CLI tools..."
	@mkdir -p $(BUILD_DIR)/cli
	go build -o $(BUILD_DIR)/cli/aetherctl ./src/cli/aetherctl

# All targets
.PHONY: all
all: ebpf daemon cli

# Clean
.PHONY: clean
clean:
	rm -rf $(BUILD_DIR)

# Install
.PHONY: install
install:
	@echo "Installing Aether components..."
	# Add installation commands here

# Development setup
.PHONY: dev-setup
dev-setup:
	@echo "Setting up development environment..."
	./scripts/setup-dev.sh

.PHONY: help
help:
	@echo "Aether Build System"
	@echo "==================="
	@echo "  make all        - Build everything"
	@echo "  make ebpf       - Build eBPF programs"
	@echo "  make daemon     - Build aetherd"
	@echo "  make cli        - Build aetherctl"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make install    - Install Aether OS"
	@echo "  make dev-setup  - Setup development environment"