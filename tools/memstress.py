#!/usr/bin/env python3
"""
Memory Stress Test Tool
Maintains system memory at a specified percentage until stopped.
"""

import os
import sys
import time
import psutil
import signal
import argparse
import threading
from datetime import datetime

class MemoryStressTester:
    def __init__(self, target_percent=90, verbose=False):
        self.target_percent = target_percent
        self.verbose = verbose
        self.running = True
        self.allocated_memory = []
        self.chunk_size = 50 * 1024 * 1024  # 50MB chunks
        
    def handle_signal(self, signum, frame):
        """Handle shutdown signals"""
        print(f"\n[{datetime.now().strftime('%H:%M:%S')}] Received signal, releasing memory...")
        self.running = False
        
    def get_memory_usage(self):
        """Get current memory usage percentage"""
        mem = psutil.virtual_memory()
        return mem.percent
        
    def allocate_chunk(self):
        """Allocate a chunk of memory"""
        try:
            # Allocate memory and fill it to ensure it's actually used
            chunk = bytearray(self.chunk_size)
            # Touch the memory by writing to it
            for i in range(0, len(chunk), 4096):
                chunk[i] = 1
            self.allocated_memory.append(chunk)
            return True
        except MemoryError:
            return False
            
    def free_chunk(self):
        """Free a chunk of memory"""
        if self.allocated_memory:
            self.allocated_memory.pop()
            return True
        return False
        
    def run(self):
        """Main stress test loop"""
        # Set up signal handlers
        signal.signal(signal.SIGINT, self.handle_signal)
        signal.signal(signal.SIGTERM, self.handle_signal)
        
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Memory Stress Test Started")
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Target memory usage: {self.target_percent}%")
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Press Ctrl+C to stop\n")
        
        # Get initial memory info
        mem = psutil.virtual_memory()
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Total system memory: {mem.total / (1024**3):.2f} GB")
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Initial memory usage: {mem.percent:.1f}%\n")
        
        # Phase 1: Ramp up to target
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Phase 1: Allocating memory to reach target...")
        
        allocation_count = 0
        while self.running and self.get_memory_usage() < self.target_percent:
            if self.allocate_chunk():
                allocation_count += 1
                current_usage = self.get_memory_usage()
                
                if self.verbose or allocation_count % 10 == 0:
                    allocated_gb = (allocation_count * self.chunk_size) / (1024**3)
                    print(f"\r[*] Allocated {allocated_gb:.2f} GB, Memory usage: {current_usage:.1f}%", end='', flush=True)
                
                # Small delay to avoid overwhelming the system
                if allocation_count % 5 == 0:
                    time.sleep(0.01)
            else:
                print(f"\n[!] Unable to allocate more memory at {self.get_memory_usage():.1f}%")
                break
        
        print(f"\n[{datetime.now().strftime('%H:%M:%S')}] Phase 2: Maintaining memory at ~{self.target_percent}%\n")
        
        # Phase 2: Maintain at target level
        last_report = time.time()
        tolerance = 2.0  # +/- 2% tolerance
        
        while self.running:
            current_usage = self.get_memory_usage()
            
            # Adjust memory to maintain target
            if current_usage < self.target_percent - tolerance:
                # Need more memory
                if self.allocate_chunk():
                    allocation_count += 1
                    if self.verbose:
                        print(f"[+] Added chunk, usage: {current_usage:.1f}%")
            elif current_usage > self.target_percent + tolerance:
                # Free some memory
                if self.free_chunk():
                    allocation_count -= 1
                    if self.verbose:
                        print(f"[-] Freed chunk, usage: {current_usage:.1f}%")
            
            # Periodic status report
            now = time.time()
            if now - last_report >= 5:
                allocated_gb = (len(self.allocated_memory) * self.chunk_size) / (1024**3)
                mem = psutil.virtual_memory()
                print(f"[{datetime.now().strftime('%H:%M:%S')}] Status: {allocated_gb:.2f} GB allocated, "
                      f"Memory: {current_usage:.1f}% (target: {self.target_percent}%), "
                      f"Available: {mem.available / (1024**3):.2f} GB")
                last_report = now
                
                # Touch some memory to keep it active
                if self.allocated_memory:
                    for i in range(min(5, len(self.allocated_memory))):
                        chunk = self.allocated_memory[i]
                        chunk[0] = 1  # Touch the memory
            
            time.sleep(1)
        
        # Cleanup
        print(f"\n[{datetime.now().strftime('%H:%M:%S')}] Cleaning up...")
        allocated_gb = (len(self.allocated_memory) * self.chunk_size) / (1024**3)
        self.allocated_memory.clear()
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Released {allocated_gb:.2f} GB of memory")
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Memory stress test completed")

def main():
    parser = argparse.ArgumentParser(description='Memory Stress Test Tool')
    parser.add_argument('-p', '--percent', type=float, default=90,
                        help='Target memory usage percentage (default: 90)')
    parser.add_argument('-v', '--verbose', action='store_true',
                        help='Enable verbose output')
    parser.add_argument('-c', '--chunk-size', type=int, default=50,
                        help='Memory chunk size in MB (default: 50)')
    
    args = parser.parse_args()
    
    if args.percent < 1 or args.percent > 99:
        print("Error: Target percentage must be between 1 and 99")
        sys.exit(1)
    
    tester = MemoryStressTester(target_percent=args.percent, verbose=args.verbose)
    if args.chunk_size:
        tester.chunk_size = args.chunk_size * 1024 * 1024
    
    try:
        tester.run()
    except KeyboardInterrupt:
        print("\n[*] Interrupted by user")
    except Exception as e:
        print(f"\n[!] Error: {e}")
        sys.exit(1)

if __name__ == "__main__":
    main()