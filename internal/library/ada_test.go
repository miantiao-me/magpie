package library

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAdaLibrary(t *testing.T) {
	h := sandbox(t)
	holdCLI(t, h, "ada")
	dir := filepath.Join(h, ".config", "ada")
	p := filepath.Join(dir, "AGENTS.md")
	write(t, p, "My notes\n")
	tg := targetByID("ada")
	if tg == nil || tg.Instructions != p || tg.Skills != filepath.Join(dir, "skills") {
		t.Fatalf("Ada's personal instructions and skills: %+v", tg)
	}
	if !tg.readsSharedDir() {
		t.Error("Ada reads ~/.agents/skills by default")
	}
	write(t, filepath.Join(dir, "config.json"), `{"skills":{"shared_roots":false}}`)
	if targetByID("ada").readsSharedDir() {
		t.Error("Ada has shared skills turned off")
	}
	shared := "Run the tests."
	ok(t)(SaveInstructions(InstructionsChange{Shared: &shared, Agents: []string{"ada"}}))
	if got := read(t, p); !strings.Contains(got, "My notes") || !strings.Contains(got, shared) {
		t.Errorf("Ada's instructions: %q", got)
	}
	if ProjectInstrFile("ada") != "AGENTS.md" || ProjectSkillsDir("ada") != ".ada/skills" {
		t.Errorf("Ada's project files: %q, %q", ProjectInstrFile("ada"), ProjectSkillsDir("ada"))
	}
}
