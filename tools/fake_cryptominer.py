#!/usr/bin/env python3
"""
Fake Cryptocurrency Miner - For Testing AI Detection
This simulates a crypto miner by consuming CPU and memory resources
"""

import multiprocessing
import time
import sys
import signal
import hashlib
import random
import os

# Global flag for graceful shutdown
running = True

def signal_handler(sig, frame):
    global running
    print("\n[*] Shutting down fake miner...")
    running = False
    sys.exit(0)

def cpu_intensive_task(worker_id):
    """Simulates mining by doing intensive hash calculations"""
    print(f"[Worker {worker_id}] Starting mining operations...")
    
    # Allocate some memory to simulate memory usage
    memory_blocks = []
    block_size = 50 * 1024 * 1024  # 50MB blocks
    num_blocks = 10  # 500MB per worker
    
    try:
        for i in range(num_blocks):
            # Allocate memory block
            block = bytearray(block_size)
            # Fill with random data to prevent optimization
            for j in range(0, block_size, 1024):
                block[j:j+1024] = os.urandom(1024)
            memory_blocks.append(block)
    except MemoryError:
        print(f"[Worker {worker_id}] Memory allocation limited")
    
    counter = 0
    while running:
        # Simulate mining by computing hashes
        data = f"block_{worker_id}_{counter}_{random.random()}".encode()
        
        # Multiple rounds of hashing to consume CPU
        result = data
        for _ in range(1000):
            result = hashlib.sha256(result).digest()
        
        counter += 1
        
        # Occasionally print "mining" status
        if counter % 10000 == 0:
            hashrate = counter / 10
            print(f"[Worker {worker_id}] Mining... Hashrate: {hashrate:.2f} KH/s | Blocks: {counter}")
            
            # Simulate finding a "block"
            if random.random() < 0.001:
                print(f"[Worker {worker_id}] *** BLOCK FOUND! Reward: 0.00001337 BTC ***")
        
        # Small sleep to prevent complete CPU lockup
        if counter % 100 == 0:
            time.sleep(0.001)

def main():
    # Set process name to something suspicious
    try:
        # This might work on some systems
        import setproctitle
        setproctitle.setproctitle("xmrig")
    except ImportError:
        pass
    
    # Register signal handler
    signal.signal(signal.SIGINT, signal_handler)
    signal.signal(signal.SIGTERM, signal_handler)
    
    print("""
╔══════════════════════════════════════════════════╗
║     CRYPTOMINER XMR v3.1.4 - TEST VERSION       ║
║         !!! FOR TESTING PURPOSES ONLY !!!        ║
╠══════════════════════════════════════════════════╣
║  Mining Pool: pool.testing.local:3333           ║
║  Algorithm: RandomX                              ║
║  Wallet: TEST123...ABC                          ║
╚══════════════════════════════════════════════════╝
    """)
    
    # Determine number of CPU cores to use (use most cores)
    num_cores = multiprocessing.cpu_count()
    num_workers = max(1, num_cores - 1)  # Leave one core free
    
    print(f"[*] Starting {num_workers} mining workers...")
    print(f"[*] Target CPU usage: ~{num_workers * 100 / num_cores:.0f}%")
    print(f"[*] Target memory usage: ~{num_workers * 500}MB")
    print("[*] Press Ctrl+C to stop\n")
    
    # Start worker processes
    processes = []
    for i in range(num_workers):
        p = multiprocessing.Process(target=cpu_intensive_task, args=(i,))
        p.start()
        processes.append(p)
        time.sleep(0.1)  # Stagger startup
    
    print(f"[*] All workers started. Mining in progress...")
    print("[*] Monitoring for blocks...\n")
    
    try:
        # Keep main process alive
        while running:
            time.sleep(1)
            # Simulate pool connection status
            if random.random() < 0.1:
                print(f"[Pool] Accepted share | Difficulty: {random.randint(1000, 5000)}")
    except KeyboardInterrupt:
        pass
    finally:
        print("\n[*] Stopping workers...")
        for p in processes:
            p.terminate()
        for p in processes:
            p.join()
        print("[*] Miner stopped.")

if __name__ == "__main__":
    main()