package logout

import (
	"os"
	"testing"

	"github.com/charmbracelet/crush/internal/ui/common"
)

// TestMain runs the package with the fork's symbol style off, so upstream's
// keyhint tests see the canonical hint spellings they assert on.
func TestMain(m *testing.M) {
	common.SetSymbolHintsEnabled(false)
	os.Exit(m.Run())
}
