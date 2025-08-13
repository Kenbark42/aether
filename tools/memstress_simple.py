#!/usr/bin/env python3
"""
Simple Memory Stress Test Tool - No external dependencies
Maintains system memory at a specified percentage until stopped.
"""

import os
import sys
import time
import signal
import argparse
from datetime import datetime

class MemoryStressTester:
    def __init__(self, target_percent=90, verbose=False):
        self.target_percent = target_percent
        self.verbose = verbose
        self.running = True
        self.allocated_memory = []
        self.chunk_size = 100 * 1024 * 1024  # 100MB chunks
        
    def handle_signal(self, signum, frame):
        """Handle shutdown signals"""
        print(f"\n[{datetime.now().strftime('%H:%M:%S')}] Received signal, releasing memory...")
        self.running = False
        
    def get_memory_info(self):
        """Get memory info from /proc/meminfo"""
        with open('/proc/meminfo', 'r') as f:
            lines = f.readlines()
        
        mem_info = {}
        for line in lines:
            parts = line.split()
            if len(parts) >= 2:
                key = parts[0].rstrip(':')
                value = int(parts[1])  # Value in KB
                mem_info[key] = value * 1024  # Convert to bytes
        
        total = mem_info.get('MemTotal', 0)
        available = mem_info.get('MemAvailable', 0)
        used = total - available
        percent = (used / total * 100) if total > 0 else 0
        
        return {
            'total': total,
            'available': available,
            'used': used,
            'percent': percent
        }
        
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
        mem = self.get_memory_info()
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Total system memory: {mem['total'] / (1024**3):.2f} GB")
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Initial memory usage: {mem['percent']:.1f}%\n")
        
        # Phase 1: Ramp up to target
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Phase 1: Allocating memory to reach target...")
        
        allocation_count = 0
        last_percent = 0
        
        while self.running:
            mem = self.get_memory_info()
            current_percent = mem['percent']
            
            if current_percent >= self.target_percent:
                break
                
            if self.allocate_chunk():
                allocation_count += 1
                
                # Update display every 5% increase
                if current_percent - last_percent >= 5 or self.verbose:
                    allocated_gb = (allocation_count * self.chunk_size) / (1024**3)
                    print(f"[*] Allocated {allocated_gb:.2f} GB, Memory usage: {current_percent:.1f}%")
                    last_percent = current_percent
                
                # Small delay to avoid overwhelming the system
                if allocation_count % 10 == 0:
                    time.sleep(0.1)
            else:
                print(f"\n[!] Unable to allocate more memory at {current_percent:.1f}%")
                # Reduce chunk size and try again
                if self.chunk_size > 10 * 1024 * 1024:  # Minimum 10MB
                    self.chunk_size = self.chunk_size // 2
                    print(f"[*] Reduced chunk size to {self.chunk_size / (1024*1024):.0f} MB")
                else:
                    break
        
        if not self.running:
            self.cleanup()
            return
            
        print(f"\n[{datetime.now().strftime('%H:%M:%S')}] Phase 2: Maintaining memory at ~{self.target_percent}%\n")
        
        # Phase 2: Maintain at target level
        last_report = time.time()
        tolerance = 3.0  # +/- 3% tolerance
        
        while self.running:
            mem = self.get_memory_info()
            current_percent = mem['percent']
            
            # Adjust memory to maintain target
            if current_percent < self.target_percent - tolerance:
                # Need more memory
                if self.allocate_chunk():
                    allocation_count += 1
                    if self.verbose:
                        print(f"[+] Added chunk, usage: {current_percent:.1f}%")
            elif current_percent > self.target_percent + tolerance:
                # Free some memory
                if self.free_chunk():
                    allocation_count -= 1
                    if self.verbose:
                        print(f"[-] Freed chunk, usage: {current_percent:.1f}%")
            
            # Periodic status report
            now = time.time()
            if now - last_report >= 5:
                allocated_gb = (len(self.allocated_memory) * self.chunk_size) / (1024**3)
                print(f"[{datetime.now().strftime('%H:%M:%S')}] Status: {allocated_gb:.2f} GB allocated, "
                      f"Memory: {current_percent:.1f}% (target: {self.target_percent}%), "
                      f"Available: {mem['available'] / (1024**3):.2f} GB")
                last_report = now
                
                # Touch some memory to keep it active (prevent swapping)
                if self.allocated_memory and len(self.allocated_memory) > 0:
                    for i in range(min(10, len(self.allocated_memory))):
                        chunk = self.allocated_memory[i]
                        # Touch first and last page
                        chunk[0] = 1
                        chunk[-1] = 1
            
            time.sleep(2)
        
        self.cleanup()
    
    def cleanup(self):
        """Clean up allocated memory"""
        print(f"\n[{datetime.now().strftime('%H:%M:%S')}] Cleaning up...")
        allocated_gb = (len(self.allocated_memory) * self.chunk_size) / (1024**3)
        self.allocated_memory.clear()
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Released {allocated_gb:.2f} GB of memory")
        print(f"[{datetime.now().strftime('%H:%M:%S')}] Memory stress test completed")

def main():
    parser = argparse.ArgumentParser(description='Simple Memory Stress Test Tool')
    parser.add_argument('-p', '--percent', type=float, default=90,
                        help='Target memory usage percentage (default: 90)')
    parser.add_argument('-v', '--verbose', action='store_true',
                        help='Enable verbose output')
    
    args = parser.parse_args()
    
    if args.percent < 1 or args.percent > 99:
        print("Error: Target percentage must be between 1 and 99")
        sys.exit(1)
    
    # Check if running on Linux
    if not os.path.exists('/proc/meminfo'):
        print("Error: This tool requires /proc/meminfo (Linux only)")
        sys.exit(1)
    
    tester = MemoryStressTester(target_percent=args.percent, verbose=args.verbose)
    
    try:
        tester.run()
    except KeyboardInterrupt:
        print("\n[*] Interrupted by user")
        tester.cleanup()
    except Exception as e:
        print(f"\n[!] Error: {e}")
        sys.exit(1)

if __name__ == "__main__":
    main()