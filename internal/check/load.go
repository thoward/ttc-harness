package check

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Format is the format line every check file declares (SPEC.md).
const Format = "ttc-study/1"

// file is a check file as written. `let` is a YAML mapping whose order matters (later
// expressions can use earlier names), so it's decoded from the node, not into a Go map.
type file struct {
	Format      string           `yaml:"format"`
	Description string           `yaml:"description"`
	Extends     string           `yaml:"extends"`
	Parse       string           `yaml:"parse"`
	Let         yaml.Node        `yaml:"let"`
	Rules       []Rule           `yaml:"rules"`
	Append      map[string][]any `yaml:"append"`
	HTTP        *HTTP            `yaml:"http"`
	Exec        []string         `yaml:"exec"`
	PassMessage string           `yaml:"pass_message"`
}

// Load reads a check file, resolving `extends`, and validates the result. Every file involved must
// be inside root (the product directory).
func Load(path, root string) (*Spec, error) {
	s, err := load(path, root, nil)
	if err != nil {
		return nil, err
	}
	if s.Parse == "" && len(s.Exec) == 0 {
		return nil, fmt.Errorf("%s: parse is required", path)
	}
	if err := s.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

func load(path, root string, seen []string) (*Spec, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if rel, err := filepath.Rel(root, abs); err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return nil, fmt.Errorf("%s is outside the product directory", path)
	}
	for _, p := range seen {
		if p == abs {
			return nil, fmt.Errorf("%s: extends itself, through %s", path, strings.Join(seen, " -> "))
		}
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	var f file
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if f.Format != Format {
		return nil, fmt.Errorf("%s: format must be %q, not %q", path, Format, f.Format)
	}
	lets, err := decodeLets(&f.Let)
	if err != nil {
		return nil, fmt.Errorf("%s: let: %w", path, err)
	}
	name := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
	s := Spec{Name: name, Path: abs, Description: f.Description, Parse: f.Parse, Let: lets,
		Rules: f.Rules, Append: f.Append, HTTP: f.HTTP, Exec: f.Exec, PassMessage: f.PassMessage,
		Dir: filepath.Dir(abs)}
	if f.Extends == "" {
		return &s, nil
	}
	base, err := load(filepath.Join(filepath.Dir(abs), f.Extends), root, append(seen, abs))
	if err != nil {
		return nil, err
	}
	m := s.merge(*base)
	return &m, nil
}

func decodeLets(n *yaml.Node) ([]Let, error) {
	if n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, errors.New("must be a mapping of name: expression")
	}
	var lets []Let
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if v.Kind != yaml.ScalarNode {
			return nil, fmt.Errorf("%s: the expression must be a string", k.Value)
		}
		lets = append(lets, Let{Name: k.Value, Expr: v.Value})
	}
	return lets, nil
}
