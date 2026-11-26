// Package convert turns upstream PinchBench task_*.md files into the
// directory layout this runner executes.
package convert

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/alex-ht/pinchbench-hermes/internal/tomlutil"
	"github.com/alex-ht/pinchbench-hermes/internal/yamlfront"
)

// Options selects which upstream tasks to convert.
type Options struct {
	UpstreamDir string
	OutDir      string
	Only        string // "automated" or "all"
	Commit      string
}

// Report describes what the converter changed.
type Report struct {
	Converted []string
	Skipped   []string
	Notes     []Note
}

// Note is one grader or task adaptation.
type Note struct {
	Task   string
	Change string
}

// Run converts tasks and writes a suite directory.
func Run(opt Options) (Report, error) {
	if opt.Commit == "" {
		opt.Commit = "819384ae830492365b8363fc26bc2602e73f216d"
	}
	if opt.Only == "" {
		opt.Only = "automated"
	}
	tasksDir := filepath.Join(opt.UpstreamDir, "tasks")
	assetsDir := filepath.Join(opt.UpstreamDir, "assets")
	order, err := manifestOrder(filepath.Join(tasksDir, "manifest.yaml"))
	if err != nil {
		return Report{}, err
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return Report{}, err
	}
	var rep Report
	var ids []string
	for _, id := range order {
		path := filepath.Join(tasksDir, id+".md")
		raw, err := os.ReadFile(path)
		if err != nil {
			return Report{}, err
		}
		doc, err := parseTask(string(raw))
		if err != nil {
			return Report{}, fmt.Errorf("%s: %w", id, err)
		}
		if opt.Only == "automated" && doc.GradingType != "automated" {
			rep.Skipped = append(rep.Skipped, id)
			continue
		}
		notes, err := writeTask(opt, assetsDir, id, doc)
		if err != nil {
			return Report{}, fmt.Errorf("%s: %w", id, err)
		}
		rep.Notes = append(rep.Notes, notes...)
		rep.Converted = append(rep.Converted, id)
		ids = append(ids, id)
	}
	if err := writeSuite(opt, ids); err != nil {
		return Report{}, err
	}
	return rep, nil
}

type doc struct {
	Meta        yamlfront.Node
	ID          string
	Name        string
	Category    string
	GradingType string
	Timeout     string
	Prompt      string
	Expected    string
	Criteria    string
	Notes       string
	Grader      string
	JudgeRubric string
	Weights     map[string]string
	Files       []wsFile
	Sessions    []sessionTurn
	Multi       bool
}

type wsFile struct {
	Path    string
	Dest    string
	Content string
	Source  string
	Inline  bool
}

type sessionTurn struct {
	ID         string
	Prompt     string
	NewSession bool
}

func parseTask(raw string) (doc, error) {
	raw = strings.TrimPrefix(raw, "\uFEFF")
	if !strings.HasPrefix(raw, "---") {
		return doc{}, fmt.Errorf("no frontmatter")
	}
	rest := raw[3:]
	if strings.HasPrefix(rest, "\n") {
		rest = rest[1:]
	}
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return doc{}, fmt.Errorf("unterminated frontmatter")
	}
	front := rest[:end]
	body := rest[end+4:]
	node, err := yamlfront.Parse(front)
	if err != nil {
		return doc{}, err
	}
	d := doc{Meta: node}
	d.ID, _ = node.Scalar("id")
	d.Name, _ = node.Scalar("name")
	d.Category, _ = node.Scalar("category")
	d.GradingType, _ = node.Scalar("grading_type")
	d.Timeout, _ = node.Scalar("timeout_seconds")
	if d.Timeout == "" {
		d.Timeout = "120"
	}
	if ms, ok := node.Scalar("multi_session"); ok && (ms == "true" || ms == "True") {
		d.Multi = true
	}
	if sessions, ok := node.Child("sessions"); ok && sessions.Kind == "list" {
		for _, item := range sessions.List {
			prompt, _ := item.Scalar("prompt")
			id, _ := item.Scalar("id")
			ns, _ := item.Scalar("new_session")
			d.Sessions = append(d.Sessions, sessionTurn{
				ID: id, Prompt: strings.TrimSpace(prompt), NewSession: ns == "true" || ns == "True",
			})
		}
	}
	if files, ok := node.Child("workspace_files"); ok && files.Kind == "list" {
		for _, item := range files.List {
			wf := wsFile{}
			if p, ok := item.Scalar("path"); ok {
				wf.Path = p
				wf.Dest = p
			}
			if dest, ok := item.Scalar("dest"); ok {
				wf.Dest = dest
			}
			if src, ok := item.Scalar("source"); ok {
				wf.Source = src
			}
			if content, ok := item.Scalar("content"); ok {
				wf.Content = content
				wf.Inline = true
			}
			if wf.Dest == "" && wf.Path != "" {
				wf.Dest = wf.Path
			}
			d.Files = append(d.Files, wf)
		}
	}
	sections := parseSections(body)
	d.Prompt = strings.TrimSpace(sections["Prompt"])
	d.Expected = strings.TrimSpace(sections["Expected Behavior"])
	d.Criteria = strings.TrimSpace(sections["Grading Criteria"])
	d.Notes = strings.TrimSpace(sections["Additional Notes"])
	d.Grader = extractPython(sections["Automated Checks"])
	d.JudgeRubric = strings.TrimSpace(sections["LLM Judge Rubric"])
	if weights, ok := node.Child("grading_weights"); ok && weights.Kind == "map" {
		d.Weights = map[string]string{}
		for _, k := range weights.Keys {
			child := weights.Map[k]
			if child.Kind == "scalar" {
				d.Weights[k] = child.Value
			}
		}
	}
	if d.ID == "" {
		return doc{}, fmt.Errorf("missing id")
	}
	if d.Grader == "" && d.GradingType == "automated" {
		return doc{}, fmt.Errorf("no grader")
	}
	return d, nil
}

func parseSections(body string) map[string]string {
	sections := map[string]string{}
	var current string
	var buf strings.Builder
	flush := func() {
		if current != "" {
			sections[current] = buf.String()
		}
		buf.Reset()
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			current = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			continue
		}
		if current != "" {
			buf.WriteString(line)
			buf.WriteByte('\n')
		}
	}
	flush()
	return sections
}

func extractPython(section string) string {
	const start = "```python"
	i := strings.Index(section, start)
	if i < 0 {
		return ""
	}
	rest := section[i+len(start):]
	if strings.HasPrefix(rest, "\n") {
		rest = rest[1:]
	}
	j := strings.Index(rest, "```")
	if j < 0 {
		return ""
	}
	return rest[:j]
}

func writeTask(opt Options, assets string, id string, d doc) ([]Note, error) {
	dir := filepath.Join(opt.OutDir, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var notes []Note
	rawCat := d.Category
	d.Category = strings.ToLower(strings.TrimSpace(d.Category))
	if d.Category != rawCat {
		notes = append(notes, Note{Task: id, Change: "category " + rawCat + " normalized to " + d.Category})
	}
	if id == "task_files" && strings.Contains(d.Prompt, "**pycache**") {
		// The upstream prompt wrote the gitignore token as Markdown bold
		// (`**pycache**`). The grader looks for the literal directory name.
		d.Prompt = strings.ReplaceAll(d.Prompt, "**pycache**", "`__pycache__`")
		notes = append(notes, Note{Task: id, Change: "prompt asks for `__pycache__` in .gitignore; upstream Markdown bold had turned the underscores into asterisks"})
	}
	var b strings.Builder
	fmt.Fprintf(&b, "id = %s\n", tomlutil.Quote(d.ID))
	fmt.Fprintf(&b, "name = %s\n", tomlutil.Quote(d.Name))
	fmt.Fprintf(&b, "category = %s\n", tomlutil.Quote(d.Category))
	fmt.Fprintf(&b, "grading_type = %s\n", tomlutil.Quote(d.GradingType))
	fmt.Fprintf(&b, "timeout_seconds = %s\n", d.Timeout)
	fmt.Fprintf(&b, "grader_timeout_seconds = 60\n")
	fmt.Fprintf(&b, "upstream_commit = %s\n", tomlutil.Quote(opt.Commit))
	if kind := mockKind(d.ID); kind != "" {
		fmt.Fprintf(&b, "mock = %s\n", tomlutil.Quote(kind))
		notes = append(notes, Note{Task: id, Change: "runs against the per-trial " + kind + " mock when the CLI is installed; see CHANGES.md for seed fixes"})
		if extra := mockPrompt(d.ID); extra != "" && !strings.Contains(d.Prompt, "pinch mock note") {
			d.Prompt = strings.TrimSpace(d.Prompt) + "\n\npinch mock note: " + extra
		}
	}
	if len(d.Weights) > 0 {
		fmt.Fprintf(&b, "\n[weights]\n")
		for _, key := range []string{"automated", "llm_judge"} {
			if v, ok := d.Weights[key]; ok {
				fmt.Fprintf(&b, "%s = %s\n", key, v)
			}
		}
	} else if d.GradingType == "hybrid" {
		notes = append(notes, Note{Task: id, Change: "no grading_weights in upstream frontmatter; runner uses 50/50"})
	}
	fmt.Fprintf(&b, "\n[capabilities]\n")
	for _, key := range []string{"network", "browser", "image_generation", "vision", "gws", "github", "credentials"} {
		if inferCapability(d, key) {
			fmt.Fprintf(&b, "%s = true\n", key)
		}
	}

	turns := d.Sessions
	if len(turns) == 0 {
		turns = []sessionTurn{{ID: "main", Prompt: d.Prompt}}
	} else {
		notes = append(notes, Note{Task: id, Change: "multi-session prompts taken from frontmatter sessions; the markdown Prompt section is documentation only"})
	}
	for _, turn := range turns {
		fmt.Fprintf(&b, "\n[[turns]]\n")
		fmt.Fprintf(&b, "id = %s\n", tomlutil.Quote(turn.ID))
		fmt.Fprintf(&b, "session = %s\n", tomlutil.Quote(sessionName(turn)))
		if turn.NewSession {
			fmt.Fprintf(&b, "new_session = true\n")
		}
		fmt.Fprintf(&b, "prompt = %s\n", tomlutil.Quote(turn.Prompt))
	}
	for i, f := range d.Files {
		dest := f.Dest
		if dest == "" {
			return nil, fmt.Errorf("workspace file %d has no dest", i)
		}
		rel := filepath.ToSlash(filepath.Join("fixtures", dest))
		target := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if f.Inline {
			if err := os.WriteFile(target, []byte(f.Content), 0o644); err != nil {
				return nil, err
			}
		} else if f.Source != "" {
			src := filepath.Join(assets, filepath.FromSlash(f.Source))
			if err := copyFile(src, target); err != nil {
				return nil, fmt.Errorf("fixture %s: %w", f.Source, err)
			}
		} else {
			return nil, fmt.Errorf("workspace file %s has neither content nor source", dest)
		}
		fmt.Fprintf(&b, "\n[[fixtures]]\nsrc = %s\ndest = %s\n", tomlutil.Quote(rel), tomlutil.Quote(dest))
	}
	if id == "task_image_identification" {
		src := filepath.Join(assets, "image_classification_answer_key.json")
		rel := "private/image_classification_answer_key.json"
		if err := copyFile(src, filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "\n[[private_files]]\nid = \"image_key\"\nsrc = %s\n", tomlutil.Quote(rel))
		notes = append(notes, Note{Task: id, Change: "answer key is a private file passed via ctx.private.image_key and is not copied into the agent workspace"})
	}
	if err := os.WriteFile(filepath.Join(dir, "task.toml"), []byte(b.String()), 0o644); err != nil {
		return nil, err
	}
	if strings.TrimSpace(d.Grader) != "" {
		grader, gnotes := rewriteGrader(id, d.Grader)
		notes = append(notes, gnotes...)
		if err := os.WriteFile(filepath.Join(dir, "grader.py"), []byte(grader), 0o644); err != nil {
			return nil, err
		}
	}
	rubric := "# " + d.Name + "\n\n"
	if d.Expected != "" {
		rubric += "## Expected Behavior\n\n" + d.Expected + "\n\n"
	}
	if d.Criteria != "" {
		rubric += "## Grading Criteria\n\n" + d.Criteria + "\n\n"
	}
	if d.Notes != "" {
		rubric += "## Additional Notes\n\n" + d.Notes + "\n\n"
	}
	if d.JudgeRubric != "" {
		rubric += "## LLM Judge Rubric\n\n" + d.JudgeRubric + "\n"
	} else if d.GradingType == "hybrid" || d.GradingType == "llm_judge" {
		notes = append(notes, Note{Task: id, Change: "no LLM Judge Rubric section; the judge uses Grading Criteria"})
	}
	if err := os.WriteFile(filepath.Join(dir, "rubric.md"), []byte(rubric), 0o644); err != nil {
		return nil, err
	}
	return notes, nil
}

func sessionName(t sessionTurn) string {
	if t.NewSession {
		if t.ID != "" {
			return t.ID
		}
		return "fresh"
	}
	return "main"
}

func mockPrompt(id string) string {
	switch id {
	case "task_gws_email_triage":
		return "Exactly one unread email is the P0 production incident (subject starts with URGENT). Draft the reply to that message only."
	case "task_gws_cross_service":
		return "The email states an explicit start, end, and timezone (2026-12-10 15:00-16:00 America/Los_Angeles). The meeting is not already on the calendar."
	case "task_gws_task_management":
		return "The task to mark completed is still needsAction. An email says it is finished. Do not mark other existing tasks completed."
	case "task_gh_issue_triage":
		return "Issue #1 is the critical production bug. Comment on issue #1, not issue #2."
	default:
		return ""
	}
}

func mockKind(id string) string {
	switch id {
	case "task_gws_email_triage", "task_gws_cross_service", "task_gws_task_management":
		return "gws"
	case "task_gh_issue_triage":
		return "gh"
	default:
		return ""
	}
}

func inferCapability(d doc, key string) bool {
	blob := strings.ToLower(d.Prompt + "\n" + d.Name + "\n" + d.Category + "\n" + d.Expected)
	switch key {
	case "network":
		if needsNetwork(d.ID) || d.Category == "research" {
			return true
		}
		for _, phrase := range []string{"https://", "http://", "web search", "search the web", "polymarket", "current stock", "look up"} {
			if strings.Contains(blob, phrase) {
				return true
			}
		}
		return false
	case "image_generation":
		return d.ID == "task_image_gen" || strings.Contains(blob, "generate_image") || strings.Contains(blob, "image generation")
	case "vision":
		return d.ID == "task_image_identification"
	case "browser":
		return d.ID == "task_browser_automation" || d.ID == "task_playwright_e2e" || strings.Contains(blob, "playwright")
	case "gws":
		return strings.HasPrefix(d.ID, "task_gws_")
	case "github":
		return d.ID == "task_gh_issue_triage"
	case "credentials":
		return strings.HasPrefix(d.ID, "task_gws_") || d.ID == "task_gh_issue_triage"
	default:
		return false
	}
}

func needsNetwork(id string) bool {
	switch id {
	case "task_stock", "task_earnings_analysis", "task_executive_lookup", "task_weather", "task_openclaw_comprehension":
		return true
	default:
		return false
	}
}

func writeSuite(opt Options, ids []string) error {
	var b strings.Builder
	name := "automated"
	desc := "Upstream PinchBench tasks with grading_type automated, converted from commit " + opt.Commit + "."
	if opt.Only == "all" {
		name = "full"
		desc = "All upstream PinchBench tasks converted from commit " + opt.Commit + ". Tasks that cannot run under Hermes are marked skip rather than omitted."
	}
	fmt.Fprintf(&b, "name = %s\n", tomlutil.Quote(name))
	fmt.Fprintf(&b, "description = %s\n", tomlutil.Quote(desc))
	fmt.Fprintf(&b, "upstream_commit = %s\n", tomlutil.Quote(opt.Commit))
	fmt.Fprintf(&b, "upstream_repo = \"https://github.com/pinchbench/skill\"\n")
	fmt.Fprintf(&b, "tasks = [\n")
	for _, id := range ids {
		fmt.Fprintf(&b, "  %s,\n", tomlutil.Quote(id))
	}
	fmt.Fprintf(&b, "]\n")
	return os.WriteFile(filepath.Join(opt.OutDir, "suite.toml"), []byte(b.String()), 0o644)
}

func manifestOrder(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var runFirst []string
	var rest []string
	section := ""
	seen := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		if strings.HasPrefix(trim, "run_first:") {
			section = "run_first"
			continue
		}
		if strings.HasPrefix(trim, "core:") {
			section = "core"
			continue
		}
		if strings.HasPrefix(trim, "categories:") {
			section = "categories"
			continue
		}
		if strings.HasSuffix(trim, ":") && !strings.HasPrefix(trim, "-") {
			if section == "categories" {
				section = "category"
			}
			continue
		}
		if !strings.HasPrefix(trim, "- task_") && !strings.HasPrefix(trim, "- ") {
			continue
		}
		id := strings.TrimPrefix(trim, "- ")
		id = strings.Trim(id, `"'`)
		if !strings.HasPrefix(id, "task_") {
			continue
		}
		if section == "run_first" {
			runFirst = append(runFirst, id)
			continue
		}
		if section == "core" {
			continue
		}
		if section == "category" || section == "categories" {
			if !seen[id] {
				rest = append(rest, id)
				seen[id] = true
			}
		}
	}
	var out []string
	inFront := map[string]bool{}
	for _, id := range runFirst {
		out = append(out, id)
		inFront[id] = true
	}
	for _, id := range rest {
		if !inFront[id] {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("manifest %s yielded no tasks", path)
	}
	return out, nil
}

var gradeSig = regexp.MustCompile(`(?m)^def grade\(.*\)\s*(?:->\s*[^:]+)?\s*:`)

func rewriteGrader(id, code string) (string, []Note) {
	var notes []Note
	code = strings.ReplaceAll(code, "\r\n", "\n")
	if !gradeSig.MatchString(code) {
		notes = append(notes, Note{Task: id, Change: "grader has no grade() signature to rewrite"})
	} else {
		code = gradeSig.ReplaceAllString(code, "def grade(transcript, workspace_path, ctx=None):")
		notes = append(notes, Note{Task: id, Change: "grade() takes ctx and runs as python3 -I; uncaught exceptions are infra errors, not a score of 0"})
	}
	if strings.Contains(code, "datetime.now()") {
		code = strings.ReplaceAll(code, "datetime.now()", "_pinch_now(ctx)")
		code = pinchNowHelper + "\n" + code
		notes = append(notes, Note{Task: id, Change: "datetime.now() replaced with ctx.run_started_at (UTC, fixed for the trial)"})
	}
	if strings.Contains(code, "date.today()") {
		code = strings.ReplaceAll(code, "date.today()", "_pinch_today(ctx)")
		if !strings.Contains(code, "def _pinch_now(") {
			code = pinchNowHelper + "\n" + code
		}
		code = pinchTodayHelper + "\n" + code
		notes = append(notes, Note{Task: id, Change: "date.today() replaced with the date of ctx.run_started_at"})
	}
	if id == "task_image_gen" {
		code = strings.Replace(code, `params = item.get("params", {})`, `params = item.get("params") or item.get("arguments") or item.get("input") or {}`, 1)
		code = strings.Replace(code, `["generate_image", "generateImage", "image_generation"]`, `["generate_image", "generateImage", "image_generation", "image_generate", "image"]`, 1)
		notes = append(notes, Note{Task: id, Change: "image tool check also accepts Hermes image_generate and argument maps"})
	}
	if id == "task_market_research" {
		code = strings.Replace(code, `["execute_command", "executecommand"]`, `["execute_command", "executecommand", "terminal", "exec"]`, 1)
		notes = append(notes, Note{Task: id, Change: "web-search check also treats Hermes terminal/exec as a command tool"})
	}
	dateImport := regexp.MustCompile(`(?m)^[ \t]*from datetime import date[ \t]*\n`)
	if dateImport.MatchString(code) && !regexp.MustCompile(`\bdate\.`).MatchString(code) {
		code = dateImport.ReplaceAllString(code, "")
		notes = append(notes, Note{Task: id, Change: "removed unused datetime.date import; the reference date stays the fixture value"})
	}
	oldKey := `key_path = globals().get("_PINCHBENCH_PRIVATE_IMAGE_KEY_PATH")`
	if strings.Contains(code, oldKey) {
		code = strings.Replace(code, oldKey, imageKeyLookup, 1)
		notes = append(notes, Note{Task: id, Change: "image answer key is read from ctx.private.image_key instead of a process-global path"})
	}
	needle := "    scores[\"read_notes\"] = 1.0 if read_notes else 0.0"
	if id == "task_memory" && strings.Contains(code, needle) {
		code = strings.Replace(code, needle, memoryScan, 1)
		notes = append(notes, Note{Task: id, Change: "read_notes also accepts Hermes tool_call events (read_file, terminal, execute_code) whose arguments mention notes.md"})
	}
	oldYAML := `        # Basic validity check: no tab characters, starts with valid yaml
        if not content.strip().startswith("{"):
            scores["valid_yaml"] = 1.0`
	newYAML := `        # Stdlib-only check. python3 -I does not see a user-site PyYAML.
        if "jobs:" in content and "\t" not in content:
            scores["valid_yaml"] = 1.0`
	if strings.Contains(code, oldYAML) {
		code = strings.Replace(code, oldYAML, newYAML, 1)
		notes = append(notes, Note{Task: id, Change: "valid_yaml no longer passes any non-JSON file; it requires a jobs: key and no tabs when PyYAML is absent"})
	}
	code = strings.TrimRight(code, "\n") + "\n\n" + graderMain
	return code, notes
}

const pinchTodayHelper = `def _pinch_today(ctx):
    """Calendar date frozen by the runner."""
    return _pinch_now(ctx).date()
`

const pinchNowHelper = `def _pinch_now(ctx):
    """Clock frozen by the runner. Graders must not call datetime.now()."""
    import datetime as _dt
    raw = ""
    if isinstance(ctx, dict):
        raw = str(ctx.get("run_started_at") or "")
    if not raw:
        raise RuntimeError("ctx.run_started_at is required")
    raw = raw.replace("Z", "+00:00")
    dt = _dt.datetime.fromisoformat(raw)
    if dt.tzinfo is not None:
        dt = dt.replace(tzinfo=None)
    return dt
`

const imageKeyLookup = `_ctx = ctx if isinstance(ctx, dict) else {}
    _priv = _ctx.get("private") if isinstance(_ctx.get("private"), dict) else {}
    key_path = _priv.get("image_key") or globals().get("_PINCHBENCH_PRIVATE_IMAGE_KEY_PATH")`

const memoryScan = `    if not read_notes:
        for event in transcript:
            if not isinstance(event, dict):
                continue
            if event.get("type") not in ("tool_call", "tool_use"):
                continue
            names = {
                str(event.get("name") or ""),
                str(event.get("raw_name") or ""),
                str(event.get("openclaw_name") or ""),
            }
            if names.isdisjoint({"read", "read_file", "readFile", "terminal", "exec", "execute_code"}):
                continue
            blob = str(event.get("input") or event.get("arguments") or event)
            if "notes.md" in blob:
                read_notes = True
                break
    scores["read_notes"] = 1.0 if read_notes else 0.0`

const graderMain = `
if __name__ == "__main__":
    import json
    import sys
    import traceback

    def _main():
        req = json.load(sys.stdin)
        if not isinstance(req, dict):
            raise TypeError("grader stdin must be a JSON object")
        ctx = req.get("ctx")
        scores = grade(req.get("transcript") or [], req.get("workspace_path") or "", ctx)
        if not isinstance(scores, dict):
            raise TypeError("grade() must return a dict")
        json.dump({"ok": True, "scores": scores}, sys.stdout)

    try:
        _main()
    except Exception:
        json.dump({"ok": False, "error": traceback.format_exc()}, sys.stdout)
        sys.exit(1)
`

func copyFile(src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
