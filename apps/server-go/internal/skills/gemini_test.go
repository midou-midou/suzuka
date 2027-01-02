package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestSkill(t *testing.T, dir, name, desc string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nname: " + name + "\ndescription: " + desc + "\n---\n# " + name + "\n"
	if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanGeminiSkillLocationsAndPriority(t *testing.T) {
	home := t.TempDir()
	writeTestSkill(t, filepath.Join(home, ".gemini", "antigravity-cli", "builtin", "skills"), "run-workflow", "builtin")
	writeTestSkill(t, filepath.Join(home, ".gemini", "antigravity-cli", "builtin", "skills"), "shared", "from-builtin")
	writeTestSkill(t, filepath.Join(home, ".gemini", "config", "plugins", "figma", "skills"), "figma-use", "plugin")
	writeTestSkill(t, filepath.Join(home, ".gemini", "config", "plugins", "figma", "skills-figquery"), "should-ignore", "duplicate-dir")
	writeTestSkill(t, filepath.Join(home, ".gemini", "config", "skills"), "paseo", "config-skill")
	writeTestSkill(t, filepath.Join(home, ".gemini", "config", "skills"), "shared", "from-config")
	writeTestSkill(t, filepath.Join(home, ".gemini", "skills"), "cli-skill", "standard")
	writeTestSkill(t, filepath.Join(home, ".gemini", "skills"), "shared", "from-standard")

	got := scanGemini(home)
	byName := map[string]string{}
	for _, sk := range got {
		name, _ := sk.Val("name").(string)
		desc, _ := sk.Val("description").(string)
		src, _ := sk.Val("source").(string)
		if src != "gemini" {
			t.Fatalf("skill %s source = %q, want gemini", name, src)
		}
		byName[name] = desc
	}
	if byName["run-workflow"] != "builtin" || byName["figma-use"] != "plugin" || byName["paseo"] != "config-skill" || byName["cli-skill"] != "standard" {
		t.Fatalf("unexpected gemini skills: %#v", byName)
	}
	if _, exists := byName["should-ignore"]; exists {
		t.Fatalf("unexpected non-skills plugin subfolder scanned: %#v", byName)
	}
	if byName["shared"] != "from-standard" {
		t.Fatalf("shared skill desc = %q, want from-standard", byName["shared"])
	}
}
