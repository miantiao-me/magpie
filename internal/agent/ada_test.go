package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/testenv"
)

func TestAdaModel(t *testing.T) {
	home := syncHome(t)
	path := filepath.Join(home, ".config", "ada", "config.json")
	// Ada's own provider can serve the same model under the same name.
	writeFile(t, path, `{"model":"relay/glm-4.6","permission_mode":"ask","titles":false}`)
	a, err := Find("ada")
	if err != nil {
		t.Fatal(err)
	}
	if a.Path != path || !a.Detected() || a.Wired() {
		t.Fatalf("Ada with its own model: path %q, detected %v, wired %v", a.Path, a.Detected(), a.Wired())
	}
	const picked = "magpie/relay/glm-4.6"
	if !containsOption(a.Field("model").Options(a.Values()), picked) {
		t.Fatal("Ada's picker has no " + picked)
	}
	check := func(model string) {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		want := map[string]any{"model": model, "permission_mode": "ask", "titles": false}
		if err := json.Unmarshal(b, &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("want %v, got %s (%v)", want, b, err)
		}
	}
	if err := a.Pick("model", picked); err != nil {
		t.Fatal(err)
	}
	check(picked)
	if !a.Wired() || a.Notice == nil || !strings.Contains(a.Notice(), "ada login magpie") {
		t.Fatal("picking a gateway model should connect Ada and explain its one-time login")
	}
	if err := a.Disconnect(); err != nil {
		t.Fatal(err)
	}
	check("relay/glm-4.6")
}

func TestAdaWithoutDefault(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)
	noKeychain(t)
	cfg := filepath.Join(home, "config")
	t.Setenv("XDG_CONFIG_HOME", cfg)
	testenv.Program(t, filepath.Join(home, "ada"), "#!/bin/sh\nexit 1\n")
	writeFile(t, filepath.Join(home, "ada.exe"), "")
	t.Setenv("PATH", home+string(os.PathListSeparator)+os.Getenv("PATH"))
	a, err := Find("ada")
	if err != nil {
		t.Fatal(err)
	}
	if !a.Detected() || a.Path != filepath.Join(cfg, "ada", "config.json") {
		t.Fatalf("Ada on PATH: detected %v, config %q", a.Detected(), a.Path)
	}
	if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Chat: "http://127.0.0.1:1/v1", Models: []string{"one", "two"}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Connect(); err != nil {
		t.Fatal(err)
	}
	if v := a.Values()["model"]; v != "magpie/relay/one" {
		t.Fatalf("connected on %q", v)
	}
	if err := a.Pick("model", "magpie/relay/two"); err != nil {
		t.Fatal(err)
	}
	if v := a.Values()["model"]; v != "magpie/relay/two" {
		t.Fatalf("switched to %q", v)
	}
	if err := a.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(readFile(a.Path)); got != "{}" {
		t.Fatalf("disconnect left %s", got)
	}
}
