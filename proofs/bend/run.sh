#!/bin/bash
# Reads one problem on stdin, writes the answer.
exec "$(dirname "$0")/build/waves" +RTS --threads 1 -RTS
