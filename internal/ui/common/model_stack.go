package common

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/crush/internal/usage"
	"github.com/charmbracelet/x/ansi"
)

// ModelInfoLine renders one model block for the fork's stacked model
// display: the model name with its effort or thinking state inline in
// braces and the provider in brackets, falling back to its own line when
// it does not fit. smallModel renders the icon in the subdued small model
// style. context, when set, adds the context and cost summary below.
func ModelInfoLine(t *styles.Styles, modelName, providerName, effortInfo string, context *ModelContextInfo, width int, smallModel bool) string {
	iconStyle := t.ModelInfo.Icon
	if smallModel {
		iconStyle = t.ModelInfo.SmallIcon
	}
	modelIcon := iconStyle.Render(styles.ModelIcon)
	modelName = t.ModelInfo.Name.Render(ansi.Truncate(modelName, max(0, width-lipgloss.Width(modelIcon)-1), "…"))

	modelLine := modelIcon + " " + modelName
	if effortInfo != "" {
		modelLine += " " + t.ModelInfo.Reasoning.UnsetPadding().Render("{"+effortInfo+"}")
	}

	providerPart := ""
	if providerName != "" {
		providerPart = t.ModelInfo.Provider.Render("[" + providerName + "]")
	}

	// Keep the provider on the model line when it fits; otherwise it
	// moves to its own line below.
	firstLine := modelLine
	providerFits := false
	if providerPart != "" {
		if withProvider := modelLine + " " + providerPart; lipgloss.Width(withProvider) <= width {
			firstLine = withProvider
			providerFits = true
		}
	}

	parts := []string{firstLine}
	if providerPart != "" && !providerFits {
		parts = append(parts, t.ModelInfo.ProviderFallback.Render(providerPart))
	}
	if context != nil {
		parts = append(parts, ModelContextSummary(t, *context))
	}
	return lipgloss.NewStyle().Width(width).Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

// ModelContextSummary renders the context and cost summary line in the
// model info style, indented to align with the model lines.
func ModelContextSummary(t *styles.Styles, info ModelContextInfo) string {
	formattedInfo := formatTokensAndCost(t, info.ContextUsed, info.ModelContext, info.Cost, info.EstimatedUsage)
	return lipgloss.NewStyle().PaddingLeft(2).Render(formattedInfo)
}

// HypercreditBalance renders the hypercredit balance line in the model
// info style.
func HypercreditBalance(t *styles.Styles, credits int) string {
	return t.ModelInfo.HypercreditIcon.Render(styles.HypercreditIcon) + " " +
		t.ModelInfo.HypercreditText.Render(fmt.Sprintf("%s Hypercredits", FormatCredits(credits)))
}

// UsageMeterLine renders one plan limit line in the model info style, the
// same way upstream's ModelInfo spells it out.
func UsageMeterLine(t *styles.Styles, meter usage.Meter) string {
	return t.ModelInfo.HypercreditIcon.Render(styles.HypercreditIcon) + " " +
		t.ModelInfo.HypercreditText.Render(meter.Summary())
}
