package graph

import _ "embed"

// WorkerSource is the graph worker, a Python program that computes what
// Compute does. It's data here: package work runs it (AGENTS.md R8).
//
//go:embed py/mellifera_graph.py
var WorkerSource string
