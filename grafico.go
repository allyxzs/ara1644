
package main
import ("fmt"; "math"; "strconv"; "strings")
func GraficoSVG() string {
	r, _ := Analyze(DemoInput)
	vals := []float64{}; max := 1.0
	for _, m := range r.Metrics { v, _ := strconv.ParseFloat(m.Value, 64); v = math.Abs(v); vals = append(vals, v); if v > max { max = v } }
	var b strings.Builder
	h := 110 + len(r.Metrics)*56
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\"><rect width=\"100%%\" height=\"100%%\" fill=\"#070b12\"/><text x=\"24\" y=\"40\" fill=\"#eef4ff\" font-size=\"22\" font-weight=\"bold\">Significant Figures Coach — score %d</text>\n", h, h, r.Score)
	for i, m := range r.Metrics {
		w := vals[i]/max*420; y := 70+i*56
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#cbd5e1\" font-size=\"14\">%s</text><rect x=\"210\" y=\"%d\" width=\"%.2f\" height=\"26\" rx=\"8\" fill=\"#e879f9\"/><text x=\"%.2f\" y=\"%d\" fill=\"#eef4ff\" font-size=\"14\">%s</text>\n", y+18, m.Key, y, w, 222+w, y+18, m.Value)
	}
	b.WriteString("</svg>\n"); return b.String()
}
