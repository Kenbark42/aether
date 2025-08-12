# Makefile for Aether eBPF programs

CLANG ?= clang
CC ?= gcc
BPFTOOL ?= bpftool
ARCH := $(shell uname -m | sed 's/x86_64/x86/' | sed 's/aarch64/arm64/')

BPF_CFLAGS := -target bpf -D__TARGET_ARCH_$(ARCH) -I/usr/include/$(shell uname -m)-linux-gnu -O2 -g
CFLAGS := -Wall -O2 -g -I.
LDFLAGS := -lbpf -lelf -lz

TARGETS := process_monitor_simple

.PHONY: all clean

all: $(TARGETS)

# Build eBPF object files
%.bpf.o: %.bpf.c
	$(CLANG) $(BPF_CFLAGS) -c $< -o $@

# Generate BPF skeleton
%.skel.h: %.bpf.o
	$(BPFTOOL) gen skeleton $< > $@

# Build userspace programs
process_monitor_simple: process_monitor_simple.c process_monitor_simple.skel.h
	$(CC) $(CFLAGS) -o $@ $< $(LDFLAGS)

clean:
	rm -f *.o *.bpf.o *.skel.h $(TARGETS)