#!/bin/bash
# Aether Development Environment Setup

set -e

echo "Setting up Aether development environment..."

# Check if running on Debian/Ubuntu
if ! command -v apt &> /dev/null; then
    echo "Error: This script requires apt (Debian/Ubuntu)"
    exit 1
fi

echo "Installing system dependencies..."
sudo apt update
sudo apt install -y \
    build-essential \
    clang \
    llvm \
    libbpf-dev \
    linux-headers-$(uname -r) \
    pkg-config \
    libelf-dev \
    cmake \
    python3-dev \
    python3-pip \
    python3-venv \
    git \
    bpftrace \
    bpftool

echo "Installing development tools..."
sudo apt install -y \
    vim \
    tmux \
    gdb \
    valgrind \
    perf-tools-unstable

# Create Python virtual environment for AI components
echo "Setting up Python environment..."
python3 -m venv .venv
source .venv/bin/activate
pip install --upgrade pip
pip install wheel setuptools

# Create initial requirements.txt
cat > requirements.txt << EOF
# AI/ML dependencies
numpy>=1.24.0
torch>=2.0.0
transformers>=4.30.0
llama-cpp-python>=0.2.0

# System monitoring
psutil>=5.9.0
prometheus-client>=0.16.0

# Development tools
black>=23.0.0
pylint>=2.17.0
pytest>=7.3.0
EOF

pip install -r requirements.txt

echo "Creating necessary directories..."
mkdir -p models logs data/telemetry

echo "Checking kernel eBPF support..."
if grep -q "CONFIG_BPF=y" /boot/config-$(uname -r); then
    echo "✓ eBPF support detected"
else
    echo "⚠ Warning: eBPF support not detected in kernel config"
fi

echo "Development environment setup complete!"
echo ""
echo "Next steps:"
echo "1. Activate Python environment: source .venv/bin/activate"
echo "2. Build the project: make all"
echo "3. Check docs/DEVELOPMENT.md for detailed instructions"