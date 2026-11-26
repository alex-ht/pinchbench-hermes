package judge

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildPromptRequiresDeliverableFiles(t *testing.T) {
	got := BuildPrompt("name", "Write report.md", "A file named report.md", "- completeness", nil, "(no workspace)")
	if !strings.Contains(got, "score 0") || !strings.Contains(got, "chat transcript") {
		t.Fatalf("prompt missing deliverable rule:\n%s", got)
	}
}

func TestTemplateEchoRejected(t *testing.T) {
	v := Verdict{
		Scores: map[string]float64{"criterion": 0},
		Notes:  "brief justification",
	}
	prompt := BuildPrompt("name", "do the task", "expected", "- clarity\n- coverage", nil, "")
	if err := templateEcho(v, prompt); err == nil {
		t.Fatal("template was accepted")
	}
	real := Verdict{Scores: map[string]float64{"clarity": 0.5, "coverage": 1}, Notes: "the file was missing"}
	if err := templateEcho(real, prompt); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceOmitsJunkBinaryAndCaps(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "venv", "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "venv", "lib", "pkg.py"), []byte("print('from venv')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "out.txt"), []byte("the answer\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blob.bin"), []byte{0xff, 0xfe, 0x00, 0x01}, 0o644); err != nil {
		t.Fatal(err)
	}
	diff := "" +
		"diff -ruN a/venv/lib/pkg.py b/venv/lib/pkg.py\n--- a/venv/lib/pkg.py\n+++ b/venv/lib/pkg.py\n@@ -0,0 +1 @@\n+print('from venv')\n" +
		"diff -ruN a/out.txt b/out.txt\n--- a/out.txt\n+++ b/out.txt\n@@ -0,0 +1 @@\n+the answer\n" +
		"Binary files a/blob.bin and b/blob.bin differ\n"
	got := WorkspaceSection(dir, nil, diff)
	if strings.Contains(got, "from venv") || strings.Contains(got, "pkg.py") {
		t.Fatalf("venv leaked:\n%s", got)
	}
	if !strings.Contains(got, "out.txt") || !strings.Contains(got, "the answer") {
		t.Fatalf("real file missing:\n%s", got)
	}
	if !strings.Contains(got, "omitted") {
		t.Fatalf("no truncation notice:\n%s", got)
	}
	if strings.Contains(got, "blob.bin") {
		t.Fatalf("binary path leaked:\n%s", got)
	}
	var many strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&many, "diff -ruN a/f%d.txt b/f%d.txt\n%s\n", i, i, strings.Repeat("y", 4000))
	}
	capped, n := sanitizeDiff(many.String())
	if n == 0 || len(capped) > workspaceDiffCap+400 {
		t.Fatalf("cap len %d omitted %d", len(capped), n)
	}
	if !strings.Contains(capped, "omitted") {
		t.Fatal("cap notice missing")
	}
}
