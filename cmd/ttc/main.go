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
  ttc init        [--product widgets]
                  create a starter study to edit
  ttc mirror      --product <id> [--name <docset>] <docs-url>
                  make a docset from a docs website
  ttc show        --product <id>
                  the product's customers, use cases, tasks and docsets
  ttc check       --product <id> --task <id> [--message <file>] <dir>
                  run a task's checks against a directory, as if it were a run's ending state
  ttc run         --product <id> --task <ids|all> --docset <names> [--reps 1] [--parallel 3]
                  [--out results/<product>] [--batch <name>]
                  [--participant-model [provider:]model] [--proctor-model [provider:]model]
                  [--proctor none] [--participant human [--participant-id <pseudonym>] [--proctor human]]
                  run tasks; each ttc run is a batch, with its own directory under --out
  ttc summarize   <results-dir>... [--runs <task>]
                  Markdown tables of the results; batches are kept apart, to compare them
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
	case "init":
		err = initStudy(args)
	case "mirror":
		err = mirrorDocs(args)
	case "show":
		err = show(args)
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
				role := ""
				if t.Role != "" {
					role = " [" + t.Role + "]"
				}
				fmt.Printf("      task %s%s: %d checks in %s\n", t.ID, role, len(t.Checks.Checks), t.ChecksFile)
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

func checkOne(args []string) error {
	c := newFlags("check")
	taskID := c.fs.String("task", "", "task id")
	msgFile := c.fs.String("message", "", "a file holding the participant's final message")
	c.fs.Parse(args)
	if c.fs.NArg() != 1 {
		return fmt.Errorf("usage: ttc check --product <id> --task <id> [--message <file>] <dir>")
	}
	message := ""
	if *msgFile != "" {
		b, err := os.ReadFile(*msgFile)
		if err != nil {
			return err
		}
		message = string(b)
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
	v, err := p.EvaluateDir(t, c.fs.Arg(0), message)
	if err != nil {
		return err
	}
	for _, r := range v.Records {
		if r.Passed {
			fmt.Printf("  ok    %s\n", r.Check)
		} else {
			fmt.Printf("  FAIL  %s: %s\n", r.Check, r.Message)
		}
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
	out := c.fs.String("out", "", "results directory; each batch gets a subdirectory (default results/<product>)")
	participantModel := c.fs.String("participant-model", DefaultParticipantModel, "the participant's model, as [provider:]model; providers: claude-cli (the default), anthropic, openai, gemini, groq, ollama, openai-compatible")
	proctorModel := c.fs.String("proctor-model", DefaultProctorModel, "the proctor's model, as [provider:]model; claude-cli or anthropic, since it searches the web")
	participant := c.fs.String("participant", "agent", "agent (a model), or human (a person, at this terminal)")
	participantID := c.fs.String("participant-id", "", "with --participant human: a pseudonym to record, such as p07 (not a name)")
	proctor := c.fs.String("proctor", "agent", "agent (the proctor model), none (no one answers: the participant has only the docs), or, with --participant human, human (a person answers, at this terminal)")
	workdir := c.fs.String("workdir", "ttc-work", "with --participant human: where to make their working directory")
	batch := c.fs.String("batch", "", "add to this batch, or start one with this name, instead of a new batch named for the time")
	c.fs.Parse(args)
	if *taskSpec == "" || *docsets == "" {
		return fmt.Errorf("--task and --docset are required")
	}
	if *participant != "agent" && *participant != "human" {
		return fmt.Errorf("--participant is agent or human")
	}
	if *proctor != "agent" && *proctor != "human" && *proctor != "none" {
		return fmt.Errorf("--proctor is agent, human or none")
	}
	human := *participant == "human"
	if !human && (*participantID != "" || *proctor == "human") {
		return fmt.Errorf("--participant-id and --proctor human are for --participant human")
	}
	if human && (strings.Contains(*taskSpec, ",") || *taskSpec == "all" || strings.Contains(*docsets, ",") || *reps != 1) {
		return fmt.Errorf("a person does one run at a time: give one --task and one --docset, and no --reps")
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
	names := strings.Split(*docsets, ",")
	for _, t := range tasks {
		for _, d := range names {
			if err := study.Preflight(p, t, d); err != nil {
				return fmt.Errorf("%s / %s: %w", t.ID, d, err)
			}
		}
	}
	backends := &agent.Backends{}
	if human {
		*participantModel = "human"
	} else if _, _, err := backends.For(*participantModel); err != nil {
		return err
	}
	if *proctor == "human" || *proctor == "none" {
		*proctorModel = *proctor
	} else if be, _, err := backends.For(*proctorModel); err != nil {
		return err
	} else if _, ok := be.(*agent.OpenAICompatible); ok {
		return fmt.Errorf("--proctor-model %s: the proctor searches the web, so it needs a claude-cli or anthropic model", *proctorModel)
	}
	m := &study.Manifest{BatchID: *batch, TTCVersion: version, Product: p.ID, Docsets: names, Reps: *reps, Parallel: *parallel,
		ParticipantModel: *participantModel, ProctorModel: *proctorModel}
	for _, t := range tasks {
		m.Tasks = append(m.Tasks, t.ID)
	}
	dir, err := study.StartBatch(*out, m)
	if err != nil {
		return err
	}
	cfg := study.Config{Backends: backends, ParticipantModel: *participantModel, ProctorModel: *proctorModel,
		OutDir: dir, BatchID: m.BatchID, Version: version, Log: os.Stdout, NoProctor: *proctor == "none"}
	if human {
		cfg.Human = &study.Human{In: os.Stdin, Out: os.Stdout, ID: *participantID, Workdir: *workdir, HumanProctor: *proctor == "human"}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	total, failed := len(tasks)*len(names)**reps, 0
	if total == 1 {
		fmt.Printf("batch %s -> %s\n", m.BatchID, dir)
		if _, err := study.Run(ctx, cfg, p, tasks[0], names[0]); err != nil {
			failed = 1
			fmt.Fprintln(os.Stderr, "ttc:", err)
		}
	} else if failed, err = study.Batch(ctx, cfg, p, tasks, names, *reps, *parallel, os.Stdout); err != nil {
		return err
	}
	if err := m.Finish(dir, total, failed); err != nil {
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
	// Directories may come before or after the flags.
	var dirs []string
	for len(args) > 0 {
		if !strings.HasPrefix(args[0], "-") {
			dirs, args = append(dirs, args[0]), args[1:]
			continue
		}
		fs.Parse(args)
		args = fs.Args()
	}
	if len(dirs) == 0 {
		return fmt.Errorf("usage: ttc summarize <results-dir>... [--runs <task>]")
	}
	var results []study.Result
	for _, dir := range dirs {
		rs, err := study.LoadResults(dir)
		if err != nil {
			return err
		}
		results = append(results, rs...)
	}
	if len(results) == 0 {
		return fmt.Errorf("no results in %s", strings.Join(dirs, ", "))
	}
	study.Summarize(os.Stdout, results, *runsOf)
	return nil
}
