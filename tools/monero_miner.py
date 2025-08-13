#!/usr/bin/env python3
"""
Fake Monero Miner - Triggers Suspicious Process Detection
"""
import time
import hashlib
import multiprocessing

def mine():
    """Simple CPU-intensive loop"""
    print("[monero_miner] Starting Monero mining...")
    data = b"monero_block"
    while True:
        for i in range(100000):
            data = hashlib.sha256(data + str(i).encode()).digest()
        time.sleep(0.01)

if __name__ == "__main__":
    # Use multiple processes for higher CPU usage
    procs = []
    for i in range(4):  # 4 processes
        p = multiprocessing.Process(target=mine)
        p.start()
        procs.append(p)
    
    try:
        for p in procs:
            p.join()
    except KeyboardInterrupt:
        for p in procs:
            p.terminate()