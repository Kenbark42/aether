// SPDX-License-Identifier: GPL-2.0 OR BSD-3-Clause
/* Process monitoring eBPF program for Aether
 * Tracks process creation, termination, and basic metrics
 */

#include <linux/bpf.h>
#include <linux/ptrace.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>
#include <bpf/bpf_core_read.h>

char LICENSE[] SEC("license") = "Dual BSD/GPL";

struct process_event {
    __u32 pid;
    __u32 ppid;
    __u64 timestamp;
    __u8 event_type; // 0: fork, 1: exec, 2: exit
    char comm[16];
    __s32 exit_code;
};

// Ring buffer for sending events to userspace
struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 1 << 24); // 16MB buffer
} events SEC(".maps");

// Track active processes
struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __type(key, __u32);
    __type(value, __u64);
    __uint(max_entries, 10000);
} active_pids SEC(".maps");

// Helper to get current timestamp
static __always_inline __u64 get_timestamp()
{
    return bpf_ktime_get_ns();
}

// Trace process fork/clone
SEC("tp/sched/sched_process_fork")
int trace_fork(struct trace_event_raw_sched_process_fork *ctx)
{
    struct process_event *e;
    
    e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e)
        return 0;
    
    e->timestamp = get_timestamp();
    e->pid = ctx->child_pid;
    e->ppid = ctx->parent_pid;
    e->event_type = 0; // fork
    e->exit_code = 0;
    
    bpf_get_current_comm(&e->comm, sizeof(e->comm));
    
    // Track the new process
    __u64 start_time = e->timestamp;
    bpf_map_update_elem(&active_pids, &e->pid, &start_time, BPF_ANY);
    
    bpf_ringbuf_submit(e, 0);
    return 0;
}

// Trace process exec
SEC("tp/sched/sched_process_exec")
int trace_exec(struct trace_event_raw_sched_process_exec *ctx)
{
    struct process_event *e;
    __u32 pid = bpf_get_current_pid_tgid() >> 32;
    
    e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e)
        return 0;
    
    e->timestamp = get_timestamp();
    e->pid = pid;
    e->ppid = 0; // Will be filled by userspace if needed
    e->event_type = 1; // exec
    e->exit_code = 0;
    
    bpf_probe_read_kernel_str(&e->comm, sizeof(e->comm), ctx->filename);
    
    bpf_ringbuf_submit(e, 0);
    return 0;
}

// Trace process exit
SEC("tp/sched/sched_process_exit")
int trace_exit(struct trace_event_raw_sched_process_template *ctx)
{
    struct process_event *e;
    __u32 pid = ctx->pid;
    
    e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e)
        return 0;
    
    e->timestamp = get_timestamp();
    e->pid = pid;
    e->ppid = 0;
    e->event_type = 2; // exit
    e->exit_code = 0; // TODO: get actual exit code
    
    bpf_get_current_comm(&e->comm, sizeof(e->comm));
    
    // Remove from active processes
    bpf_map_delete_elem(&active_pids, &pid);
    
    bpf_ringbuf_submit(e, 0);
    return 0;
}