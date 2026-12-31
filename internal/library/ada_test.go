package library

import (
	"fmt"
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
	if tg == nil || tg.Instructions != p || tg.Skills != filepath.Join(h, ".agents", "skills") {
		t.Fatalf("Ada's personal instructions and skills: %+v", tg)
	}
	if ProjectInstrFile("ada") != "AGENTS.md" || ProjectSkillsDir("ada") != ".agents/skills" {
		t.Errorf("Ada's project files: %q, %q", ProjectInstrFile("ada"), ProjectSkillsDir("ada"))
	}
	shared := "Run the tests."
	ok(t)(SaveInstructions(InstructionsChange{Shared: &shared, Agents: []string{"ada"}}))
	if got := read(t, p); !strings.Contains(got, "My notes") || !strings.Contains(got, shared) {
		t.Errorf("Ada's instructions: %q", got)
	}
}

func TestAdaSkills(t *testing.T) {
	h, proj := projectLib(t)
	holdCLI(t, h, "ada")
	ok(t)(SkillAgents("pdf", []string{"ada"}))
	ok(t)(ProjectSkill(proj, "docx", []string{"ada"}))
	if !ours(filepath.Join(h, ".agents/skills/pdf"), "pdf") || !ours(filepath.Join(proj, ".agents/skills/docx"), "docx") {
		t.Fatal("Ada's personal and project skills should be in .agents/skills")
	}
	gone(t, filepath.Join(h, ".config/ada/skills/pdf"))
	gone(t, filepath.Join(proj, ".ada/skills/docx"))

	write(t, filepath.Join(proj, ".ada/config.json"), `{"skills":{"shared_roots":false}}`)
	ok(t)(Sync())
	if !ours(filepath.Join(proj, ".ada/skills/docx"), "docx") || !ours(filepath.Join(h, ".agents/skills/pdf"), "pdf") {
		t.Fatal("only this project turned off shared roots")
	}
	gone(t, filepath.Join(proj, ".agents/skills/docx"))
	v, err := Read(nil)
	if err != nil || len(v.Projects) != 1 || v.Projects[0].SkillDirs["ada"] != ".ada/skills" {
		t.Fatalf("the project view didn't show Ada's private folder: %v", err)
	}

	write(t, filepath.Join(h, ".config/ada/projects.json"), fmt.Sprintf(`{%q:{"skills":{"shared_roots":true}}}`, proj))
	ok(t)(Sync())
	if !ours(filepath.Join(proj, ".agents/skills/docx"), "docx") {
		t.Error("the user's saved project setting takes precedence")
	}
	gone(t, filepath.Join(proj, ".ada/skills/docx"))
}

func TestAdaSkillsWithoutSharedRoots(t *testing.T) {
	h, proj := projectLib(t)
	holdCLI(t, h, "ada")
	dir := filepath.Join(h, ".config", "ada")
	write(t, filepath.Join(dir, "config.json"), `{"skills":{"shared_roots":false}}`)
	write(t, filepath.Join(proj, ".ada/config.json"), `{"skills":{"shared_roots":true}}`)
	ok(t)(SkillAgents("pdf", []string{"ada"}))
	ok(t)(ProjectSkill(proj, "docx", []string{"ada"}))
	if !ours(filepath.Join(dir, "skills/pdf"), "pdf") || !ours(filepath.Join(proj, ".ada/skills/docx"), "docx") {
		t.Error("the project can't turn shared roots back on for Ada")
	}
	gone(t, filepath.Join(h, ".agents/skills/pdf"))
	gone(t, filepath.Join(proj, ".agents/skills/docx"))

	write(t, filepath.Join(dir, "config.json"), `{}`)
	ok(t)(Sync())
	if !ours(filepath.Join(h, ".agents/skills/pdf"), "pdf") {
		t.Fatal("Ada didn't return to the shared folder")
	}
	gone(t, filepath.Join(dir, "skills/pdf"))
	ok(t)(SkillAgents("pdf", nil))
	gone(t, filepath.Join(h, ".agents/skills/pdf"))
}

func TestAdaKeepsEditedSkillWhenSharingResumes(t *testing.T) {
	h, _ := projectLib(t)
	holdCLI(t, h, "ada")
	dir := filepath.Join(h, ".config", "ada")
	write(t, filepath.Join(dir, "config.json"), `{"skills":{"shared_roots":false}}`)
	ok(t)(SetSkillHow("ada", HowCopy))
	ok(t)(SkillAgents("pdf", []string{"ada"}))
	write(t, filepath.Join(dir, "skills/pdf/notes.md"), "My edit")
	skill(t, filepath.Join(dir, "skills/mine"), "mine", "My own skill")
	write(t, filepath.Join(dir, "config.json"), `{}`)
	ok(t)(Sync())
	if got := read(t, filepath.Join(h, ".agents/skills/pdf/notes.md")); got != "My edit" {
		t.Errorf("Ada's edit: %q", got)
	}
	gone(t, filepath.Join(dir, "skills/pdf"))
	if !strings.Contains(read(t, filepath.Join(dir, "skills/mine/SKILL.md")), "My own skill") {
		t.Error("Ada's own skill should stay private")
	}
}
