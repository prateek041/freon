package claudecode

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Provider struct {
	dirs []string
}

func New() *Provider {
	home, _ := os.UserHomeDir()
	return &Provider{
		dirs: []string{
			filepath.Join(home, ".claude", "projects"),
		},
	}
}

func (p *Provider) Name() string { return "claudecode" }

func (p *Provider) Dirs() []string { return p.dirs }

func (p *Provider) Match(path string) bool {
	return strings.HasSuffix(path, ".jsonl")
}

func (p *Provider) Parse() {
	fmt.Println("Parser for cursor ran")
}
