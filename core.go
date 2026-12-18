
package main

import ("fmt"; "math"; "strconv"; "strings")

type Metric struct { Key string `json:"key"`; Value string `json:"value"` }
type Result struct {
	Agent string `json:"agent"`; Score int `json:"score"`; VerdictKey string `json:"verdictKey"`
	Metrics []Metric `json:"metrics"`; Details []string `json:"details"`
}
type Input struct { Measurements []string `json:"measurements"`; Operation string `json:"operation"` }

var DemoInput = Input{Measurements: []string{"12.30","0.00450","1.20e3","7.0"}, Operation: "multiply"}

// SigFigs counts significant figures in a decimal string (scientific notation ok).
func SigFigs(s string) int {
	s = strings.TrimSpace(strings.ToLower(s))
	if i := strings.IndexByte(s, 'e'); i >= 0 { s = s[:i] }
	s = strings.TrimLeft(s, "+-")
	hasDot := strings.Contains(s, ".")
	digits := strings.ReplaceAll(s, ".", "")
	digits = strings.TrimLeft(digits, "0")
	if digits == "" { return 1 }
	if !hasDot { digits = strings.TrimRight(digits, "0") }
	if digits == "" { return 1 }
	return len(digits)
}
func roundSig(v float64, n int) float64 {
	if v == 0 { return 0 }
	p := math.Pow(10, float64(n-1)-math.Floor(math.Log10(math.Abs(v))))
	return math.Round(v*p) / p
}
func formatSig(v float64, n int) string {
	if v == 0 { return "0" }
	exp := int(math.Floor(math.Log10(math.Abs(v))))
	dec := n - 1 - exp
	if dec < 0 { dec = 0 }
	return strconv.FormatFloat(roundSig(v, n), 'f', dec, 64)
}
// uncertainty of the last significant digit (half a unit of that place)
func uncertainty(s string, v float64) float64 {
	n := SigFigs(s)
	if v == 0 { return 0 }
	exp := math.Floor(math.Log10(math.Abs(v)))
	return 0.5 * math.Pow(10, exp-float64(n-1))
}
func Analyze(in Input) (Result, error) {
	if len(in.Measurements) == 0 { return Result{}, fmt.Errorf("measurements must be a non-empty array") }
	details := []string{}; minSF := 99; product := 1.0; sum := 0.0; relVar := 0.0; absVar := 0.0
	for _, ms := range in.Measurements {
		v, err := strconv.ParseFloat(strings.TrimSpace(ms), 64)
		if err != nil { return Result{}, fmt.Errorf("invalid measurement %q", ms) }
		sf := SigFigs(ms); u := uncertainty(ms, v)
		if sf < minSF { minSF = sf }
		product *= v; sum += v
		if v != 0 { relVar += (u/v)*(u/v) }
		absVar += u*u
		details = append(details, fmt.Sprintf("%s -> %d sig. figs, uncertainty ±%g", ms, sf, u))
	}
	op := in.Operation; if op == "" { op = "multiply" }
	var headline string; var relPct float64
	if op == "add" {
		headline = formatSig(sum, minSF); relPct = 100*math.Sqrt(absVar)/math.Abs(sum)
		details = append(details, fmt.Sprintf("Sum = %s (limited to %d sig. figs here; check decimal places too)", headline, minSF))
	} else {
		headline = formatSig(product, minSF); relPct = 100*math.Sqrt(relVar)
		details = append(details, fmt.Sprintf("Product = %s (limited by the %d-sig.-fig. measurement)", headline, minSF))
	}
	details = append(details, fmt.Sprintf("Relative uncertainty ≈ %.3f%%", relPct))
	score := 100 - (4-minSF)*12; if score < 20 { score = 20 }; if score > 100 { score = 100 }
	verdict := "strong"; if score < 85 { verdict = "ok" }; if score < 55 { verdict = "weak" }
	return Result{Agent:"ara1644", Score:score, VerdictKey:verdict,
		Metrics: []Metric{{"measurements", strconv.Itoa(len(in.Measurements))},
			{"minSigFigs", strconv.Itoa(minSF)}, {"product", headline},
			{"relativeUncertaintyPct", strconv.FormatFloat(relPct,'f',3,64)}},
		Details: details}, nil
}
