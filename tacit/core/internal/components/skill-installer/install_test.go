package skillinstaller

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseAgents(t *testing.T) {
	ok := map[string][]string{
		"claude":        {"claude"},
		"codex":         {"codex"},
		"codex, claude": {"claude", "codex"},
		"claude,claude": {"claude"},
	}
	for spec, want := range ok {
		got, err := ParseAgents(spec)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("ParseAgents(%q) = %v, %v; want %v", spec, got, err, want)
		}
	}
	for _, spec := range []string{"", " , ", "cursor", "claude,cursor"} {
		if _, err := ParseAgents(spec); err == nil {
			t.Errorf("ParseAgents(%q) accepted", spec)
		}
	}
}

func TestInstall_WritesEachAgentsDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if _, err := Install("claude,codex"); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{".claude", ".agents"} {
		for _, skill := range []string{"tacit.knowledge", "tacit.memorize"} {
			if _, err := os.Stat(filepath.Join(home, dir, "skills", skill, "SKILL.md")); err != nil {
				t.Errorf("%s/%s not installed: %v", dir, skill, err)
			}
		}
	}
}

func TestInstall_OnlyTheChosenAgent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if _, err := Install("codex"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude")); !os.IsNotExist(err) {
		t.Errorf("claude directory written for a codex-only install: %v", err)
	}
}
