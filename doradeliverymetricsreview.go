package doradeliverymetricsreview

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"
)

// MaxInputBytes is the largest CSV input accepted, in bytes.
const MaxInputBytes = 10 << 20

// MaxRows is the largest number of data rows accepted.
const MaxRows = 100000

// MaxWindowDays is the largest value accepted for the --window flag.
const MaxWindowDays = 3650

const maxRowFindings = 100
const minSample = 20
const trendWindowDays = 30
const leadThresholdHours = 168.0
const failureThresholdPct = 15.0
const recoveryThresholdHours = 24.0
const dateLayout = "2006-01-02"

const ruleLead = "SK063-R01"
const ruleFrequency = "SK063-R02"
const ruleFailure = "SK063-R03"
const ruleRecovery = "SK063-R04"
const ruleSample = "SK063-R05"
const ruleDates = "SK063-R06"
const ruleTrend = "SK063-R07"

// Error is the typed error returned by this library. Code is a stable
// machine-readable identifier; Message is a short description that never
// carries more than 200 characters.
type Error struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	return "doradeliverymetricsreview: " + e.Code + ": " + e.Message
}

func newErr(code, format string, args ...any) *Error {
	msg := fmt.Sprintf(format, args...)
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return &Error{Code: code, Message: msg}
}

// Deploy is one row of the input CSV.
type Deploy struct {
	Line        int
	CommitAt    time.Time
	DeployAt    time.Time
	Failed      bool
	RestoredAt  time.Time
	HasRestored bool
}

// Metrics holds the computed DORA measures.
type Metrics struct {
	Deploys              int     `json:"deploys"`
	Failures             int     `json:"failures"`
	LeadTimeSamples      int     `json:"lead_time_samples"`
	LeadTimeMedianHours  float64 `json:"lead_time_median_hours"`
	LeadTimeP85Hours     float64 `json:"lead_time_p85_hours"`
	DeploysPerWeek       float64 `json:"deploys_per_week"`
	ChangeFailureRatePct float64 `json:"change_failure_rate_percent"`
	RecoverySamples      int     `json:"recovery_samples"`
	RecoveryMedianHours  float64 `json:"recovery_median_hours"`
	RecoveryP85Hours     float64 `json:"recovery_p85_hours"`
}

// Bands holds the DORA performance band of each metric.
type Bands struct {
	LeadTime          string `json:"lead_time"`
	DeployFrequency   string `json:"deploy_frequency"`
	ChangeFailureRate string `json:"change_failure_rate"`
	Recovery          string `json:"recovery"`
}

// TrendWindow summarises one 30-day window.
type TrendWindow struct {
	Start                string  `json:"start"`
	End                  string  `json:"end"`
	Deploys              int     `json:"deploys"`
	LeadTimeMedianHours  float64 `json:"lead_time_median_hours"`
	ChangeFailureRatePct float64 `json:"change_failure_rate_percent"`
}

// Finding is one rule alert.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Line     int    `json:"line,omitempty"`
	Message  string `json:"message"`
}

// Report is the full result of Analyze.
type Report struct {
	WindowDays int           `json:"window_days"`
	Metrics    Metrics       `json:"metrics"`
	Band       string        `json:"band"`
	Bands      Bands         `json:"bands"`
	Trend      []TrendWindow `json:"trend"`
	Findings   []Finding     `json:"findings"`
	Actions    []string      `json:"actions"`
	Notes      []string      `json:"notes"`
}

// Rule describes one rule id.
type Rule struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Rules lists every rule in stable order.
func Rules() []Rule {
	return []Rule{
		{ID: ruleLead, Title: "Lead time above threshold", Description: "Median lead time is above 168 hours (7 days)."},
		{ID: ruleFrequency, Title: "Weekly or lower deploy frequency", Description: "One deploy per week or fewer."},
		{ID: ruleFailure, Title: "Change failure rate above 15 percent", Description: "More than 15 percent of deploys are marked failed."},
		{ID: ruleRecovery, Title: "Recovery longer than one day", Description: "Median recovery time is above 24 hours."},
		{ID: ruleSample, Title: "Small sample", Description: "Fewer than 20 deploys; every metric is unreliable."},
		{ID: ruleDates, Title: "Inconsistent dates", Description: "deploy_at is before commit_at, or restored_at is before deploy_at."},
		{ID: ruleTrend, Title: "Worsening trend", Description: "Lead time or change failure rate got worse in each of the last three 30-day windows."},
	}
}

// Parse reads the deploys CSV. Required columns: commit_at, deploy_at, failed,
// restored_at. Timestamps are RFC 3339 or YYYY-MM-DD[ HH:MM:SS]. Input is
// capped at MaxInputBytes and MaxRows rows.
func Parse(r io.Reader) ([]Deploy, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return nil, newErr("read_error", "cannot read input")
	}
	if len(data) > MaxInputBytes {
		return nil, newErr("input_too_large", "input exceeds %d bytes", MaxInputBytes)
	}
	cr := csv.NewReader(bytes.NewReader(data))
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, newErr("empty_input", "input has no header row")
	}
	if err != nil {
		return nil, newErr("invalid_csv", "cannot parse the header row")
	}
	cols := map[string]int{}
	for i, h := range header {
		name := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		if _, seen := cols[name]; !seen {
			cols[name] = i
		}
	}
	need := []string{"commit_at", "deploy_at", "failed", "restored_at"}
	pos := make([]int, len(need))
	for i, n := range need {
		p, ok := cols[n]
		if !ok {
			return nil, newErr("missing_column", "missing required column %s", n)
		}
		pos[i] = p
	}
	var out []Deploy
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			line := 0
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				line = pe.Line
			}
			return nil, newErr("invalid_csv", "malformed CSV near line %d", line)
		}
		if len(out) >= MaxRows {
			return nil, newErr("too_many_rows", "more than %d data rows", MaxRows)
		}
		line, _ := cr.FieldPos(0)
		d, err := parseRow(rec, pos, line)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if len(out) == 0 {
		return nil, newErr("no_rows", "input has no data rows")
	}
	return out, nil
}

func parseRow(rec []string, pos []int, line int) (Deploy, error) {
	d := Deploy{Line: line}
	for _, p := range pos {
		if p >= len(rec) {
			return d, newErr("invalid_row", "line %d has too few fields", line)
		}
	}
	var err error
	if d.CommitAt, err = parseTime(rec[pos[0]]); err != nil {
		return d, newErr("invalid_time", "line %d: commit_at is not a valid timestamp", line)
	}
	if d.DeployAt, err = parseTime(rec[pos[1]]); err != nil {
		return d, newErr("invalid_time", "line %d: deploy_at is not a valid timestamp", line)
	}
	if d.Failed, err = parseBool(rec[pos[2]]); err != nil {
		return d, newErr("invalid_failed", "line %d: failed must be true or false", line)
	}
	if s := strings.TrimSpace(rec[pos[3]]); s != "" {
		if d.RestoredAt, err = parseTime(s); err != nil {
			return d, newErr("invalid_time", "line %d: restored_at is not a valid timestamp", line)
		}
		d.HasRestored = true
	}
	return d, nil
}

var timeLayouts = []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", dateLayout}

func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, errors.New("invalid timestamp")
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "false", "0", "no", "n":
		return false, nil
	case "true", "1", "yes", "y":
		return true, nil
	}
	return false, errors.New("invalid boolean")
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// median is the middle value, or the mean of the two middle values.
func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// p85 is the nearest-rank 85th percentile.
func p85(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	rank := (85*len(s) + 99) / 100
	return s[rank-1]
}

func filterWindow(ds []Deploy, windowDays int) []Deploy {
	if windowDays <= 0 {
		return ds
	}
	var latest time.Time
	for _, d := range ds {
		if d.DeployAt.After(latest) {
			latest = d.DeployAt
		}
	}
	cutoff := latest.AddDate(0, 0, -windowDays)
	out := make([]Deploy, 0, len(ds))
	for _, d := range ds {
		if d.DeployAt.After(cutoff) {
			out = append(out, d)
		}
	}
	return out
}

// Analyze computes metrics, bands, trend and findings. When windowDays is
// positive only deploys in the last windowDays days before the newest deploy
// are used. It reads no clock, so the result depends on the data alone.
func Analyze(deploys []Deploy, windowDays int) Report {
	kept := filterWindow(deploys, windowDays)
	n := len(kept)
	findings := []Finding{}
	var leads, recs []float64
	var first, last time.Time
	failures, badRows := 0, 0
	for i, d := range kept {
		if i == 0 || d.DeployAt.Before(first) {
			first = d.DeployAt
		}
		if i == 0 || d.DeployAt.After(last) {
			last = d.DeployAt
		}
		bad := ""
		if d.DeployAt.Before(d.CommitAt) {
			bad = "deploy_at is earlier than commit_at"
		} else {
			leads = append(leads, d.DeployAt.Sub(d.CommitAt).Hours())
		}
		if d.Failed {
			failures++
			if d.HasRestored {
				if d.RestoredAt.Before(d.DeployAt) {
					if bad == "" {
						bad = "restored_at is earlier than deploy_at"
					}
				} else {
					recs = append(recs, d.RestoredAt.Sub(d.DeployAt).Hours())
				}
			}
		}
		if bad != "" {
			badRows++
			if badRows <= maxRowFindings {
				findings = append(findings, Finding{Rule: ruleDates, Severity: "error", Line: d.Line, Message: bad})
			}
		}
	}
	if badRows > maxRowFindings {
		findings = append(findings, Finding{Rule: ruleDates, Severity: "error", Message: fmt.Sprintf("%d more rows with inconsistent dates are not listed", badRows-maxRowFindings)})
	}
	// The divisor is the observed span (at most the window), counted as n-1
	// intervals, so a short series under a large window is not undercounted.
	days := last.Sub(first).Hours() / 24
	if windowDays > 0 && days > float64(windowDays) {
		days = float64(windowDays)
	}
	if days < 1 {
		days = 1
	}
	perWeek := 0.0
	if n > 1 {
		perWeek = float64(n-1) * 7 / days
	}
	cfr := 0.0
	if n > 0 {
		cfr = float64(failures) * 100 / float64(n)
	}
	leadMed, recMed := median(leads), median(recs)
	m := Metrics{Deploys: n, Failures: failures, LeadTimeSamples: len(leads), RecoverySamples: len(recs)}
	m.LeadTimeMedianHours = round2(leadMed)
	m.LeadTimeP85Hours = round2(p85(leads))
	m.DeploysPerWeek = round2(perWeek)
	m.ChangeFailureRatePct = round2(cfr)
	m.RecoveryMedianHours = round2(recMed)
	m.RecoveryP85Hours = round2(p85(recs))

	if len(leads) > 0 && leadMed > leadThresholdHours {
		findings = append(findings, Finding{Rule: ruleLead, Severity: "warning", Message: fmt.Sprintf("median lead time is %.2f h, above %.0f h", leadMed, leadThresholdHours)})
	}
	if n > 0 && perWeek <= 1 {
		findings = append(findings, Finding{Rule: ruleFrequency, Severity: "warning", Message: fmt.Sprintf("deploy frequency is %.2f per week, weekly or less", perWeek)})
	}
	if n > 0 && cfr > failureThresholdPct {
		findings = append(findings, Finding{Rule: ruleFailure, Severity: "warning", Message: fmt.Sprintf("change failure rate is %.2f %%, above 15 %%", cfr)})
	}
	if len(recs) > 0 && recMed > recoveryThresholdHours {
		findings = append(findings, Finding{Rule: ruleRecovery, Severity: "warning", Message: fmt.Sprintf("median recovery time is %.2f h, above 24 h", recMed)})
	}
	if n < minSample {
		findings = append(findings, Finding{Rule: ruleSample, Severity: "warning", Message: fmt.Sprintf("only %d deploys in the sample; fewer than %d makes every metric unreliable", n, minSample)})
	}
	trend, reason := trendOf(kept, last)
	if reason != "" {
		findings = append(findings, Finding{Rule: ruleTrend, Severity: "warning", Message: reason + " got worse in each of the last three 30-day windows"})
	}
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Rule != findings[j].Rule {
			return findings[i].Rule < findings[j].Rule
		}
		return findings[i].Line < findings[j].Line
	})

	b := Bands{
		LeadTime:          bandLead(len(leads), leadMed),
		DeployFrequency:   bandFrequency(n, perWeek),
		ChangeFailureRate: bandFailure(n, cfr),
		Recovery:          bandRecovery(len(recs), recMed),
	}
	return Report{
		WindowDays: windowDays,
		Metrics:    m,
		Band:       overall(b),
		Bands:      b,
		Trend:      trend,
		Findings:   findings,
		Actions:    buildActions(findings),
		Notes: []string{
			"Metrics describe a team's delivery system, not individual people; do not use them to rank or evaluate individuals.",
			"Lead time and recovery use the median (mean of the two middle values for an even count) and the nearest-rank 85th percentile; frequency is deploys per week over the window or the observed span.",
		},
	}
}

func bandLead(samples int, h float64) string {
	switch {
	case samples == 0:
		return "unknown"
	case h < 24:
		return "elite"
	case h <= 168:
		return "high"
	case h <= 720:
		return "medium"
	}
	return "low"
}

func bandFrequency(n int, perWeek float64) string {
	switch {
	case n == 0:
		return "unknown"
	case perWeek >= 7:
		return "elite"
	case perWeek >= 1:
		return "high"
	case perWeek >= 7.0/30:
		return "medium"
	}
	return "low"
}

func bandFailure(n int, pct float64) string {
	switch {
	case n == 0:
		return "unknown"
	case pct <= 5:
		return "elite"
	case pct <= 10:
		return "high"
	case pct <= 15:
		return "medium"
	}
	return "low"
}

func bandRecovery(samples int, h float64) string {
	switch {
	case samples == 0:
		return "unknown"
	case h < 1:
		return "elite"
	case h < 24:
		return "high"
	case h <= 168:
		return "medium"
	}
	return "low"
}

func overall(b Bands) string {
	rank := map[string]int{"low": 0, "medium": 1, "high": 2, "elite": 3}
	names := []string{"low", "medium", "high", "elite"}
	worst := -1
	for _, v := range []string{b.LeadTime, b.DeployFrequency, b.ChangeFailureRate, b.Recovery} {
		r, ok := rank[v]
		if ok && (worst == -1 || r < worst) {
			worst = r
		}
	}
	if worst == -1 {
		return "unknown"
	}
	return names[worst]
}

// trendOf buckets deploys into the last three 30-day windows ending at the
// newest deploy. The second result names the worsening metrics, or is empty.
func trendOf(kept []Deploy, last time.Time) ([]TrendWindow, string) {
	type bucket struct {
		n     int
		fails int
		leads []float64
	}
	var buckets [3]bucket
	for _, d := range kept {
		k := int(last.Sub(d.DeployAt).Hours() / (24 * trendWindowDays))
		if k > 2 {
			continue
		}
		b := &buckets[k]
		b.n++
		if d.Failed {
			b.fails++
		}
		if !d.DeployAt.Before(d.CommitAt) {
			b.leads = append(b.leads, d.DeployAt.Sub(d.CommitAt).Hours())
		}
	}
	windows := []TrendWindow{}
	for k := 2; k >= 0; k-- {
		b := buckets[k]
		if b.n == 0 {
			continue
		}
		end := last.AddDate(0, 0, -trendWindowDays*k)
		start := end.AddDate(0, 0, -trendWindowDays)
		windows = append(windows, TrendWindow{
			Start:                start.Format(dateLayout),
			End:                  end.Format(dateLayout),
			Deploys:              b.n,
			LeadTimeMedianHours:  round2(median(b.leads)),
			ChangeFailureRatePct: round2(float64(b.fails) * 100 / float64(b.n)),
		})
	}
	if buckets[0].n == 0 || buckets[1].n == 0 || buckets[2].n == 0 {
		return windows, ""
	}
	var worse []string
	if len(buckets[0].leads) > 0 && len(buckets[1].leads) > 0 && len(buckets[2].leads) > 0 {
		l0, l1, l2 := median(buckets[0].leads), median(buckets[1].leads), median(buckets[2].leads)
		if l2 < l1 && l1 < l0 {
			worse = append(worse, "lead time")
		}
	}
	c0 := float64(buckets[0].fails) / float64(buckets[0].n)
	c1 := float64(buckets[1].fails) / float64(buckets[1].n)
	c2 := float64(buckets[2].fails) / float64(buckets[2].n)
	if c2 < c1 && c1 < c0 {
		worse = append(worse, "change failure rate")
	}
	return windows, strings.Join(worse, " and ")
}

var actionByRule = map[string]string{
	ruleDates:     "Fix the timestamps flagged by SK063-R06 at the source before trusting any metric.",
	ruleSample:    "Collect more deploys (at least 20) or widen the window before drawing conclusions.",
	ruleFailure:   "Reduce the change failure rate: smaller batches, automated tests on the failing paths and a rollback drill.",
	ruleRecovery:  "Shorten recovery: add alerting, a documented rollback and an on-call runbook.",
	ruleLead:      "Cut lead time: shrink pull requests and remove review and pipeline wait states.",
	ruleFrequency: "Raise deploy frequency: release smaller changes more often, behind feature flags.",
	ruleTrend:     "Investigate the worsening trend: compare the last three 30-day windows and look for what changed.",
}

var actionOrder = []string{ruleDates, ruleSample, ruleFailure, ruleRecovery, ruleLead, ruleFrequency, ruleTrend}

func buildActions(findings []Finding) []string {
	present := map[string]bool{}
	for _, f := range findings {
		present[f.Rule] = true
	}
	out := []string{}
	for _, id := range actionOrder {
		if present[id] && len(out) < 3 {
			out = append(out, actionByRule[id])
		}
	}
	if len(out) == 0 {
		out = append(out, "No action required; re-run after the next period.")
	}
	return out
}
