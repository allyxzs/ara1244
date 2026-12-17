
package main
import ("encoding/json";"os";"strings";"testing")
func TestDemo(t *testing.T){d:=Demo();if len(d.Results)!=4{t.Fatal("want 4 scenarios")}
 if d.Cheapest!="negotiated_discount"{t.Fatalf("cheapest=%s",d.Cheapest)}
 if Demo().Spread!=d.Spread{t.Fatal("not deterministic")}}
func TestDiscountMath(t *testing.T){
 d,err:=Simulate(Input{BaseMonthlySpend:1000,Months:10,Scenarios:[]Scenario{{Name:"x",DiscountPct:10}}})
 if err!=nil{t.Fatal(err)}
 if d.Results[0].Monthly!=900||d.Results[0].Total!=9000||d.Results[0].VsStatusQuo!=-1000{t.Fatalf("%+v",d.Results[0])}}
func TestBreakEven(t *testing.T){
 d,_:=Simulate(Input{BaseMonthlySpend:1000,Months:12,Scenarios:[]Scenario{{Name:"switch",DiscountPct:20,SwitchingCost:1000}}})
 if d.Results[0].BreakEvenMonth==nil||*d.Results[0].BreakEvenMonth!=5{t.Fatalf("%+v",d.Results[0])}}
func TestInvalid(t *testing.T){
 if _,err:=Simulate(Input{});err==nil{t.Fatal("want error")}
 if _,err:=Simulate(Input{BaseMonthlySpend:100,Months:12,Scenarios:[]Scenario{{Name:"x",DiscountPct:200}}});err==nil{t.Fatal("want error")}}
func TestLangsAndChart(t *testing.T){
 for _,l:=range []string{"en","pt","es"}{if !strings.Contains(FormatDemo(Demo(),l),"1244"){t.Fatal(l)}}
 if !strings.Contains(FormatDemo(Demo(),"pt"),"Simulador"){t.Fatal("pt")}
 if !strings.HasPrefix(Grafico(Demo()),"<svg"){t.Fatal("chart")}}
func TestI18nKeysEqual(t *testing.T){
 var m map[string]map[string]string
 if err:=json.Unmarshal([]byte(i18nJSON),&m);err!=nil{t.Fatal(err)}
 for _,l:=range []string{"pt","es"}{
  if len(m[l])!=len(m["en"]){t.Fatalf("%s keys %d vs en %d",l,len(m[l]),len(m["en"]))}
  for k:=range m["en"]{if _,ok:=m[l][k];!ok{t.Fatalf("%s missing %s",l,k)}}}
 for _,s:=range []string{`data-lang="en"`,`data-lang="pt"`,`data-lang="es"`,"localStorage","ara1244-lang"}{
  if !strings.Contains(paginaHTML,s){t.Fatalf("page missing %s",s)}}}
func TestReadmes(t *testing.T){
 for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{
  b,err:=os.ReadFile(f);if err!=nil{t.Fatal(err)}
  s:=string(b)
  if !strings.Contains(s,"README.pt-BR.md")||!strings.Contains(s,"README.es.md")||!strings.Contains(s,"assets/demo.gif"){t.Fatal(f)}}
 en,_:=os.ReadFile("README.md");pt,_:=os.ReadFile("README.pt-BR.md");es,_:=os.ReadFile("README.es.md")
 if !strings.Contains(string(en),"not financial advice"){t.Fatal("en limits")}
 if !strings.Contains(string(pt),"não é aconselhamento financeiro"){t.Fatal("pt limits")}
 if !strings.Contains(string(es),"no es asesoramiento financiero"){t.Fatal("es limits")}}
