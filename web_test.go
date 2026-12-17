
package main
import ("encoding/json";"net/http";"net/http/httptest";"strings";"testing")
func TestWeb(t *testing.T){
 srv:=httptest.NewServer(handler());defer srv.Close()
 resp,err:=http.Get(srv.URL+"/api/health");if err!=nil{t.Fatal(err)}
 var h map[string]any;json.NewDecoder(resp.Body).Decode(&h);resp.Body.Close()
 if h["agente"]!="ara1244"||h["porta"]!=float64(12440){t.Fatalf("%v",h)}
 resp,_=http.Post(srv.URL+"/api/simulate","application/json",strings.NewReader(`{"baseMonthlySpend":1000,"months":12,"scenarios":[{"name":"x","discountPct":10}]}`))
 var d Simulation;json.NewDecoder(resp.Body).Decode(&d);resp.Body.Close()
 if d.Agent!="ara1244"||len(d.Results)!=1{t.Fatalf("%+v",d)}
 resp,_=http.Get(srv.URL+"/");buf:=make([]byte,65536);n,_:=resp.Body.Read(buf);resp.Body.Close()
 if !strings.Contains(string(buf[:n]),"Purchasing Simulator"){t.Fatal("page")}}
