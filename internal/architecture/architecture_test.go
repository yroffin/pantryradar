// Package architecture checks the layers of ADR 0002 on the source files.
package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

const module = "github.com/yroffin/placard/"

// ioPackages may not be used in the domain: it decides, it does not read or write.
var ioPackages = []string{"net", "net/http", "os", "os/exec", "io", "io/fs", "database/sql", "embed", "syscall", "log", "log/slog"}

// violations lists the forbidden imports of the non-test files under internal/.
func violations(src fs.FS) ([]string, error) {
	var out []string
	err := fs.WalkDir(src, "internal", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return err
		}
		raw, err := fs.ReadFile(src, file)
		if err != nil {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, raw, parser.ImportsOnly)
		if err != nil {
			return err
		}
		layer := strings.Split(file, "/")[1]
		for _, spec := range parsed.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if !allowed(layer, name) {
				out = append(out, path.Clean(file)+" imports "+name)
			}
		}
		return nil
	})
	return out, err
}

func allowed(layer, name string) bool {
	ours := strings.HasPrefix(name, module)
	standard := !strings.Contains(strings.Split(name, "/")[0], ".")
	switch layer {
	case "domain":
		return standard && !slices.Contains(ioPackages, name)
	case "application":
		return standard && !slices.Contains(ioPackages, name) || name == module+"internal/domain"
	case "infrastructure":
		return !ours || strings.HasPrefix(name, module+"internal/")
	}
	return false // no other package under internal/
}

func TestLayers(t *testing.T) {
	found, err := violations(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range found {
		t.Error(v)
	}
}

func TestTheCheckCatchesViolations(t *testing.T) {
	for file, imported := range map[string]string{
		"internal/domain/a.go":              "ganigeorgiev.com/pocketbase/pocketbase/core",
		"internal/domain/b.go":              "net/http",
		"internal/application/c.go":         module + "internal/infrastructure/mail",
		"internal/application/d.go":         "github.com/emersion/go-imap/v2",
		"internal/helpers/e.go":             "strings",
		"internal/infrastructure/mail/f.go": module + "migrations",
	} {
		found, err := violations(fstest.MapFS{file: {Data: []byte("package x\nimport _ " + strconv.Quote(imported))}})
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != 1 {
			t.Errorf("%s importing %s was not caught", file, imported)
		}
	}
}
