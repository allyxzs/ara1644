
package main
import ("encoding/json"; "net/http")
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","text/html; charset=utf-8"); w.Write([]byte(PaginaHTML)) })
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type","application/json"); w.Write([]byte(`{"ok":true,"agente":"ara1644","porta":16440}`)) })
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, _ := Analyze(DemoInput)
		w.Header().Set("Content-Type","application/json")
		json.NewEncoder(w).Encode(map[string]any{"input": DemoInput, "result": res}) })
	mux.HandleFunc("/api/coach", func(w http.ResponseWriter, r *http.Request) {
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			w.WriteHeader(400); w.Write([]byte(`{"error":"invalid JSON"}`)); return }
		res, err := Analyze(in)
		w.Header().Set("Content-Type","application/json")
		if err != nil { w.WriteHeader(400); json.NewEncoder(w).Encode(map[string]string{"error":err.Error()}); return }
		json.NewEncoder(w).Encode(res) })
	return mux
}
