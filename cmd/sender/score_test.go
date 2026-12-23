package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go_network/internal/music"
	"go_network/internal/packet"
)

func TestScoreRejectsOverflowBeforeSending(t *testing.T) {
	const longest = `{"note":"C4","duration":"1.","rest":"1."}`
	for _, tc := range []struct{ input, want string }{
		{`{"version":1,"bpm":256,"events":[{"rest":"4"}]}`, "BPM 256"},
		// 171 events of 384 ticks put the final start at tick 65664.
		{`{"version":1,"bpm":120,"events":[` + strings.Repeat(longest+",", 171) + `{"rest":"4"}]}`, "tick 65664"},
	} {
		path := filepath.Join(t.TempDir(), "score.json")
		if err := os.WriteFile(path, []byte(tc.input), 0600); err != nil {
			t.Fatal(err)
		}
		err := sendScore(path, func(music.Data, packet.Timing) error {
			t.Fatal("sent part of an invalid score")
			return nil
		})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("got %v, want %q", err, tc.want)
		}
	}
}
