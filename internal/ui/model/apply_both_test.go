package model

import (
	"context"
	"testing"

	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/common"
	"github.com/charmbracelet/crush/internal/ui/dialog"
	"github.com/charmbracelet/crush/internal/workspace"
	"github.com/stretchr/testify/require"
)

// applyBothWorkspace records which slots a select-both pick saves.
type applyBothWorkspace struct {
	workspace.Workspace
	calls []string
}

func (w *applyBothWorkspace) SetSessionModel(_ context.Context, sessionID string, _ config.SelectedModel) error {
	w.calls = append(w.calls, "pin:"+sessionID)
	return nil
}

func (w *applyBothWorkspace) UpdatePreferredModel(_ config.Scope, t config.SelectedModelType, _ config.SelectedModel) error {
	w.calls = append(w.calls, "default:"+string(t))
	return nil
}

func TestApplyBothOtherSlot(t *testing.T) {
	t.Parallel()
	sel := config.SelectedModel{Provider: "p", Model: "m"}

	ws := &applyBothWorkspace{}
	m := &UI{com: &common.Common{Workspace: ws}, session: &session.Session{ID: "s1"}}
	require.NoError(t, m.applyBothOtherSlot(dialog.ActionSelectModel{Model: sel, ModelType: config.SelectedModelTypeLarge, ApplyBoth: true}, false))
	require.Equal(t, []string{"default:small"}, ws.calls, "a large pick also sets the small model")

	ws = &applyBothWorkspace{}
	m.com.Workspace = ws
	require.NoError(t, m.applyBothOtherSlot(dialog.ActionSelectModel{Model: sel, ModelType: config.SelectedModelTypeSmall, ApplyBoth: true}, false))
	require.Equal(t, []string{"pin:s1", "default:large"}, ws.calls, "a small pick also sets the large model and the session")

	ws = &applyBothWorkspace{}
	m.com.Workspace = ws
	require.NoError(t, m.applyBothOtherSlot(dialog.ActionSelectModel{Model: sel, ModelType: config.SelectedModelTypeSmall, ApplyBoth: true}, true))
	require.Equal(t, []string{"default:large"}, ws.calls, "onboarding has no session to switch")
}
