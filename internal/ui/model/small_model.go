package model

import (
	"cmp"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/ui/common"
	"github.com/charmbracelet/crush/internal/workspace"
)

// selectedSmallModel returns the small model as it runs, from the live
// config: the persisted selection after any selection hooks (so a forced
// effort shows as sent). Unlike the large model it needs no agent probe.
func (m *UI) selectedSmallModel() *workspace.AgentModel {
	cfg := m.com.Config()
	if cfg == nil {
		return nil
	}
	sel, ok := cfg.Models[config.SelectedModelTypeSmall]
	if !ok {
		return nil
	}
	sel = cfg.EffectiveSelection(config.SelectedModelTypeSmall, sel)
	catwalkModel := cfg.GetModel(sel.Provider, sel.Model)
	if catwalkModel == nil {
		return nil
	}
	return &workspace.AgentModel{CatwalkCfg: *catwalkModel, ModelCfg: sel}
}

// modelInfoLine renders one model block in the shared format. usage
// controls the context and cost summary, which only applies to the model
// the session usage is tracked against.
func (m *UI) modelInfoLine(width int, model *workspace.AgentModel, usage, smallModel bool) string {
	effortInfo := ""
	providerName := ""

	// Layout measures the model info too, so it must not depend on a
	// loaded config.
	if cfg := m.com.Config(); cfg != nil && cfg.Providers != nil {
		if providerConfig, ok := cfg.Providers.Get(model.ModelCfg.Provider); ok {
			providerName = providerConfig.Name

			// Only show the effort inline if the model can reason.
			if model.CatwalkCfg.CanReason() {
				if len(model.CatwalkCfg.Reasoning.EffortLevels) == 0 {
					if model.ModelCfg.Think {
						effortInfo = "Thinking On"
					} else {
						effortInfo = "Thinking Off"
					}
				} else {
					effortInfo = common.FormatReasoningEffort(cmp.Or(model.ModelCfg.ReasoningEffort, model.CatwalkCfg.Reasoning.DefaultEffortLevel))
				}
			}
		}
	}

	var modelContext *common.ModelContextInfo
	if usage && m.session != nil {
		modelContext = m.sessionContextInfo(model)
	}
	return common.ModelInfoLine(m.com.Styles, model.CatwalkCfg.Name, providerName, effortInfo, modelContext, width, smallModel)
}

func (m *UI) sessionContextInfo(model *workspace.AgentModel) *common.ModelContextInfo {
	return &common.ModelContextInfo{
		ContextUsed:    m.session.CompletionTokens + m.session.PromptTokens,
		Cost:           m.session.Cost,
		ModelContext:   model.CatwalkCfg.ContextWindow,
		EstimatedUsage: m.session.EstimatedUsage,
	}
}

// modelInfoStack renders the main model with its inline effort and
// context usage/cost, the small model in the same format on the line
// below, with the credits balance and plan limits above both. With the sidebar
// layout the context and cost summary moves below the small model; the
// other layouts keep it attached to the main model line.
func (m *UI) modelInfoStack(width int, sidebarLayout bool) string {
	large := m.selectedLargeModel()
	small := m.selectedSmallModel()

	var blocks []string
	// The balance and plan limits lead the stack, right below the folder
	// line where the eye starts, in every layout.
	if large != nil {
		if quota := m.quotaLines(); len(quota) > 0 {
			blocks = append(blocks, quota[1:]...)
			blocks = append(blocks, "")
		}
		blocks = append(blocks, m.modelInfoLine(width, large, !sidebarLayout, false))
	}
	if small != nil {
		blocks = append(blocks, m.modelInfoLine(width, small, false, true))
	}
	if sidebarLayout && large != nil && m.session != nil {
		blocks = append(blocks, common.ModelContextSummary(m.com.Styles, *m.sessionContextInfo(large)))
	}
	return lipgloss.JoinVertical(lipgloss.Left, blocks...)
}

// quotaLines renders the credits balance and the plan limits of the model
// in use, each after a blank line, as upstream's ModelInfo does.
func (m *UI) quotaLines() []string {
	var lines []string
	if credits := m.visibleCredits(); credits != nil {
		lines = append(lines, "", common.HypercreditBalance(m.com.Styles, *credits))
	}
	for _, meter := range m.usageForCurrentModel() {
		lines = append(lines, "", common.UsageMeterLine(m.com.Styles, meter))
	}
	return lines
}
