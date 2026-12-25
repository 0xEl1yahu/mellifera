#!/bin/bash
# Runs the built program in the container, on standard input.
exec docker exec -i rattle-trial /src/build/waves
