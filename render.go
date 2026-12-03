package doradeliverymetricsreview

import (
	"encoding/json"
	"fmt"
	"strings"
)

// TrendReport is the output of the trend command.
type TrendReport struct {
	Trend    []TrendWindow `json:"trend"`
	Findings []Finding     `json:"findings"`
}

// RenderJSON marshals v as indented JSON with a trailing newline. Struct field
// order and map key order are fixed, so the output is deterministic.
func RenderJSON(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func writeTrend(b *strings.Builder, trend []TrendWindow) {
	b.WriteString("## Trend\n\n")
	if len(trend) == 0 {
		b.WriteString("No deploys in range.\n\n")
		return
	}
	b.WriteString("| Window | Deploys | Lead time median | Change failure rate |\n|---|---|---|---|\n")
	for _, w := range trend {
		fmt.Fprintf(b, "| %s to %s | %d | %.2f h | %.2f %% |\n", w.Start, w.End, w.Deploys, w.LeadTimeMedianHours, w.ChangeFailureRatePct)
	}
	b.WriteString("\n")
}

func writeFindings(b *strings.Builder, fs []Finding) {
	b.WriteString("## Findings\n\n")
	if len(fs) == 0 {
		b.WriteString("No findings.\n")
		return
	}
	for _, f := range fs {
		at := ""
		if f.Line > 0 {
			at = fmt.Sprintf(" line %d", f.Line)
		}
		fmt.Fprintf(b, "- %s (%s)%s: %s\n", f.Rule, f.Severity, at, f.Message)
	}
}

// RenderMarkdown renders a Report as Markdown.
func RenderMarkdown(r Report) string {
	var b strings.Builder
	b.WriteString("# DORA delivery metrics\n\n")
	fmt.Fprintf(&b, "Overall band: **%s** (%d deploys)\n\n", r.Band, r.Metrics.Deploys)
	b.WriteString("| Metric | Value | Band |\n|---|---|---|\n")
	fmt.Fprintf(&b, "| Lead time, median | %.2f h | %s |\n", r.Metrics.LeadTimeMedianHours, r.Bands.LeadTime)
	fmt.Fprintf(&b, "| Lead time, p85 | %.2f h | |\n", r.Metrics.LeadTimeP85Hours)
	fmt.Fprintf(&b, "| Deploy frequency | %.2f per week | %s |\n", r.Metrics.DeploysPerWeek, r.Bands.DeployFrequency)
	fmt.Fprintf(&b, "| Change failure rate | %.2f %% | %s |\n", r.Metrics.ChangeFailureRatePct, r.Bands.ChangeFailureRate)
	fmt.Fprintf(&b, "| Recovery time, median | %.2f h | %s |\n", r.Metrics.RecoveryMedianHours, r.Bands.Recovery)
	fmt.Fprintf(&b, "| Recovery time, p85 | %.2f h | |\n\n", r.Metrics.RecoveryP85Hours)
	writeTrend(&b, r.Trend)
	writeFindings(&b, r.Findings)
	b.WriteString("\n## Actions\n\n")
	for i, a := range r.Actions {
		fmt.Fprintf(&b, "%d. %s\n", i+1, a)
	}
	b.WriteString("\n## Notes\n\n")
	for _, n := range r.Notes {
		fmt.Fprintf(&b, "- %s\n", n)
	}
	return b.String()
}

// RenderTrendMarkdown renders a TrendReport as Markdown.
func RenderTrendMarkdown(t TrendReport) string {
	var b strings.Builder
	b.WriteString("# DORA trend\n\n")
	writeTrend(&b, t.Trend)
	writeFindings(&b, t.Findings)
	return b.String()
}

// RenderRulesMarkdown renders the rule list as Markdown.
func RenderRulesMarkdown() string {
	var b strings.Builder
	b.WriteString("# Rules\n\n| Id | Title | Description |\n|---|---|---|\n")
	for _, r := range Rules() {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", r.ID, r.Title, r.Description)
	}
	return b.String()
}
