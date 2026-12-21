package study

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/thoward/ttc-harness/internal/product"
)

// Batch runs every task x docset, reps times each, a few at a time. A single run is a data point,
// not a result. A run that errors is reported and skipped, not retried, so the log shows it.
func Batch(ctx context.Context, cfg Config, p *product.Product, tasks []*product.Task, docsets []string, reps, parallel int, out io.Writer) (failed int, err error) {
	for _, t := range tasks {
		for _, d := range docsets {
			if err := Preflight(p, t, d); err != nil {
				return 0, fmt.Errorf("%s / %s: %w", t.ID, d, err)
			}
		}
	}
	type job struct {
		t   *product.Task
		d   string
		rep int
	}
	var jobs []job
	for rep := 1; rep <= reps; rep++ {
		for _, t := range tasks {
			for _, d := range docsets {
				jobs = append(jobs, job{t, d, rep})
			}
		}
	}
	fmt.Fprintf(out, "batch %s: %d runs -> %s\n", cfg.BatchID, len(jobs), cfg.OutDir)
	if parallel < 1 {
		parallel = 1
	}
	var mu sync.Mutex
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()
			c := cfg
			c.Log = nil
			c.Concurrency = parallel
			r, err := Run(ctx, c, p, j.t, j.d)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed++
				fmt.Fprintf(out, "%-24s %-18s rep %d  ERROR  %v\n", j.t.ID, j.d, j.rep, err)
				return
			}
			fmt.Fprintf(out, "%-24s %-18s rep %d  %-10s TTC=%4.0fs ILF=%d steps=%2d tokens=%3dk  %s\n", j.t.ID, j.d, j.rep,
				r.Outcome, r.TTCSeconds, r.ILF, r.Effort.Steps, (r.Effort.Tokens+500)/1000, r.RunID)
		}(j)
	}
	wg.Wait()
	return failed, nil
}
