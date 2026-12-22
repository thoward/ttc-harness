package check

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// PluginProtocol is the version of the plugin protocol (SPEC.md, section 7).
const PluginProtocol = "ttc-plugin/1"

// Plugin is an executable that extends checks: products/<id>/plugins/<name>/plugin.yaml declares
// it. A check uses it with `uses: <name>` and `with: {options}`. The runner sends one JSON request
// on stdin and reads one JSON response from stdout.
type Plugin struct {
	Format      string   `yaml:"format"`
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Hooks       []string `yaml:"hooks"`
	Command     []string `yaml:"command"`
	Options     []string `yaml:"options"`
	Dir         string   `yaml:"-"`
}

func loadPlugin(root, name string) (*Plugin, error) {
	if !regexpSafe(name) {
		return nil, fmt.Errorf("plugin name %q isn't a plain name", name)
	}
	dir := filepath.Join(root, "plugins", name)
	raw, err := os.ReadFile(filepath.Join(dir, "plugin.yaml"))
	if err != nil {
		return nil, fmt.Errorf("plugin %s: %w", name, err)
	}
	var p Plugin
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("plugin %s: %w", name, err)
	}
	switch {
	case p.Format != PluginProtocol:
		return nil, fmt.Errorf("plugin %s: format must be %q", name, PluginProtocol)
	case p.Name != name:
		return nil, fmt.Errorf("plugin %s: its name field says %q", name, p.Name)
	case len(p.Command) == 0:
		return nil, fmt.Errorf("plugin %s: no command", name)
	case !slices.Contains(p.Hooks, "check"):
		return nil, fmt.Errorf("plugin %s doesn't provide the check hook", name)
	}
	p.Dir = dir
	return &p, nil
}

func regexpSafe(name string) bool {
	for _, r := range name {
		if !(r == '-' || r == '_' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return name != ""
}

func (p *Plugin) accepts(option string) bool { return slices.Contains(p.Options, option) }

type pluginRequest struct {
	Protocol string         `json:"protocol"`
	Hook     string         `json:"hook"`
	Options  map[string]any `json:"options"`
	Values   map[string]any `json:"values"`
	Workdir  string         `json:"workdir"`
	Start    string         `json:"start"`
	Message  string         `json:"message"`
}

type pluginResponse struct {
	Value any    `json:"value"`
	Error string `json:"error"`
}

func (p *Plugin) call(c *Check, ctx Context, env map[string]any) (any, error) {
	options := c.With
	if options == nil {
		options = map[string]any{} // a check with no `with` sends an empty mapping, never null
	}
	req, err := json.Marshal(pluginRequest{Protocol: PluginProtocol, Hook: "check", Options: options,
		Values: env, Workdir: ctx.Dir, Start: ctx.Start, Message: ctx.Message})
	if err != nil {
		return nil, err
	}
	name := p.Command[0]
	if strings.Contains(name, "/") && !filepath.IsAbs(name) {
		name = filepath.Join(p.Dir, name)
	}
	cmd := exec.Command(name, p.Command[1:]...)
	cmd.Dir = p.Dir
	cmd.Stdin = bytes.NewReader(req)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("plugin %s: %v: %s", p.Name, err, stderr.String())
	}
	var resp pluginResponse
	if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("plugin %s: its response isn't JSON: %v", p.Name, err)
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("plugin %s: %s", p.Name, resp.Error)
	}
	return numbers(resp.Value), nil
}
