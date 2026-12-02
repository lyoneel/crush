package dialog

import (
	"os"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"github.com/charmbracelet/crush/internal/ui/common"
	"github.com/stretchr/testify/require"
)

// TestMain runs the package with the symbol style off, so upstream's
// dialog tests see the canonical hint spellings they assert on. The fork
// test below switches the style on for itself.
func TestMain(m *testing.M) {
	common.SetSymbolHintsEnabled(false)
	os.Exit(m.Run())
}

// TestShortHelpLineRendersSymbols pins the fork hook: dialog help lines
// render symbol keys while the style is on. It must not run in parallel,
// since the style is process wide.
func TestShortHelpLineRendersSymbols(t *testing.T) {
	common.SetSymbolHintsEnabled(true)
	defer common.SetSymbolHintsEnabled(false)

	h := help.New()
	bindings := []key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "confirm")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "exit")),
	}
	line := shortHelpLine(&h, bindings, 80)
	require.Contains(t, line, "⏎")
	require.Contains(t, line, "esc", "esc keeps its spelling")
	require.NotContains(t, line, "enter")
}
