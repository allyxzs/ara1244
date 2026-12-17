
package main
import ("encoding/json";"net/http")
func handler()http.Handler{
 mux:=http.NewServeMux()
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/"{http.NotFound(w,r);return}
  w.Header().Set("Content-Type","text/html; charset=utf-8");w.Write([]byte(paginaHTML))})
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(map[string]any{"ok":true,"agente":"ara1244","porta":12440})})
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(Demo())})
 mux.HandleFunc("/api/simulate",func(w http.ResponseWriter,r *http.Request){
  if r.Method!=http.MethodPost{http.Error(w,"method not allowed",405);return}
  var in Input
  if err:=json.NewDecoder(r.Body).Decode(&in);err!=nil{w.WriteHeader(400);json.NewEncoder(w).Encode(map[string]string{"error":err.Error()});return}
  d,err:=Simulate(in)
  if err!=nil{w.WriteHeader(400);json.NewEncoder(w).Encode(map[string]string{"error":err.Error()});return}
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(d)})
 return mux
}
