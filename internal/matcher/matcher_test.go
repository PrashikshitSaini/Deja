package matcher

import (
	"strings"
	"testing"

	"github.com/PrashikshitSaini/Deja/internal/model"
)

func TestWordsToleratesQuotesAndPartialInput(t *testing.T) {
	got := Words(`git commit -m "hello world"`)
	want := []string{"git", "commit", "-m", "hello world"}
	if len(got) != len(want) {
		t.Fatalf("Words() = %#v, want %#v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("Words()[%d] = %q, want %q", index, got[index], want[index])
		}
	}

	partial := Words(`ffmpeg -i "unfinished`)
	if len(partial) != 3 || partial[2] != "unfinished" {
		t.Fatalf("partial Words() = %#v", partial)
	}

	empty := Words(`git commit -m "" --allow-empty`)
	if len(empty) != 5 || empty[3] != "" {
		t.Fatalf("empty argument Words() = %#v", empty)
	}
}

func TestFamilySupportsArbitraryCommandsAndWrappers(t *testing.T) {
	tests := map[string]string{
		"docker compose up -d":              "docker",
		"git status":                        "git",
		"kubectl get pods":                  "kubectl",
		"ffmpeg -i in.mov out.mp4":          "ffmpeg",
		"aws s3 ls":                         "aws",
		"cd ~/Projects":                     "cd",
		"ls -la":                            "ls",
		"sudo -u root git status":           "git",
		"env FOO=bar command docker ps":     "docker",
		"DEBUG=1 /opt/homebrew/bin/go test": "go",
	}
	for command, want := range tests {
		if got := Family(command); got != want {
			t.Errorf("Family(%q) = %q, want %q", command, got, want)
		}
	}
}

func TestRankOrdersByUsageBeyondTheOldCap(t *testing.T) {
	candidates := []model.Candidate{
		{Command: "ls", Family: "ls", Uses: 50},
		{Command: "ls -la", Family: "ls", Uses: 500},
		{Command: "ls -lh", Family: "ls", Uses: 120},
	}
	ranked := Rank(candidates, "ls", "", 6, 1_000)
	if len(ranked) != 3 || ranked[0].Uses != 500 || ranked[1].Uses != 120 || ranked[2].Uses != 50 {
		t.Fatalf("usage order = %v", []int{ranked[0].Uses, ranked[1].Uses, ranked[2].Uses})
	}
}

func TestRankPrefersStrongerMatchesOverUsage(t *testing.T) {
	candidates := []model.Candidate{
		{Command: "cd /p/app-openrouter/ui-redesign", Family: "cd", Uses: 242},
		{Command: "cd /p/SFAA/Ops", Family: "cd", Uses: 77},
		{Command: "cd /p/app-openrouter/tui", Family: "cd", Uses: 61},
		{Command: "cd /p/shop", Family: "cd", Uses: 500},
	}
	ranked := Rank(candidates, "cd Op", "", 6, 1_000)
	got := []string{}
	for _, candidate := range ranked {
		got = append(got, candidate.Command)
	}
	want := []string{"cd /p/SFAA/Ops", "cd /p/app-openrouter/ui-redesign", "cd /p/app-openrouter/tui", "cd /p/shop"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("order = %q, want %q", got, want)
	}
	// With only the family typed, usage alone still decides.
	if ranked := Rank(candidates, "cd", "", 6, 1_000); ranked[0].Command != "cd /p/shop" {
		t.Fatalf("family-only top = %q", ranked[0].Command)
	}
}

func TestRankPlacesTheAlreadyTypedCommandLast(t *testing.T) {
	candidates := []model.Candidate{
		{Command: "cd", Family: "cd", Uses: 190},
		{Command: "cd /work", Family: "cd", Uses: 242},
		{Command: "cd /ops", Family: "cd", Uses: 77},
	}
	ranked := Rank(candidates, "cd", "", 6, 1_000)
	if len(ranked) != 3 || ranked[0].Command != "cd /work" || ranked[1].Command != "cd /ops" || ranked[2].Command != "cd" {
		t.Fatalf("order = %v, %v, %v", ranked[0].Command, ranked[1].Command, ranked[2].Command)
	}
}

func TestRankPrefersCurrentDirectoryAndSuccessfulFrequentVariants(t *testing.T) {
	candidates := []model.Candidate{
		{Command: "git status", Family: "git", Uses: 3, LastRun: 900, Successes: 3, StatusCount: 3, CWDHits: 0},
		{Command: "git status --short", Family: "git", Uses: 10, LastRun: 900, Successes: 10, StatusCount: 10, CWDHits: 5},
		{Command: "git commit --amend", Family: "git", Uses: 20, LastRun: 900},
	}
	ranked := Rank(candidates, "git st", "/repo", 6, 1_000)
	if len(ranked) != 2 {
		t.Fatalf("Rank() returned %d candidates, want 2", len(ranked))
	}
	if ranked[0].Command != "git status --short" {
		t.Fatalf("first candidate = %q", ranked[0].Command)
	}
}
