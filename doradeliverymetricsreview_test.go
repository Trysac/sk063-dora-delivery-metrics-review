package doradeliverymetricsreview_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	dora "github.com/Trysac/sk063-dora-delivery-metrics-review"
)

const header = "commit_at,deploy_at,failed,restored_at"

var base = time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

func line(day, leadH int, failed bool, recoverH int) string {
	deploy := base.AddDate(0, 0, day)
	commit := deploy.Add(-time.Duration(leadH) * time.Hour)
	s := commit.Format(time.RFC3339) + "," + deploy.Format(time.RFC3339) + "," + strconv.FormatBool(failed) + ","
	if failed {
		s += deploy.Add(time.Duration(recoverH) * time.Hour).Format(time.RFC3339)
	}
	return s
}

func build(rows ...string) string {
	return header + "\n" + strings.Join(rows, "\n") + "\n"
}

func series(n, step, lead, failEvery, recoverH int) string {
	rows := make([]string, 0, n)
	for i := 0; i < n; i++ {
		rows = append(rows, line(i*step, lead, failEvery > 0 && (i+1)%failEvery == 0, recoverH))
	}
	return build(rows...)
}

func phased(leads, fails [3]int) string {
	var rows []string
	for p := 0; p < 3; p++ {
		for i := 0; i < 10; i++ {
			rows = append(rows, line(p*35+i, leads[p], i < fails[p], 2))
		}
	}
	return build(rows...)
}

func analyze(t *testing.T, csv string, window int) dora.Report {
	t.Helper()
	ds, err := dora.Parse(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return dora.Analyze(ds, window)
}

func has(r dora.Report, id string) bool {
	for _, f := range r.Findings {
		if f.Rule == id {
			return true
		}
	}
	return false
}

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := dora.Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "deploys.csv")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestKnownMedians(t *testing.T) {
	odd := analyze(t, build(line(0, 10, false, 0), line(1, 20, false, 0), line(2, 30, false, 0), line(3, 40, false, 0), line(4, 50, false, 0)), 0)
	if odd.Metrics.LeadTimeMedianHours != 30 || odd.Metrics.LeadTimeP85Hours != 50 {
		t.Fatalf("odd metrics = %+v", odd.Metrics)
	}
	even := analyze(t, build(line(0, 10, false, 0), line(1, 20, false, 0), line(2, 30, false, 0), line(3, 40, false, 0)), 0)
	if even.Metrics.LeadTimeMedianHours != 25 || even.Metrics.LeadTimeP85Hours != 40 {
		t.Fatalf("even metrics = %+v", even.Metrics)
	}
	rec := analyze(t, build(line(0, 5, true, 2), line(1, 5, true, 4), line(2, 5, true, 6)), 0)
	if rec.Metrics.RecoveryMedianHours != 4 || rec.Metrics.RecoveryP85Hours != 6 || rec.Metrics.Failures != 3 || rec.Metrics.ChangeFailureRatePct != 100 {
		t.Fatalf("recovery metrics = %+v", rec.Metrics)
	}
	freq := analyze(t, series(15, 1, 5, 0, 0), 0)
	if freq.Metrics.DeploysPerWeek != 7 {
		t.Fatalf("frequency = %v, want 7", freq.Metrics.DeploysPerWeek)
	}
}

func TestEmptyAnalyze(t *testing.T) {
	r := dora.Analyze(nil, 0)
	if !has(r, "SK063-R05") || r.Band != "unknown" || len(r.Trend) != 0 {
		t.Fatalf("unexpected report %+v", r)
	}
	md := dora.RenderMarkdown(r)
	if !strings.Contains(md, "No deploys in range.") {
		t.Fatalf("markdown = %q", md)
	}
}

func TestRulesPositiveAndNegative(t *testing.T) {
	tests := []struct {
		name string
		rule string
		pos  string
		neg  string
	}{
		{name: "lead time", rule: "SK063-R01", pos: series(30, 1, 200, 0, 0), neg: series(30, 1, 5, 0, 0)},
		{name: "lead time boundary", rule: "SK063-R01", pos: series(30, 1, 169, 0, 0), neg: series(30, 1, 168, 0, 0)},
		{name: "frequency", rule: "SK063-R02", pos: series(30, 10, 5, 0, 0), neg: series(30, 1, 5, 0, 0)},
		{name: "failure rate", rule: "SK063-R03", pos: series(30, 1, 5, 5, 2), neg: series(30, 1, 5, 10, 2)},
		{name: "recovery", rule: "SK063-R04", pos: series(30, 1, 5, 10, 30), neg: series(30, 1, 5, 10, 2)},
		{name: "sample", rule: "SK063-R05", pos: series(10, 1, 5, 0, 0), neg: series(30, 1, 5, 0, 0)},
		{name: "deploy before commit", rule: "SK063-R06", pos: series(30, 1, -5, 0, 0), neg: series(30, 1, 5, 0, 0)},
		{name: "restore before deploy", rule: "SK063-R06", pos: series(30, 1, 5, 10, -3), neg: series(30, 1, 5, 10, 3)},
		{name: "trend lead time", rule: "SK063-R07", pos: phased([3]int{10, 20, 30}, [3]int{}), neg: phased([3]int{30, 20, 10}, [3]int{})},
		{name: "trend flat", rule: "SK063-R07", pos: phased([3]int{10, 20, 30}, [3]int{}), neg: phased([3]int{10, 10, 10}, [3]int{})},
		{name: "trend failures", rule: "SK063-R07", pos: phased([3]int{10, 10, 10}, [3]int{0, 1, 3}), neg: phased([3]int{10, 10, 10}, [3]int{3, 1, 0})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !has(analyze(t, tt.pos, 0), tt.rule) {
				t.Fatalf("%s expected on positive fixture", tt.rule)
			}
			if has(analyze(t, tt.neg, 0), tt.rule) {
				t.Fatalf("%s not expected on negative fixture", tt.rule)
			}
		})
	}
}

func TestHealthyHasNoFindings(t *testing.T) {
	r := analyze(t, series(30, 1, 5, 0, 0), 0)
	if len(r.Findings) != 0 || len(r.Actions) != 1 {
		t.Fatalf("findings = %+v actions = %v", r.Findings, r.Actions)
	}
	r7 := analyze(t, phased([3]int{10, 20, 30}, [3]int{}), 0)
	if len(r7.Findings) != 1 || len(r7.Trend) != 3 {
		t.Fatalf("trend report = %+v", r7)
	}
}

func TestManyDateFindingsAreCapped(t *testing.T) {
	r := analyze(t, series(120, 0, -1, 0, 0), 0)
	n := 0
	for _, f := range r.Findings {
		if f.Rule == "SK063-R06" {
			n++
		}
	}
	if n != 101 {
		t.Fatalf("R06 findings = %d, want 101", n)
	}
}

func TestBands(t *testing.T) {
	tests := []struct {
		name    string
		csv     string
		lead    string
		freq    string
		cfr     string
		rec     string
		overall string
	}{
		{name: "elite", csv: series(30, 1, 5, 0, 0), lead: "elite", freq: "elite", cfr: "elite", rec: "unknown", overall: "elite"},
		{name: "high", csv: series(30, 3, 48, 15, 0), lead: "high", freq: "high", cfr: "high", rec: "elite", overall: "high"},
		{name: "medium", csv: series(30, 10, 200, 7, 2), lead: "medium", freq: "medium", cfr: "medium", rec: "high", overall: "medium"},
		{name: "low", csv: series(30, 40, 800, 6, 30), lead: "low", freq: "low", cfr: "low", rec: "medium", overall: "low"},
		{name: "slow recovery", csv: series(30, 1, 5, 10, 200), lead: "elite", freq: "elite", cfr: "high", rec: "low", overall: "low"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := analyze(t, tt.csv, 0)
			b := r.Bands
			if b.LeadTime != tt.lead || b.DeployFrequency != tt.freq || b.ChangeFailureRate != tt.cfr || b.Recovery != tt.rec || r.Band != tt.overall {
				t.Fatalf("bands = %+v overall %s", b, r.Band)
			}
		})
	}
}

func TestWindow(t *testing.T) {
	csv := phased([3]int{10, 20, 30}, [3]int{})
	r := analyze(t, csv, 30)
	if r.Metrics.Deploys != 10 || has(r, "SK063-R07") || !has(r, "SK063-R05") {
		t.Fatalf("windowed report = %+v", r)
	}
}

func TestActionsCappedAtThree(t *testing.T) {
	r := analyze(t, series(10, 10, 300, 3, 30), 0)
	if len(r.Actions) != 3 {
		t.Fatalf("actions = %v", r.Actions)
	}
	if len(r.Notes) == 0 || !strings.Contains(r.Notes[0], "individual") {
		t.Fatalf("notes = %v", r.Notes)
	}
}

func TestRulesList(t *testing.T) {
	rs := dora.Rules()
	if len(rs) != 7 {
		t.Fatalf("rules = %d", len(rs))
	}
	for i, r := range rs {
		if want := fmt.Sprintf("SK063-R%02d", i+1); r.ID != want {
			t.Fatalf("rule %d = %s, want %s", i, r.ID, want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
		code string
	}{
		{name: "empty", in: "", code: "empty_input"},
		{name: "bad header", in: "a\"b\n", code: "invalid_csv"},
		{name: "missing columns", in: "a,b\n1,2\n", code: "missing_column"},
		{name: "header only", in: header + "\n", code: "no_rows"},
		{name: "bad row", in: header + "\nab\"c,1,2,3\n", code: "invalid_csv"},
		{name: "short row", in: header + "\n2024-01-01\n", code: "invalid_row"},
		{name: "bad commit", in: header + "\nnope,2024-01-01,false,\n", code: "invalid_time"},
		{name: "bad deploy", in: header + "\n2024-01-01,nope,false,\n", code: "invalid_time"},
		{name: "bad failed", in: header + "\n2024-01-01,2024-01-01,maybe,\n", code: "invalid_failed"},
		{name: "bad restored", in: header + "\n2024-01-01,2024-01-01,true,nope\n", code: "invalid_time"},
		{name: "too large", in: strings.Repeat("a", dora.MaxInputBytes+1), code: "input_too_large"},
		{name: "too many rows", in: header + "\n" + strings.Repeat("2024-01-01,2024-01-01,false,\n", dora.MaxRows+1), code: "too_many_rows"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := dora.Parse(strings.NewReader(tt.in))
			var de *dora.Error
			if !errors.As(err, &de) || de.Code != tt.code {
				t.Fatalf("err = %v, want code %s", err, tt.code)
			}
			if len(de.Message) > 200 || !strings.Contains(de.Error(), tt.code) {
				t.Fatalf("bad error text %q", de.Error())
			}
		})
	}
}

func TestParseReadError(t *testing.T) {
	_, err := dora.Parse(iotest.ErrReader(errors.New("boom")))
	var de *dora.Error
	if !errors.As(err, &de) || de.Code != "read_error" {
		t.Fatalf("err = %v", err)
	}
}

func TestParseFormats(t *testing.T) {
	csv := "\ufeffFailed, Restored_At,Deploy_At,Commit_At\n" +
		"yes,2024-01-02 10:00:00,2024-01-01T10:00:00,2024-01-01\n" +
		"1,,2024-01-03T00:00:00Z,2024-01-02T00:00:00+00:00\n" +
		"y,,2024-01-03T00:00:00Z,2024-01-02T00:00:00Z\n" +
		"no,,2024-01-03T00:00:00Z,2024-01-02T00:00:00Z\n" +
		"n,,2024-01-03T00:00:00Z,2024-01-02T00:00:00Z\n" +
		"0,,2024-01-03T00:00:00Z,2024-01-02T00:00:00Z\n" +
		"TRUE,,2024-01-03T00:00:00Z,2024-01-02T00:00:00Z\n" +
		",,2024-01-03T00:00:00Z,2024-01-02T00:00:00Z\n"
	ds, err := dora.Parse(strings.NewReader(csv))
	if err != nil || len(ds) != 8 {
		t.Fatalf("ds = %d err = %v", len(ds), err)
	}
	failed := 0
	for _, d := range ds {
		if d.Failed {
			failed++
		}
	}
	if failed != 4 || !ds[0].HasRestored || ds[1].HasRestored || ds[0].Line != 2 {
		t.Fatalf("failed = %d ds[0] = %+v", failed, ds[0])
	}
}

func TestFixtureKnown(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "known.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ds, err := dora.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	r := dora.Analyze(ds, 0)
	m := r.Metrics
	if m.LeadTimeMedianHours != 30 || m.LeadTimeP85Hours != 50 || m.Failures != 1 || m.RecoveryMedianHours != 2 || m.ChangeFailureRatePct != 20 || m.DeploysPerWeek != 3.65 {
		t.Fatalf("metrics = %+v", m)
	}
	if !has(r, "SK063-R03") || !has(r, "SK063-R05") || has(r, "SK063-R01") || has(r, "SK063-R06") {
		t.Fatalf("findings = %+v", r.Findings)
	}
}

func TestRunFixtures(t *testing.T) {
	code, out, _ := runCLI("compute", filepath.Join("testdata", "known.csv"), "--format", "md")
	if code != 1 || !strings.Contains(out, "SK063-R03") || !strings.Contains(out, "30.00 h") {
		t.Fatalf("known: code %d out %q", code, out)
	}
	code, out, _ = runCLI("compute", filepath.Join("testdata", "dates_inconsistent.csv"))
	if code != 1 || !strings.Contains(out, "SK063-R06") {
		t.Fatalf("dates: code %d out %q", code, out)
	}
	code, _, errOut := runCLI("compute", filepath.Join("testdata", "missing_columns.csv"))
	if code != 2 || !strings.Contains(errOut, "missing_column") {
		t.Fatalf("missing: code %d err %q", code, errOut)
	}
}

func TestRunComputeJSON(t *testing.T) {
	p := writeTemp(t, series(30, 1, 5, 0, 0))
	code, out, _ := runCLI("compute", p, "--format", "json")
	if code != 0 {
		t.Fatalf("code = %d out %s", code, out)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"metrics", "band", "trend", "findings"} {
		if _, ok := doc[k]; !ok {
			t.Fatalf("missing key %s", k)
		}
	}
	if !strings.Contains(out, "\"findings\": []") {
		t.Fatalf("findings should be an empty array: %s", out)
	}
	code, out, _ = runCLI("compute", p, "--format=md", "--window=90d")
	if code != 0 || !strings.Contains(out, "No findings.") || !strings.Contains(out, "# DORA delivery metrics") {
		t.Fatalf("md: code %d out %q", code, out)
	}
}

func TestRunFindingsExit1(t *testing.T) {
	p := writeTemp(t, series(10, 1, 5, 0, 0))
	code, out, _ := runCLI("compute", p, "--window", "30d")
	if code != 1 || !strings.Contains(out, "SK063-R05") {
		t.Fatalf("code %d out %s", code, out)
	}
}

func TestRunDeterministic(t *testing.T) {
	p := writeTemp(t, phased([3]int{10, 20, 30}, [3]int{0, 1, 3}))
	for _, format := range []string{"json", "md"} {
		_, a, _ := runCLI("compute", p, "--format", format)
		_, b, _ := runCLI("compute", p, "--format", format)
		if a != b || a == "" {
			t.Fatalf("%s output differs between runs", format)
		}
	}
}

func TestRunTrend(t *testing.T) {
	bad := writeTemp(t, phased([3]int{10, 20, 30}, [3]int{}))
	code, out, _ := runCLI("trend", bad)
	if code != 1 || !strings.Contains(out, "SK063-R07") {
		t.Fatalf("code %d out %s", code, out)
	}
	code, out, _ = runCLI("trend", bad, "--format", "md")
	if code != 1 || !strings.Contains(out, "# DORA trend") {
		t.Fatalf("md: code %d out %s", code, out)
	}
	good := writeTemp(t, phased([3]int{10, 10, 10}, [3]int{}))
	code, out, _ = runCLI("trend", good, "--format", "md")
	if code != 0 || !strings.Contains(out, "No findings.") {
		t.Fatalf("good: code %d out %s", code, out)
	}
}

func TestRunTrendWarnsSmallSample(t *testing.T) {
	p := writeTemp(t, series(10, 1, 5, 0, 0))
	code, out, _ := runCLI("trend", p)
	if code != 1 || !strings.Contains(out, "SK063-R05") {
		t.Fatalf("code %d out %s", code, out)
	}
	p = writeTemp(t, series(30, 1, -5, 0, 0))
	code, out, _ = runCLI("trend", p)
	if code != 1 || !strings.Contains(out, "SK063-R06") {
		t.Fatalf("dates: code %d out %s", code, out)
	}
}

func TestShortSeriesLargeWindow(t *testing.T) {
	r := analyze(t, series(11, 1, 5, 0, 0), 90)
	if r.Metrics.DeploysPerWeek != 7 || has(r, "SK063-R02") {
		t.Fatalf("report = %+v", r)
	}
}

func TestRunRulesEndToEnd(t *testing.T) {
	tests := []struct {
		rule string
		pos  string
		neg  string
	}{
		{"SK063-R01", series(30, 1, 200, 0, 0), series(30, 1, 5, 0, 0)},
		{"SK063-R02", series(30, 10, 5, 0, 0), series(30, 1, 5, 0, 0)},
		{"SK063-R04", series(30, 1, 5, 10, 30), series(30, 1, 5, 10, 2)},
	}
	for _, tt := range tests {
		code, out, _ := runCLI("compute", writeTemp(t, tt.pos))
		if code != 1 || !strings.Contains(out, tt.rule) {
			t.Fatalf("%s positive: code %d out %s", tt.rule, code, out)
		}
		code, out, _ = runCLI("compute", writeTemp(t, tt.neg))
		if strings.Contains(out, tt.rule) {
			t.Fatalf("%s negative: code %d out %s", tt.rule, code, out)
		}
	}
}

func TestLiteScript(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not available")
	}
	script := filepath.Join("skill", "dora-delivery-metrics-review", "scripts", "leadtime.sh")
	runSh := func(args ...string) (int, string) {
		out, err := exec.Command(sh, append([]string{script}, args...)...).Output()
		code := 0
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return code, string(out)
	}
	code, out := runSh(writeTemp(t, series(30, 1, 5, 0, 0)))
	if code != 0 || strings.Contains(out, "SK063-") {
		t.Fatalf("clean: code %d out %s", code, out)
	}
	code, out = runSh(writeTemp(t, series(30, 1, 200, 0, 0)))
	if code != 1 || !strings.Contains(out, ": SK063-R01 ") {
		t.Fatalf("R01: code %d out %s", code, out)
	}
	code, out = runSh(writeTemp(t, series(10, 1, 5, 0, 0)))
	if code != 1 || !strings.Contains(out, ": SK063-R05 ") {
		t.Fatalf("R05: code %d out %s", code, out)
	}
	code, out = runSh(writeTemp(t, series(30, 1, -5, 0, 0)))
	if code != 1 || !strings.Contains(out, ": SK063-R06 ") {
		t.Fatalf("R06: code %d out %s", code, out)
	}
	code, _ = runSh(writeTemp(t, "a,b\n1,2\n"))
	if code != 2 {
		t.Fatalf("missing columns: code %d", code)
	}
	code, _ = runSh()
	if code != 2 {
		t.Fatalf("usage: code %d", code)
	}
	bom := "\xef\xbb\xbf" + build("2024-01-01T10:00:00-05:00,2024-01-01T12:00:00Z,false,")
	code, out = runSh(writeTemp(t, bom))
	if code != 1 || !strings.Contains(out, "SK063-R06") {
		t.Fatalf("offset: code %d out %s", code, out)
	}
}

func TestRunRulesAndHelp(t *testing.T) {
	code, out, _ := runCLI("rules")
	if code != 0 || !strings.Contains(out, "SK063-R07") {
		t.Fatalf("rules json: %d %s", code, out)
	}
	code, out, _ = runCLI("rules", "--format", "md")
	if code != 0 || !strings.Contains(out, "| SK063-R01 |") {
		t.Fatalf("rules md: %d %s", code, out)
	}
	for _, h := range []string{"help", "-h", "--help"} {
		code, out, _ = runCLI(h)
		if code != 0 || !strings.Contains(out, "usage:") {
			t.Fatalf("help %s: %d", h, code)
		}
	}
}

func TestRunUsageErrors(t *testing.T) {
	tests := [][]string{
		{},
		{"bogus"},
		{"compute"},
		{"trend"},
		{"compute", "a.csv", "b.csv"},
		{"compute", "x.csv", "--window"},
		{"compute", "x.csv", "--format"},
		{"compute", "x.csv", "--window", "abc"},
		{"compute", "x.csv", "--window", "0d"},
		{"compute", "x.csv", "--window", "9999d"},
		{"compute", "x.csv", "--window", "90"},
		{"compute", "x.csv", "--format", "xml"},
		{"compute", "x.csv", "--bogus"},
		{"rules", "x.csv"},
		{"compute", filepath.Join("testdata", "does-not-exist.csv")},
	}
	for _, args := range tests {
		code, out, errOut := runCLI(args...)
		if code != 2 || out != "" && args[0] != "help" || errOut == "" {
			t.Fatalf("args %v: code %d out %q err %q", args, code, out, errOut)
		}
	}
}

func TestRunInvalidCSVExit2(t *testing.T) {
	p := writeTemp(t, "a,b\n1,2\n")
	code, _, errOut := runCLI("compute", p)
	if code != 2 || !strings.Contains(errOut, "missing_column") {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func ExampleAnalyze() {
	ds, _ := dora.Parse(strings.NewReader(header + "\n2024-01-01T00:00:00Z,2024-01-01T02:00:00Z,false,\n"))
	r := dora.Analyze(ds, 0)
	fmt.Println(r.Metrics.Deploys, r.Metrics.LeadTimeMedianHours)
	// Output: 1 2
}
