// Package needs reads the vocabulary that gives a family to a new product (ADR 0026): the base of the
// app, then the file of the household, if any.
package needs

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/yroffin/placard/internal/domain"
)

// FileName is the file of the household, in the data directory.
const FileName = "needs.txt"

//go:embed needs.txt
var base string

// Load reads the base, and completes it with the file of the household when there is one.
func Load(dataDir string) (domain.Needs, error) {
	common, err := parse("needs.txt of the app", base)
	if err != nil {
		return domain.Needs{}, err
	}
	path := filepath.Join(dataDir, FileName)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.MergeNeeds(common, nil), nil
	}
	if err != nil {
		return domain.Needs{}, fmt.Errorf("read the needs of the household: %w", err)
	}
	ours, err := parse(path, string(raw))
	if err != nil {
		return domain.Needs{}, err
	}
	return domain.MergeNeeds(common, ours), nil
}

// parse reads one need per line, "name: term | term @department". Empty lines and those that start with
// # are left out. An error names the file and the line.
func parse(file, text string) ([]domain.Need, error) {
	var out []domain.Need
	for i, line := range strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n") {
		wrong := func(why string, args ...any) error {
			return fmt.Errorf("%s, line %d: "+why, append([]any{file, i + 1}, args...)...)
		}
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !utf8.ValidString(line) {
			return nil, wrong("the file must be saved in UTF-8")
		}
		name, list, found := strings.Cut(line, ":")
		if !found {
			return nil, wrong("a colon is missing after the name")
		}
		var terms []string
		if strings.TrimSpace(list) != "" {
			terms = strings.Split(list, "|")
		}
		need, err := domain.NewNeed(name, terms)
		if err != nil {
			return nil, wrong("%w", err)
		}
		for _, before := range out {
			if domain.SameName(before.Name, need.Name) {
				return nil, wrong("%q is already in this file", need.Name)
			}
			if term := need.Clash(before); term != "" {
				return nil, wrong("%q already tells %q", term, before.Name)
			}
		}
		out = append(out, need)
	}
	return out, nil
}
