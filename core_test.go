
package main
import ("os"; "strings"; "testing")
func TestSigFigs(t *testing.T) {
	cases := map[string]int{"12.30":4, "0.00450":3, "1.20e3":3, "7.0":2, "100":1, "100.":3, "0.001":1, "405":3}
	for in, want := range cases { if got := SigFigs(in); got != want { t.Errorf("SigFigs(%q)=%d want %d", in, got, want) } }
}
func TestDemo(t *testing.T) {
	r, err := Analyze(DemoInput); if err != nil { t.Fatal(err) }
	if r.Metrics[1].Value != "2" { t.Errorf("minSigFigs=%s want 2", r.Metrics[1].Value) }
	// 12.30*0.00450*1200*7.0 = 464.94 -> 460 at 2 sig figs
	if r.Metrics[2].Value != "460" { t.Errorf("product=%s want 460", r.Metrics[2].Value) }
}
func TestRejects(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil { t.Error("empty should fail") }
	if _, err := Analyze(Input{Measurements: []string{"abc"}}); err == nil { t.Error("abc should fail") }
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.HasPrefix(GraficoSVG(), "<svg") { t.Error("grafico") }
}
func TestI18n(t *testing.T) {
	en := I18N["en"]
	for _, lg := range []string{"pt","es"} {
		if len(I18N[lg]) != len(en) { t.Errorf("%s keys %d != en %d", lg, len(I18N[lg]), len(en)) }
		for k := range en { if I18N[lg][k] == "" { t.Errorf("%s missing %s", lg, k) } }
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `lang="en"`} {
		if !strings.Contains(PaginaHTML, s) { t.Errorf("page missing %s", s) } }
	for _, f := range []string{"README.md","README.pt-BR.md","README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		for _, l := range []string{"README.md","README.pt-BR.md","README.es.md"} {
			if !strings.Contains(string(b), l) { t.Errorf("%s missing link %s", f, l) } } }
}
