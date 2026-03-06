package localdev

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
	path, _ := os.Getwd()

	return &Provider{
		dirs: []string{filepath.Join(path, "testdata")},
	}
}

func (p *Provider) Name() string { return "testdata" }

func (p *Provider) Dirs() []string { return p.dirs }

func (p *Provider) Match(path string) bool {
	return strings.HasSuffix(path, "jsonl")
}

func (p *Provider) Parse() {
	fmt.Println("parser for local dev")
}
