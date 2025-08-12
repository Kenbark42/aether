/* Userspace loader for process monitoring eBPF program
 * Part of Aether - AI-powered system orchestration daemon
 */

#include <stdio.h>
#include <stdlib.h>
#include <signal.h>
#include <errno.h>
#include <unistd.h>
#include <time.h>
#include <string.h>
#include <sys/resource.h>
#include <bpf/libbpf.h>
#include <bpf/bpf.h>
#include <linux/bpf.h>

// Must match the structure in the eBPF program
struct process_event {
    __u32 pid;
    __u32 ppid;
    __u64 timestamp;
    __u8 event_type; // 0: fork, 1: exec, 2: exit
    char comm[16];
    __s32 exit_code;
};

static volatile bool running = true;

static void sig_handler(int sig)
{
    running = false;
}

static const char *event_type_str(__u8 type)
{
    switch (type) {
        case 0: return "FORK";
        case 1: return "EXEC";
        case 2: return "EXIT";
        default: return "UNKNOWN";
    }
}

static int handle_event(void *ctx, void *data, size_t data_sz)
{
    const struct process_event *e = data;
    struct tm *tm;
    char ts[32];
    time_t t;
    
    // Convert nanoseconds to seconds
    t = e->timestamp / 1000000000;
    tm = localtime(&t);
    strftime(ts, sizeof(ts), "%H:%M:%S", tm);
    
    printf("[%s] %s: PID=%d", ts, event_type_str(e->event_type), e->pid);
    
    if (e->ppid > 0)
        printf(" PPID=%d", e->ppid);
    
    printf(" COMM=%s", e->comm);
    
    if (e->event_type == 2 && e->exit_code != 0)
        printf(" EXIT_CODE=%d", e->exit_code);
    
    printf("\n");
    fflush(stdout);
    
    return 0;
}

int main(int argc, char **argv)
{
    struct bpf_object *obj;
    struct bpf_program *prog;
    struct bpf_link *links[3] = {NULL, NULL, NULL};
    struct ring_buffer *rb = NULL;
    int err = 0;
    int i;
    
    // Set up signal handler
    signal(SIGINT, sig_handler);
    signal(SIGTERM, sig_handler);
    
    // Bump RLIMIT_MEMLOCK to allow BPF maps
    struct rlimit rlim = {
        .rlim_cur = 256 << 20, // 256MB
        .rlim_max = 256 << 20,
    };
    if (setrlimit(RLIMIT_MEMLOCK, &rlim)) {
        fprintf(stderr, "Failed to increase RLIMIT_MEMLOCK: %s\n", strerror(errno));
        return 1;
    }
    
    // Open BPF object
    obj = bpf_object__open_file("process_monitor.bpf.o", NULL);
    if (!obj) {
        fprintf(stderr, "Failed to open BPF object\n");
        return 1;
    }
    
    // Load BPF object
    err = bpf_object__load(obj);
    if (err) {
        fprintf(stderr, "Failed to load BPF object: %d\n", err);
        goto cleanup;
    }
    
    // Attach programs
    int prog_idx = 0;
    bpf_object__for_each_program(prog, obj) {
        links[prog_idx] = bpf_program__attach(prog);
        if (!links[prog_idx]) {
            fprintf(stderr, "Failed to attach program: %s\n", 
                    bpf_program__name(prog));
            err = -1;
            goto cleanup;
        }
        prog_idx++;
    }
    
    // Set up ring buffer
    int map_fd = bpf_object__find_map_fd_by_name(obj, "events");
    if (map_fd < 0) {
        fprintf(stderr, "Failed to find events map\n");
        err = -1;
        goto cleanup;
    }
    
    rb = ring_buffer__new(map_fd, handle_event, NULL, NULL);
    if (!rb) {
        fprintf(stderr, "Failed to create ring buffer\n");
        err = -1;
        goto cleanup;
    }
    
    printf("Aether Process Monitor started. Press Ctrl+C to exit.\n");
    printf("Monitoring process events...\n\n");
    
    // Poll for events
    while (running) {
        err = ring_buffer__poll(rb, 100);
        if (err == -EINTR) {
            err = 0;
            break;
        }
        if (err < 0) {
            fprintf(stderr, "Error polling ring buffer: %d\n", err);
            break;
        }
    }
    
cleanup:
    ring_buffer__free(rb);
    for (i = 0; i < 3; i++) {
        bpf_link__destroy(links[i]);
    }
    bpf_object__close(obj);
    
    return err != 0;
}