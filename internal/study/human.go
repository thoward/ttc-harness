package study

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thoward/ttc-harness/internal/agent"
)

// errNoProctor is what asking returns in a run with no proctor.
var errNoProctor = errors.New("this run has no proctor")

const (
	noProctorNote  = "not answered: this run has no proctor"
	noProctorReply = "No one can answer: this run has no expert. Carry on from the documentation, or, if you can't do the task, write why to stuck.txt."
)

// participantPrompt is the agent participant's system prompt, naming the tools its backend gives it.
// For the Claude Code CLI with a proctor it is ParticipantPrompt exactly, so results stay comparable
// with earlier ones. With no proctor, it says there's no one to ask.
func participantPrompt(backend string, noProctor bool) string {
	prompt := ParticipantPrompt
	if noProctor {
		prompt = mustReplace(prompt,
			"- If the documentation doesn't tell you something you need, don't guess: ask. Write your question\n  to `question.txt` and end your turn. An expert colleague will answer it, and you'll continue from\n  there. Their answers are as reliable as the documentation: use them.\n",
			"- There's no one to ask: the documentation is all you have. If it doesn't tell you something you\n  need, don't guess.\n",
			"If you can't do the task, even with the expert's help, write why",
			"If you can't do the task from the documentation, write why")
	}
	if backend == "claude-cli" {
		return prompt
	}
	return strings.NewReplacer("Read, Grep and Glob,", "read_file, search_files and list_files,",
		"and Write, to save", "and write_file, to save").Replace(prompt)
}

// humanPrompt is a person's instructions; with no proctor, they say there's no one to ask.
func humanPrompt(noProctor bool) string {
	if !noProctor {
		return HumanPrompt
	}
	return mustReplace(HumanPrompt,
		"If the docs don't tell you something you need, ask here, at the > prompt: type your question and\npress Enter. An expert will answer, and their answers are as reliable as the docs. Each question\ncounts, so ask when you need to, not to check.\n",
		"There's no one to ask in this session: the docs are all you have.\n",
		"If you can't do it, even with the expert's help, type stuck",
		"If you can't do it from the docs, type stuck")
}

// mustReplace replaces each old with its new, and panics if one isn't there: the prompts are
// embedded, so a mismatch is a bug, caught by the tests.
func mustReplace(s string, pairs ...string) string {
	for i := 0; i < len(pairs); i += 2 {
		if !strings.Contains(s, pairs[i]) {
			panic("prompt text not found: " + pairs[i])
		}
		s = strings.Replace(s, pairs[i], pairs[i+1], 1)
	}
	return s
}

// lines reads the terminal a line at a time, in the background, so a run can still be interrupted.
func (h *Human) lines() <-chan string {
	h.once.Do(func() {
		h.ch = make(chan string)
		go func() {
			sc := bufio.NewScanner(h.In)
			for sc.Scan() {
				h.ch <- sc.Text()
			}
			close(h.ch)
		}()
	})
	return h.ch
}

var errInputEnded = errors.New("the terminal's input ended before the participant typed done or stuck")

func (h *Human) readLine(ctx context.Context, prompt string) (string, error) {
	fmt.Fprint(h.Out, prompt)
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case line, ok := <-h.lines():
		if !ok {
			return "", errInputEnded
		}
		return strings.TrimSpace(line), nil
	}
}

// session runs a person through the task at the terminal. It returns when their time started: when
// they pressed Enter, after reading the instructions.
func (h *Human) session(ctx context.Context, r *Result, dir, instructions string, ask func(string) (string, error)) (time.Time, error) {
	fmt.Fprintf(h.Out, "\n%s\n", instructions)
	if _, err := h.readLine(ctx, "Press Enter when you're ready to start. The clock starts then. "); err != nil {
		return time.Time{}, err
	}
	start := time.Now()
	fmt.Fprintln(h.Out, "Started. Open task.md in your working directory.")
	for {
		line, err := h.readLine(ctx, "> ")
		if err != nil {
			return start, err
		}
		switch strings.ToLower(line) {
		case "":
			continue
		case "done":
			// The clock stopped when they typed done; writing the note doesn't count. Returning a
			// start that far back makes the run's TTC come out as the time up to done.
			elapsed := time.Since(start)
			note, err := h.readLine(ctx, "Done. In a sentence or two, what did you do? (Enter to skip) ")
			if err != nil {
				return start, err
			}
			r.FinalParticipantMessage = note
			return time.Now().Add(-elapsed), nil
		case "stuck":
			elapsed := time.Since(start)
			why, err := h.readLine(ctx, "Why couldn't you do it? ")
			if err != nil {
				return start, err
			}
			if why == "" {
				why = "(no reason given)"
			}
			if err := os.WriteFile(filepath.Join(dir, "stuck.txt"), []byte(why+"\n"), 0o644); err != nil {
				return start, err
			}
			r.FinalParticipantMessage = why
			return time.Now().Add(-elapsed), nil
		}
		r.ILF++
		if len(r.QA) >= MaxHelpRounds {
			note := fmt.Sprintf("not answered: the participant used all %d help rounds", MaxHelpRounds)
			r.QA = append(r.QA, QA{Question: line, Note: note})
			r.Transcript = append(r.Transcript, agent.Step{Asked: line})
			fmt.Fprintf(h.Out, "No more help: you've asked %d questions, the most a run allows. Carry on, or type done or stuck.\n", MaxHelpRounds)
			continue
		}
		fmt.Fprintln(h.Out, "Asking the expert…")
		answer, err := ask(line)
		if errors.Is(err, errNoProctor) {
			r.QA = append(r.QA, QA{Question: line, Note: noProctorNote})
			r.Transcript = append(r.Transcript, agent.Step{Asked: line})
			fmt.Fprintf(h.Out, "%s\n", noProctorReply)
			continue
		}
		if err != nil {
			return start, err
		}
		r.QA = append(r.QA, QA{Question: line, Answer: answer})
		r.Transcript = append(r.Transcript, agent.Step{Asked: line, Expert: answer})
		fmt.Fprintf(h.Out, "\nExpert: %s\n\n", answer)
	}
}

// expert asks the person proctoring for an answer, at the same terminal.
func (h *Human) expert(ctx context.Context, question string) (string, error) {
	fmt.Fprintf(h.Out, "\n--- For the expert ---\nThe participant asks: %s\nType the answer, then a line with only a period.\n", question)
	var lines []string
	for {
		line, err := h.readLine(ctx, "")
		if err != nil {
			return "", err
		}
		if line == "." {
			break
		}
		lines = append(lines, line)
	}
	fmt.Fprintln(h.Out, "--- Back to the participant ---")
	return strings.TrimSpace(strings.Join(lines, "\n")), nil
}
