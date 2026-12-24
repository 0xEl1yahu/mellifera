#!/usr/bin/env python3
"""Runs in the Rust container: one worker process per request line, answers in the same order."""
import concurrent.futures, os, subprocess, sys

def ask(line):
    p = subprocess.run([sys.argv[1]], input=line, capture_output=True, timeout=20)
    return p.stdout.strip() if p.returncode == 0 and p.stdout else b'{"crash":%d}' % p.returncode

with concurrent.futures.ThreadPoolExecutor(os.cpu_count()) as pool:
    for out in pool.map(ask, sys.stdin.buffer): sys.stdout.buffer.write(out + b"\n")
