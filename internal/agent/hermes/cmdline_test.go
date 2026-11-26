package hermes

import (
	"strings"
	"testing"
)

func TestChatArgsMatchAdapterSpec(t *testing.T) {
	args := ChatArgs(ChatSpec{
		Bin:       "/opt/venv/bin/hermes",
		UsageFile: "/t/turn1.usage.json",
		QueryFile: "/t/turn1.prompt.txt",
		Model:     "z-ai/glm-5.3-flash",
		Provider:  "openrouter",
		Workspace: "/t/ws",
		MaxTurns:  40,
		Toolsets:  []string{"file"},
		Resume:    "local-abc",
	})
	if err := ValidateArgs(args); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(args, " ")
	want := "/opt/venv/bin/hermes --usage-file /t/turn1.usage.json chat --query-file /t/turn1.prompt.txt --format stream-json --provider openrouter -m z-ai/glm-5.3-flash --yolo --ignore-rules --source tool --in /t/ws --max-turns 40 -t file --resume local-abc"
	if got != want {
		t.Fatalf("got %s", got)
	}
	for _, bad := range []string{"--run-budget", "--ignore-user-config", "-z", "--oneshot"} {
		if strings.Contains(got, bad) {
			t.Fatalf("contains %s", bad)
		}
	}
}

func TestFirstTurnOmitsResume(t *testing.T) {
	args := ChatArgs(ChatSpec{
		Bin: "hermes", UsageFile: "u", QueryFile: "q", Model: "m", Provider: "openrouter", Workspace: "w",
	})
	if err := ValidateArgs(args); err != nil {
		t.Fatal(err)
	}
	for _, a := range args {
		if a == "--resume" || a == "--run-budget" {
			t.Fatalf("unexpected %s in %v", a, args)
		}
	}
}
