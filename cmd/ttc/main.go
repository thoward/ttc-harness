// Command ttc runs Time to Competency (TTC) / Independent Learning Factor (ILF) studies: does a
// participant, given only a docset, reach a verified outcome, with how much effort and how much help?
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/thoward/ttc-harness/internal/agent"
	"github.com/thoward/ttc-harness/internal/product"
	"github.com/thoward/ttc-harness/internal/study"
)

// Pinned, so a rerun uses the same model. Each result also records the model the backend
// reports actually answering.
const (
	DefaultParticipantModel = "claude-haiku-5-5"
	DefaultProctorModel     = "claude-haiku-5-5"
)

var version = "dev"

const usage = `ttc: measure whether documentation gets a participant to a verified outcome.

Usage:
  ttc show        --product <id>                     the product's customers, use cases, tasks and docsets
  ttc test-checks --product <id> [--task <ids>]      evaluate every output fixture: each must get its declared outcome
  ttc check       --product <id> --task <id> <dir>   evaluate one end state (a directory; .message is the final message)
  ttc run         --product <id> --task <ids|all> --docset <names> [--reps 1] [--parallel 3]
                  [--out results/<product>] [--participant-model M] [--proctor-model M]
  ttc summarize   <results-dir> [--runs <task>]      Markdown tables of the results
  ttc version

<ids> and <names> are comma-separated. Products live in <root>/products/<id>/product.md;
--root defaults to the current directory.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "show":
		err = show(args)
	case "test-checks":
		err = testChecks(args)
	case "check":
		err = checkOne(args)
	case "run":
		err = run(args)
	case "summarize":
		err = summarize(args)
	case "version":
		fmt.Println("ttc", version)
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ttc:", err)
		os.Exit(1)
	}
}

type common struct {
	fs      *flag.FlagSet
	root    *string
	product *string
}

func newFlags(name string) common {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	return common{fs, fs.String("root", ".", "directory holding products/"), fs.String("product", "", "product id")}
}

func (c common) load() (*product.Product, error) {
	if *c.product == "" {
		return nil, fmt.Errorf("--product is required")
	}
	return product.Load(*c.root, *c.product)
}

func pickTasks(p *product.Product, spec string) ([]*product.Task, error) {
	if spec == "" || spec == "all" {
		return p.Tasks(), nil
	}
	var out []*product.Task
	for _, id := range strings.Split(spec, ",") {
		t, err := p.Task(strings.TrimSpace(id))
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func show(args []string) error {
	c := newFlags("show")
	c.fs.Parse(args)
	p, err := c.load()
	if err != nil {
		return err
	}
	fmt.Printf("%s (%s)\n", p.Name, p.ID)
	for _, cu := range p.Customers {
		fmt.Printf("  customer %s: %s\n", cu.ID, cu.Name)
		for _, u := range cu.UseCases {
			fmt.Printf("    use case %s: %s\n      outcome: %s\n", u.ID, u.Description, u.Outcome)
			for _, t := range u.Tasks {
				fmt.Printf("      task %s [%s]: %d checks in %s, %d output fixtures\n", t.ID, t.Role, len(t.Checks.Checks), t.ChecksFile, len(t.Outputs))
			}
		}
	}
	fmt.Println("  docsets:")
	for _, d := range p.Docsets {
		_, err := p.DocsetDir(d.Name)
		state := "present"
		if err != nil {
			state = "MISSING"
		}
		fmt.Printf("    %-10s %-8s %s\n", d.Name, state, d.Description)
	}
	return nil
}

func testChecks(args []string) error {
	c := newFlags("test-checks")
	taskSpec := c.fs.String("task", "all", "task ids")
	c.fs.Parse(args)
	p, err := c.load()
	if err != nil {
		return err
	}
	tasks, err := pickTasks(p, *taskSpec)
	if err != nil {
		return err
	}
	bad, total := 0, 0
	for _, t := range tasks {
		if err := t.Preflight(); err != nil {
			return fmt.Errorf("%s: %w", t.ID, err)
		}
		if len(t.Outputs) == 0 {
			fmt.Printf("BAD %-24s has no output fixtures: nothing shows its checks work\n", t.ID)
			bad++
			continue
		}
		for _, f := range t.Outputs {
			total++
			v, err := p.EvaluateFixture(t, p.Path(f.File))
			if err != nil {
				return fmt.Errorf("%s %s: %w", t.ID, f.File, err)
			}
			mark := "ok "
			if v.Outcome != f.Expect {
				mark, bad = "BAD", bad+1
			}
			fmt.Printf("%s %-24s expect %-9s %-44s %s: %.100s\n", mark, t.ID, f.Expect, f.File, v.Outcome, v.Message)
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d of %d output fixtures misbehave", bad, total)
	}
	fmt.Printf("all %d output fixtures behave\n", total)
	return nil
}

func checkOne(args []string) error {
	c := newFlags("check")
	taskID := c.fs.String("task", "", "task id")
	c.fs.Parse(args)
	if c.fs.NArg() != 1 {
		return fmt.Errorf("usage: ttc check --product <id> --task <id> <end-state-dir>")
	}
	p, err := c.load()
	if err != nil {
		return err
	}
	t, err := p.Task(*taskID)
	if err != nil {
		return err
	}
	if err := t.Preflight(); err != nil {
		return err
	}
	v, err := p.EvaluateFixture(t, c.fs.Arg(0))
	if err != nil {
		return err
	}
	for _, r := range v.Records {
		fmt.Printf("  %-5v %s %s\n", r.Passed, r.Check, r.Message)
	}
	fmt.Printf("%s: %s\n", v.Outcome, v.Message)
	if v.Outcome != "competent" {
		os.Exit(1)
	}
	return nil
}

func run(args []string) error {
	c := newFlags("run")
	taskSpec := c.fs.String("task", "", "task ids, or all")
	docsets := c.fs.String("docset", "", "docset names")
	reps := c.fs.Int("reps", 1, "runs per task and docset")
	parallel := c.fs.Int("parallel", 3, "runs at a time")
	out := c.fs.String("out", "", "results directory (default results/<product>)")
	participantModel := c.fs.String("participant-model", DefaultParticipantModel, "the participant's model")
	proctorModel := c.fs.String("proctor-model", DefaultProctorModel, "the proctor's model")
	c.fs.Parse(args)
	if *taskSpec == "" || *docsets == "" {
		return fmt.Errorf("--task and --docset are required")
	}
	p, err := c.load()
	if err != nil {
		return err
	}
	tasks, err := pickTasks(p, *taskSpec)
	if err != nil {
		return err
	}
	if *out == "" {
		*out = "results/" + p.ID
	}
	cfg := study.Config{Backend: agent.ClaudeCLI{}, ParticipantModel: *participantModel, ProctorModel: *proctorModel,
		OutDir: *out, Log: os.Stdout}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	names := strings.Split(*docsets, ",")
	if len(tasks) == 1 && len(names) == 1 && *reps == 1 {
		_, err := study.Run(ctx, cfg, p, tasks[0], names[0])
		return err
	}
	failed, err := study.Batch(ctx, cfg, p, tasks, names, *reps, *parallel, os.Stdout)
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d run(s) errored", failed)
	}
	return nil
}

func summarize(args []string) error {
	fs := flag.NewFlagSet("summarize", flag.ExitOnError)
	runsOf := fs.String("runs", "", "also list every run of this task")
	// Allow the results directory before or after the flags.
	var dir string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		dir, args = args[0], args[1:]
	}
	fs.Parse(args)
	if dir == "" {
		dir = fs.Arg(0)
	}
	if dir == "" {
		return fmt.Errorf("usage: ttc summarize <results-dir> [--runs <task>]")
	}
	results, err := study.LoadResults(dir)
	if err != nil {
		return err
	}
	if len(results) == 0 {
		return fmt.Errorf("no results in %s", dir)
	}
	study.Summarize(os.Stdout, results, *runsOf)
	return nil
}
