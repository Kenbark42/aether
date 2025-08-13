#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <signal.h>
#include <sys/sysinfo.h>
#include <time.h>

volatile int keep_running = 1;
void **allocated_blocks = NULL;
size_t num_blocks = 0;
size_t block_size = 1024 * 1024; // 1MB blocks

void handle_signal(int sig) {
    printf("\n[*] Received signal %d, releasing memory...\n", sig);
    keep_running = 0;
}

unsigned long get_available_memory() {
    struct sysinfo info;
    if (sysinfo(&info) != 0) {
        return 0;
    }
    return info.freeram + info.bufferram + info.sharedram;
}

unsigned long get_total_memory() {
    struct sysinfo info;
    if (sysinfo(&info) != 0) {
        return 0;
    }
    return info.totalram;
}

double get_memory_usage_percent() {
    unsigned long total = get_total_memory();
    unsigned long available = get_available_memory();
    if (total == 0) return 0;
    return ((double)(total - available) / total) * 100.0;
}

void touch_memory(void *ptr, size_t size) {
    // Touch pages to ensure they're actually allocated
    char *p = (char *)ptr;
    for (size_t i = 0; i < size; i += 4096) {
        p[i] = 1;
    }
}

int main(int argc, char *argv[]) {
    double target_percent = 90.0;
    int verbose = 0;
    
    // Parse arguments
    for (int i = 1; i < argc; i++) {
        if (strcmp(argv[i], "-p") == 0 && i + 1 < argc) {
            target_percent = atof(argv[++i]);
            if (target_percent < 1.0 || target_percent > 99.0) {
                fprintf(stderr, "Error: Target percentage must be between 1 and 99\n");
                return 1;
            }
        } else if (strcmp(argv[i], "-v") == 0) {
            verbose = 1;
        } else if (strcmp(argv[i], "-h") == 0) {
            printf("Usage: %s [-p percent] [-v] [-h]\n", argv[0]);
            printf("  -p percent  Target memory usage percentage (default: 90)\n");
            printf("  -v          Verbose output\n");
            printf("  -h          Show this help\n");
            return 0;
        }
    }
    
    // Set up signal handlers
    signal(SIGINT, handle_signal);
    signal(SIGTERM, handle_signal);
    
    printf("[*] Memory Stress Test Tool\n");
    printf("[*] Target memory usage: %.1f%%\n", target_percent);
    printf("[*] Press Ctrl+C to stop\n\n");
    
    unsigned long total_mem = get_total_memory();
    printf("[*] Total system memory: %.2f GB\n", total_mem / (1024.0 * 1024.0 * 1024.0));
    
    // Allocate array to track memory blocks
    size_t max_blocks = (total_mem / block_size) + 100;
    allocated_blocks = calloc(max_blocks, sizeof(void*));
    if (!allocated_blocks) {
        fprintf(stderr, "Error: Failed to allocate tracking array\n");
        return 1;
    }
    
    // Phase 1: Allocate memory until we reach target
    printf("[*] Phase 1: Allocating memory to reach target...\n");
    double current_usage = get_memory_usage_percent();
    
    while (keep_running && current_usage < target_percent) {
        void *block = malloc(block_size);
        if (block == NULL) {
            printf("[!] Failed to allocate memory block %zu\n", num_blocks);
            break;
        }
        
        // Touch the memory to ensure it's actually allocated
        touch_memory(block, block_size);
        
        allocated_blocks[num_blocks++] = block;
        current_usage = get_memory_usage_percent();
        
        if (verbose || num_blocks % 100 == 0) {
            printf("\r[*] Allocated %zu MB, Memory usage: %.1f%%", 
                   num_blocks, current_usage);
            fflush(stdout);
        }
        
        // Small delay to avoid overwhelming the system
        if (num_blocks % 10 == 0) {
            usleep(1000); // 1ms
        }
    }
    
    printf("\n[*] Phase 2: Maintaining memory at ~%.1f%%\n", target_percent);
    
    // Phase 2: Maintain memory usage at target level
    time_t last_report = time(NULL);
    while (keep_running) {
        current_usage = get_memory_usage_percent();
        
        // Adjust memory allocation to maintain target
        if (current_usage < target_percent - 2.0 && num_blocks < max_blocks) {
            // Allocate more memory
            void *block = malloc(block_size);
            if (block != NULL) {
                touch_memory(block, block_size);
                allocated_blocks[num_blocks++] = block;
                if (verbose) {
                    printf("[+] Added block, usage: %.1f%%\n", current_usage);
                }
            }
        } else if (current_usage > target_percent + 2.0 && num_blocks > 0) {
            // Free some memory
            num_blocks--;
            free(allocated_blocks[num_blocks]);
            allocated_blocks[num_blocks] = NULL;
            if (verbose) {
                printf("[-] Freed block, usage: %.1f%%\n", current_usage);
            }
        }
        
        // Periodic status report
        time_t now = time(NULL);
        if (now - last_report >= 5) {
            printf("[*] Status: %zu MB allocated, Memory usage: %.1f%% (target: %.1f%%)\n", 
                   num_blocks, current_usage, target_percent);
            last_report = now;
            
            // Re-touch a random subset of pages to keep them active
            if (num_blocks > 0) {
                for (int i = 0; i < 10 && i < num_blocks; i++) {
                    int idx = rand() % num_blocks;
                    if (allocated_blocks[idx]) {
                        touch_memory(allocated_blocks[idx], block_size);
                    }
                }
            }
        }
        
        sleep(1);
    }
    
    // Cleanup
    printf("[*] Cleaning up...\n");
    size_t freed = 0;
    for (size_t i = 0; i < num_blocks; i++) {
        if (allocated_blocks[i]) {
            free(allocated_blocks[i]);
            freed++;
        }
    }
    free(allocated_blocks);
    
    printf("[*] Freed %zu memory blocks (%.2f GB)\n", 
           freed, (freed * block_size) / (1024.0 * 1024.0 * 1024.0));
    printf("[*] Memory stress test completed\n");
    
    return 0;
}