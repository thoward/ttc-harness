package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// fileTool is a file tool the API backends give a model themselves, confined to its working
// directory. The Claude Code CLI has its own; these do the same jobs for models run directly.
type fileTool struct {
	Name        string
	Kind        Capability
	Description string
	Schema      map[string]any // JSON Schema properties
	Required    []string
	run         func(dir string, in map[string]any) (string, error)
}

const maxResult = 100_000 // characters a tool returns at most

var fileTools = []fileTool{
	{Name: "read_file", Kind: ReadFiles, Description: "Read a text file in the working directory. Paths are relative to it.",
		Schema: map[string]any{"path": map[string]any{"type": "string", "description": "the file to read"}}, Required: []string{"path"},
		run: func(dir string, in map[string]any) (string, error) {
			p, err := inside(dir, str(in["path"]))
			if err != nil {
				return "", err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return "", errors.New("no such file")
			}
			return clip(string(b)), nil
		}},
	{Name: "list_files", Kind: SearchFiles, Description: "List files in the working directory whose paths match a glob pattern, such as **/*.md.",
		Schema: map[string]any{"pattern": map[string]any{"type": "string", "description": "a glob; ** matches any number of directories"}}, Required: []string{"pattern"},
		run: func(dir string, in map[string]any) (string, error) {
			re, err := globRegexp(str(in["pattern"]))
			if err != nil {
				return "", err
			}
			var out []string
			walk(dir, func(rel string) {
				if re.MatchString(rel) {
					out = append(out, rel)
				}
			})
			return list(out), nil
		}},
	{Name: "search_files", Kind: SearchFiles, Description: "Search the text of files in the working directory for a regular expression. Returns matching lines as path:line: text.",
		Schema: map[string]any{
			"pattern": map[string]any{"type": "string", "description": "a regular expression (RE2 syntax)"},
			"glob":    map[string]any{"type": "string", "description": "only search files matching this glob (optional)"}},
		Required: []string{"pattern"},
		run: func(dir string, in map[string]any) (string, error) {
			re, err := regexp.Compile(str(in["pattern"]))
			if err != nil {
				return "", fmt.Errorf("bad pattern: %v", err)
			}
			var only *regexp.Regexp
			if g := str(in["glob"]); g != "" {
				if only, err = globRegexp(g); err != nil {
					return "", err
				}
			}
			var out []string
			walk(dir, func(rel string) {
				if only != nil && !only.MatchString(rel) && !only.MatchString(filepath.Base(rel)) {
					return
				}
				b, err := os.ReadFile(filepath.Join(dir, rel))
				if err != nil {
					return
				}
				for i, line := range strings.Split(string(b), "\n") {
					if re.MatchString(line) {
						out = append(out, fmt.Sprintf("%s:%d: %s", rel, i+1, line))
					}
				}
			})
			return list(out), nil
		}},
	{Name: "write_file", Kind: WriteFiles, Description: "Write a file in the working directory, replacing it if it exists.",
		Schema: map[string]any{
			"path":    map[string]any{"type": "string", "description": "the file to write"},
			"content": map[string]any{"type": "string", "description": "the file's whole new content"}},
		Required: []string{"path", "content"},
		run: func(dir string, in map[string]any) (string, error) {
			p, err := inside(dir, str(in["path"]))
			if err != nil {
				return "", err
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return "", err
			}
			if err := os.WriteFile(p, []byte(str(in["content"])), 0o644); err != nil {
				return "", err
			}
			return "wrote " + str(in["path"]), nil
		}},
}

// toolsFor lists the file tools for some capabilities. Web isn't a file tool: each backend gives
// it its own way, or refuses it.
func toolsFor(caps []Capability) []fileTool {
	var out []fileTool
	for _, t := range fileTools {
		for _, c := range caps {
			if t.Kind == c {
				out = append(out, t)
			}
		}
	}
	return out
}

// call runs a tool and makes the step that records it.
func callTool(tools []fileTool, dir, name, rawInput string) (Step, string, bool) {
	var in map[string]any
	if err := json.Unmarshal([]byte(rawInput), &in); err != nil {
		in = nil
	}
	st := Step{Tool: name, Input: in}
	for _, t := range tools {
		if t.Name != name {
			continue
		}
		st.Kind = t.Kind
		if p := str(in["path"]); p != "" {
			st.Path = filepath.Join(dir, filepath.Clean("/" + p)[1:])
		}
		if in == nil {
			st.Error = true
			return st, "the tool's input isn't valid JSON", true
		}
		out, err := t.run(dir, in)
		if err != nil {
			st.Error = true
			return st, err.Error(), true
		}
		st.ResultChars = len(out)
		return st, out, false
	}
	st.Error = true
	return st, "no tool named " + name, true
}

// inside resolves a path given to a tool, refusing any outside dir, through .. or a symlink.
func inside(dir, p string) (string, error) {
	if p == "" {
		return "", errors.New("no path given")
	}
	if filepath.IsAbs(p) {
		if rel, err := filepath.Rel(dir, p); err == nil && !strings.HasPrefix(rel, "..") {
			p = rel
		}
	}
	full := filepath.Join(dir, p)
	rel, err := filepath.Rel(dir, full)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(p) {
		return "", errors.New("that path is outside the working directory")
	}
	if real, err := filepath.EvalSymlinks(full); err == nil {
		realDir, _ := filepath.EvalSymlinks(dir)
		if r, err := filepath.Rel(realDir, real); err != nil || r == ".." || strings.HasPrefix(r, "../") {
			return "", errors.New("that path is outside the working directory")
		}
	}
	return full, nil
}

func walk(dir string, fn func(rel string)) {
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		fn(filepath.ToSlash(rel))
		return nil
	})
}

// globRegexp turns a glob into a regexp over slash-separated paths: * matches within a directory,
// ** across directories, ? one character. A pattern with no slash also matches a file's name alone.
func globRegexp(g string) (*regexp.Regexp, error) {
	if g == "" {
		return nil, errors.New("no pattern given")
	}
	var sb strings.Builder
	sb.WriteString("^")
	if !strings.Contains(g, "/") {
		sb.WriteString("(?:.*/)?")
	}
	for i := 0; i < len(g); i++ {
		switch c := g[i]; c {
		case '*':
			if i+1 < len(g) && g[i+1] == '*' {
				i++
				if i+1 < len(g) && g[i+1] == '/' {
					i++
					sb.WriteString("(?:.*/)?")
				} else {
					sb.WriteString(".*")
				}
			} else {
				sb.WriteString("[^/]*")
			}
		case '?':
			sb.WriteString("[^/]")
		default:
			sb.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	sb.WriteString("$")
	return regexp.Compile(sb.String())
}

func list(items []string) string {
	if len(items) == 0 {
		return "(nothing matched)"
	}
	sort.Strings(items)
	return clip(strings.Join(items, "\n"))
}

func clip(s string) string {
	if len(s) > maxResult {
		return s[:maxResult] + "\n…(cut: the result was longer than 100,000 characters)"
	}
	return s
}
