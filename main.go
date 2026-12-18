
package main
import ("encoding/json"; "fmt"; "net/http"; "os"; "strings")
func show(r Result) {
	fmt.Printf("ARA 1644 Significant Figures Coach — score %d/100 (%s)\n", r.Score, r.VerdictKey)
	for _, m := range r.Metrics { fmt.Printf("  %s: %s\n", m.Key, m.Value) }
	for _, d := range r.Details { fmt.Printf("  %s\n", d) }
}
func main() {
	args := []string{}
	for _, x := range os.Args[1:] { if !strings.HasPrefix(x, "--lang") { args = append(args, x) } }
	cmd := "demo"; if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "--version", "version": fmt.Println("ara1644 1.0.0")
	case "demo": r, _ := Analyze(DemoInput); show(r)
	case "coach":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1644 coach <file.json>"); os.Exit(2) }
		b, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in Input
		if err := json.Unmarshal(b, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		r, err := Analyze(in); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }; show(r)
	case "grafico":
		if len(args) > 1 { os.WriteFile(args[1], []byte(GraficoSVG()), 0644) } else { fmt.Print(GraficoSVG()) }
	case "serve":
		fmt.Println("ARA 1644 at http://127.0.0.1:16440")
		if err := http.ListenAndServe("127.0.0.1:16440", handler()); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default: fmt.Println("Usage: ara1644 demo | coach <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
	}
}
