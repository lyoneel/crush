package model

import (
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/ui/dialog"
)

// applyBothOtherSlot saves a select-both pick for the slot the dialog was
// not open on: the small model after a large pick, or the large model
// (and the current session's model) after a small pick.
func (m *UI) applyBothOtherSlot(msg dialog.ActionSelectModel, isOnboarding bool) error {
	if msg.ModelType == config.SelectedModelTypeLarge {
		return m.com.Workspace.UpdatePreferredModel(config.ScopeGlobal, config.SelectedModelTypeSmall, msg.Model)
	}
	sessionID := ""
	if !isOnboarding {
		sessionID = m.currentSessionID()
	}
	return saveModelPick(m.com.Workspace, sessionID, config.SelectedModelTypeLarge, msg.Model)
}
