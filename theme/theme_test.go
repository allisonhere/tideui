package theme

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// The package exists so that applications on any Bubble Tea or Lip Gloss
// version can use the palettes; one third-party import would undo that.
func TestImportsOnlyStandardLibrary(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no source files: %v", err)
	}
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			if strings.Contains(imp.Path.Value, ".") {
				t.Errorf("%s imports %s", name, imp.Path.Value)
			}
		}
	}
}

func TestBuiltin(t *testing.T) {
	seen := map[string]bool{}
	for _, th := range Builtin {
		if seen[th.Name] {
			t.Errorf("duplicate theme %q", th.Name)
		}
		seen[th.Name] = true
		if got, ok := ByName(th.Name); !ok || got != th {
			t.Errorf("ByName(%q) did not return the theme", th.Name)
		}
		for role, c := range map[string]Color{
			"Fg": th.Fg, "success": th.SuccessColor(), "warning": th.WarningColor(), "error": th.ErrorColor(),
			"link": th.LinkColor(), "quote": th.QuoteColor(), "tag": th.TagColor(), "unread": th.UnreadColor(),
		} {
			if got := ContrastRatio(c, th.Bg); got < 4.5 {
				t.Errorf("%s %s is %.2f:1 on its background, want 4.5", th.Name, role, got)
			}
		}
	}
	if got, ok := ByName("no such theme"); ok || got != Builtin[0] {
		t.Errorf("unknown name gave %q, %v", got.Name, ok)
	}
}
