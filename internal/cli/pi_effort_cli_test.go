package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/settings"
)

// Pi offers only off and high here. Saving low changes the file even
// though Pi still runs at high (#11945).
func TestPiEffortUnchanged(t *testing.T) {
	groupsHome(t)
	dir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", dir)
	if err := settings.Save(settings.Settings{ModelEfforts: map[string][]string{"a/m": {"none", "high"}}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"defaultProvider":"magpie","defaultModel":"a/m","defaultThinkingLevel":"high"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, repeat := range []bool{false, true} {
		out, err := runOut(t, "pi", "effort", "low")
		if err != nil {
			t.Fatal(err)
		}
		got, _ := edit.GetJSON(path, "defaultThinkingLevel")
		if got != "low" || !strings.Contains(out, "Pi thinking high") || strings.Contains(out, "(unchanged)") != repeat {
			t.Fatalf("repeat=%v: saved %q, printed %q", repeat, got, out)
		}
	}
}
