// launch bench JOBS.json OUT.json : times programs started from Go, in a freshly shuffled order each round.
// launch try PROG INPUT ARGS...   : one start with a 60 s limit; prints ok, missing, failed or timeout.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type job struct {
	Name  string
	Cmd   []string
	Input string
	Dir   string
	Env   []string
	Runs  int
	NS    []int64
	RSS   []int64
	Note  string
	in    []byte
	runs  int
}

func once(j *job, limit time.Duration) (time.Duration, int64, error) {
	ctx, stop := context.WithTimeout(context.Background(), limit)
	defer stop()
	c := exec.CommandContext(ctx, j.Cmd[0], j.Cmd[1:]...)
	var out bytes.Buffer
	c.Stdin, c.Stdout, c.Dir, c.Env = bytes.NewReader(j.in), &out, j.Dir, j.Env
	t := time.Now()
	err := c.Run()
	d := time.Since(t)
	if ctx.Err() != nil {
		return d, 0, ctx.Err()
	}
	if err != nil {
		return d, 0, err
	}
	return d, c.ProcessState.SysUsage().(*syscall.Rusage).Maxrss, nil
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func bench(in, out string) {
	raw, err := os.ReadFile(in)
	must(err)
	var js []*job
	must(json.Unmarshal(raw, &js))
	for _, j := range js {
		if j.Input != "" {
			j.in, err = os.ReadFile(j.Input)
			must(err)
		}
		j.runs = j.Runs
		for i := 0; i < 5 && j.runs > 0; i++ {
			d, _, err := once(j, time.Minute)
			if errors.Is(err, context.DeadlineExceeded) {
				j.runs, j.Note = 0, "over the 60 s limit"
			} else if err != nil {
				j.runs, j.Note = 0, "failed: "+err.Error()
			} else if d > time.Second && j.runs > 30 {
				j.runs = 30
			}
		}
	}
	r := rand.New(rand.NewSource(23122026))
	for round := 0; ; round++ {
		var now []*job
		for _, j := range js {
			if round < j.runs {
				now = append(now, j)
			}
		}
		if len(now) == 0 {
			break
		}
		r.Shuffle(len(now), func(a, b int) { now[a], now[b] = now[b], now[a] })
		for _, j := range now {
			d, m, err := once(j, time.Minute)
			if err != nil {
				j.Note += " run failed: " + err.Error()
				continue
			}
			j.NS, j.RSS = append(j.NS, d.Nanoseconds()), append(j.RSS, m)
		}
	}
	raw, err = json.Marshal(js)
	must(err)
	must(os.WriteFile(out, raw, 0o644))
}

func try(prog, input string, args []string) {
	raw, err := os.ReadFile(input)
	must(err)
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	c := exec.CommandContext(ctx, prog, args...)
	c.Stdin = bytes.NewReader(raw)
	c.WaitDelay = time.Second
	out, err := c.Output()
	var ee *exec.ExitError
	switch {
	case ctx.Err() != nil:
		fmt.Println("timeout")
	case errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist):
		fmt.Println("missing")
	case errors.As(err, &ee):
		fmt.Printf("failed %s\n", ee.ProcessState)
	case err != nil:
		fmt.Println("other", err)
	default:
		fmt.Println("ok")
		os.Stdout.Write(out)
	}
}

func main() {
	if os.Args[1] == "bench" {
		bench(os.Args[2], os.Args[3])
	} else {
		try(os.Args[2], os.Args[3], os.Args[4:])
	}
}
