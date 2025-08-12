// SPDX-License-Identifier: GPL-2.0 OR BSD-3-Clause
/* Simple process monitoring eBPF program for Aether
 * Uses raw tracepoints for better compatibility
 */

#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>

char LICENSE[] SEC("license") = "Dual BSD/GPL";

struct process_event {
    __u32 pid;
    __u32 ppid;
    __u64 timestamp;
    __u8 event_type; // 0: fork, 1: exec, 2: exit
    char comm[16];
};

// Ring buffer for sending events to userspace
struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 256 * 1024); // 256KB buffer
} events SEC(".maps");

// Monitor process creation via clone syscall
SEC("tracepoint/syscalls/sys_enter_clone")
int trace_clone(void *ctx)
{
    struct process_event *e;
    
    e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e)
        return 0;
    
    e->timestamp = bpf_ktime_get_ns();
    e->pid = bpf_get_current_pid_tgid() >> 32;
    e->ppid = 0; // Will be filled by userspace if needed
    e->event_type = 0; // fork/clone
    
    bpf_get_current_comm(&e->comm, sizeof(e->comm));
    
    bpf_ringbuf_submit(e, 0);
    return 0;
}

// Monitor process exec
SEC("tracepoint/syscalls/sys_enter_execve")
int trace_execve(void *ctx)
{
    struct process_event *e;
    
    e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e)
        return 0;
    
    e->timestamp = bpf_ktime_get_ns();
    e->pid = bpf_get_current_pid_tgid() >> 32;
    e->ppid = 0;
    e->event_type = 1; // exec
    
    bpf_get_current_comm(&e->comm, sizeof(e->comm));
    
    bpf_ringbuf_submit(e, 0);
    return 0;
}

// Monitor process exit
SEC("tracepoint/syscalls/sys_enter_exit_group")
int trace_exit_group(void *ctx)
{
    struct process_event *e;
    
    e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e)
        return 0;
    
    e->timestamp = bpf_ktime_get_ns();
    e->pid = bpf_get_current_pid_tgid() >> 32;
    e->ppid = 0;
    e->event_type = 2; // exit
    
    bpf_get_current_comm(&e->comm, sizeof(e->comm));
    
    bpf_ringbuf_submit(e, 0);
    return 0;
}