package drift

import (
	"bytes"
	"strings"
	"testing"
)

// This edition offers no shell hooks: no command prints one, no text names one.
func TestNoShellHooks(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"--help"})
	defer rootCmd.SetArgs(nil)
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, c := range rootCmd.Commands() {
		out.WriteString(c.Name() + c.Short + c.Long + "\n")
	}
	for _, word := range []string{"shell", "completion", "zsh", "bashrc", "idle", "—", "–"} {
		if strings.Contains(out.String(), word) {
			t.Errorf("the help says %q:\n%s", word, out.String())
		}
	}
}
