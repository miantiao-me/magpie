package agent

import "path/filepath"

var noticeAda = newNotice("Run {command} once to use magpie models in new Ada sessions.").say("command", "ada login magpie")

// AdaDir is where Ada keeps its personal and per-project settings.
func AdaDir() string {
	_, cfg := homes()
	return filepath.Join(cfg, "ada")
}

// Ada's built-in magpie provider gets the gateway address and key from
// `ada login magpie` and the models from /v1/models (miantiao-me/ada,
// docs/providers.md). Only the personal default belongs in config.json.
func ada(cfg string) *Agent {
	dir := filepath.Join(cfg, "ada")
	path := filepath.Join(dir, "config.json")
	get, set := jsonGet(path, "model"), jsonSet(path, "model")
	return &Agent{
		ID: "ada", Name: "Ada", Icon: "ada", Bin: "ada",
		Dir: dir, Path: path, synced: []string{"AGENTS.md", "skills/"},
		UA: []string{"ada/"}, Spelled: prefixed, NoNames: true,
		Fields: []Field{{
			Key: "model", Label: "model", Get: get, Set: set, Back: set,
			Options: func(cur map[string]string) []Option {
				return withVia(ownOptions("", cur["model"]), "ada", magpieID+"/")
			},
		}},
		Notice: func() string {
			if prefixed(get()) {
				return noticeAda
			}
			return ""
		},
	}
}
