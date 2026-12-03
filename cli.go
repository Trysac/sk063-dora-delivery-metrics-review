package doradeliverymetricsreview

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageText = `usage:
  dorareview compute <csv> [--window 90d] [--format json|md]
  dorareview trend <csv> [--window 90d] [--format json|md]
  dorareview rules [--format json|md]
`

type options struct {
	path       string
	windowDays int
	format     string
}

func parseWindow(s string) (int, error) {
	num, ok := strings.CutSuffix(s, "d")
	w, err := strconv.Atoi(num)
	if !ok || err != nil || w < 1 || w > MaxWindowDays {
		return 0, newErr("usage", "--window must look like 90d (1 to %d days)", MaxWindowDays)
	}
	return w, nil
}

func parseOptions(args []string) (options, error) {
	opts := options{format: "json"}
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		switch {
		case name == "--window" || name == "--format":
			if !hasVal {
				if i+1 >= len(args) {
					return opts, newErr("usage", "%s needs a value", name)
				}
				i++
				val = args[i]
			}
			if name == "--format" {
				if val != "json" && val != "md" {
					return opts, newErr("usage", "--format must be json or md")
				}
				opts.format = val
			} else {
				w, err := parseWindow(val)
				if err != nil {
					return opts, err
				}
				opts.windowDays = w
			}
		case strings.HasPrefix(a, "-"):
			return opts, newErr("usage", "unknown flag")
		default:
			if opts.path != "" {
				return opts, newErr("usage", "only one csv path is accepted")
			}
			opts.path = a
		}
	}
	return opts, nil
}

func load(path string) ([]Deploy, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, newErr("read_error", "cannot open the input file")
	}
	defer f.Close()
	return Parse(f)
}

func fail(w io.Writer, err error) int {
	_, _ = fmt.Fprintf(w, "error: %v\n", err)
	return 2
}

func emit(w io.Writer, format string, v any, md string, findings int) int {
	if format == "md" {
		_, _ = fmt.Fprint(w, md)
	} else {
		b, err := RenderJSON(v)
		if err != nil {
			return 2
		}
		_, _ = w.Write(b)
	}
	if findings > 0 {
		return 1
	}
	return 0
}

func trendFindings(fs []Finding) []Finding {
	out := []Finding{}
	for _, f := range fs {
		if f.Rule == ruleTrend || f.Rule == ruleSample || f.Rule == ruleDates {
			out = append(out, f)
		}
	}
	return out
}

func runCommand(cmd string, rest []string, stdout, stderr io.Writer) int {
	opts, err := parseOptions(rest)
	if err != nil {
		return fail(stderr, err)
	}
	if cmd == "rules" {
		if opts.path != "" {
			return fail(stderr, newErr("usage", "rules takes no file"))
		}
		return emit(stdout, opts.format, map[string][]Rule{"rules": Rules()}, RenderRulesMarkdown(), 0)
	}
	if opts.path == "" {
		return fail(stderr, newErr("usage", "missing csv path"))
	}
	deploys, err := load(opts.path)
	if err != nil {
		return fail(stderr, err)
	}
	rep := Analyze(deploys, opts.windowDays)
	if cmd == "trend" {
		tr := TrendReport{Trend: rep.Trend, Findings: trendFindings(rep.Findings)}
		return emit(stdout, opts.format, tr, RenderTrendMarkdown(tr), len(tr.Findings))
	}
	return emit(stdout, opts.format, rep, RenderMarkdown(rep), len(rep.Findings))
}

// Run executes the dorareview command line and returns the process exit code:
// 0 without findings, 1 with findings, 2 on a usage or input error. It reads
// only the named CSV file; it uses no network and no environment variables.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(stdout, usageText)
		return 0
	case "rules", "compute", "trend":
		return runCommand(args[0], args[1:], stdout, stderr)
	}
	_, _ = fmt.Fprintf(stderr, "error: unknown command\n%s", usageText)
	return 2
}
