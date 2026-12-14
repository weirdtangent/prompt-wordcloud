package main

import (
	"encoding/json"
	"testing"
)

func TestPromptTextSkipsNonHuman(t *testing.T) {
	cases := map[string]bool{
		`{"type":"user","timestamp":"2026-05-01","entrypoint":"cli","turnOrigin":"peer","message":{"content":"Another Claude session sent a message:\n<cross-session-message>block it</cross-session-message>"}}`: false,
		`{"type":"user","timestamp":"2026-05-01","entrypoint":"cli","turnOrigin":"task_notification","message":{"content":"block the merge"}}`:                                                                    false,
		`{"type":"user","timestamp":"2026-05-01","entrypoint":"cli","origin":{"kind":"human"},"message":{"content":"Another Claude session sent a message: x"}}`:                                                  false,
		`{"type":"user","timestamp":"2026-05-01","entrypoint":"cli","message":{"content":"fix the alert"}}`:                                                                                                       true,
		`{"type":"user","timestamp":"2026-05-01","entrypoint":"cli","turnOrigin":"human","message":{"content":"fix the alert"}}`:                                                                                  true,
		`{"type":"user","timestamp":"2026-05-01","entrypoint":"cli","origin":{"kind":"human"},"promptSource":"typed","message":{"content":"fix the alert"}}`:                                                      true,
	}
	for raw, want := range cases {
		var e entry
		if err := json.Unmarshal([]byte(raw), &e); err != nil {
			t.Fatal(err)
		}
		if got := promptText(e, "2026") != ""; got != want {
			t.Errorf("kept=%v, want %v: %s", got, want, raw)
		}
	}
}
