package tomlutil

import "testing"

func TestDecodeSubset(t *testing.T) {
	src := `
# comment
id = "task_sanity"
timeout_seconds = 60
enabled = true
ratio = 1.5

tasks = [
  "task_sanity",
  "task_calendar",
]

[capabilities]
network = false

[[turns]]
id = "main"
new_session = false
prompt = '''
Say "hi"
line 2
'''

[[turns]]
id = "next"
prompt = """
back\\slash
"""

[[fixtures]]
src = "fixtures/a.txt"
dest = "a.txt"
`
	m, err := Decode(src)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := String(m, "id"); got != "task_sanity" {
		t.Fatalf("id %q", got)
	}
	n, err := Int(m, "timeout_seconds", 0)
	if err != nil || n != 60 {
		t.Fatalf("timeout %d %v", n, err)
	}
	tasks, err := StringList(m, "tasks")
	if err != nil || len(tasks) != 2 || tasks[1] != "task_calendar" {
		t.Fatalf("tasks %#v %v", tasks, err)
	}
	turns, err := TableList(m, "turns")
	if err != nil || len(turns) != 2 {
		t.Fatal(err, turns)
	}
	prompt, _ := String(turns[0], "prompt")
	if prompt != "Say \"hi\"\nline 2\n" {
		t.Fatalf("prompt %q", prompt)
	}
	p2, _ := String(turns[1], "prompt")
	if p2 != "back\\slash\n" {
		t.Fatalf("p2 %q", p2)
	}
	caps, err := Table(m, "capabilities")
	if err != nil {
		t.Fatal(err)
	}
	net, err := Bool(caps, "network", true)
	if err != nil || net {
		t.Fatalf("network %v %v", net, err)
	}
}

func TestQuoteRoundTrip(t *testing.T) {
	in := "alpha \"beta\"\n''' not quite\n"
	q := Quote(in)
	m, err := Decode("prompt = " + q + "\n")
	if err != nil {
		t.Fatal(err, q)
	}
	got, _ := String(m, "prompt")
	if got != in {
		t.Fatalf("got %q want %q (quoted %s)", got, in, q)
	}
}
