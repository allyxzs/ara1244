
package main

import ("fmt";"math";"sort")
type Scenario struct{Name string `json:"name"`;InflationPct float64 `json:"inflationPct"`;DiscountPct float64 `json:"discountPct"`;VolumeChangePct float64 `json:"volumeChangePct"`;SwitchingCost float64 `json:"switchingCost"`}
type Input struct{BaseMonthlySpend float64 `json:"baseMonthlySpend"`;Months int `json:"months"`;Scenarios []Scenario `json:"scenarios"`}
type Result struct{Name string `json:"name"`;Monthly float64 `json:"monthly"`;Total float64 `json:"total"`;VsStatusQuo float64 `json:"vsStatusQuo"`;VsStatusQuoPct float64 `json:"vsStatusQuoPct"`;BreakEvenMonth *int `json:"breakEvenMonth"`}
type Simulation struct{Agent string `json:"agent"`;ReferenceDate string `json:"referenceDate"`;BaseMonthlySpend float64 `json:"baseMonthlySpend"`;Months int `json:"months"`;Results []Result `json:"results"`;Cheapest string `json:"cheapest"`;MostExpensive string `json:"mostExpensive"`;Spread float64 `json:"spread"`}
func r2(n float64)float64{return math.Round(n*100)/100}
func Simulate(in Input)(Simulation,error){
 if in.BaseMonthlySpend<=0{return Simulation{},fmt.Errorf("baseMonthlySpend must be positive")}
 if in.Months<=0||in.Months>120{return Simulation{},fmt.Errorf("months must be between 1 and 120")}
 if len(in.Scenarios)==0{return Simulation{},fmt.Errorf("scenarios must be a non-empty array")}
 // Reference: flat status quo at base spend (before any scenario effects).
 reference:=in.BaseMonthlySpend*float64(in.Months)
 var results []Result
 for _,sc:=range in.Scenarios{
  if sc.Name==""{return Simulation{},fmt.Errorf("each scenario needs a name")}
  if sc.DiscountPct<0||sc.DiscountPct>100{return Simulation{},fmt.Errorf("discountPct must be 0-100 for %s",sc.Name)}
  if sc.SwitchingCost<0{return Simulation{},fmt.Errorf("switchingCost must be >= 0 for %s",sc.Name)}
  monthly:=in.BaseMonthlySpend*(1+sc.InflationPct/100)*(1-sc.DiscountPct/100)*(1+sc.VolumeChangePct/100)
  total:=monthly*float64(in.Months)+sc.SwitchingCost
  var be *int
  savingPerMonth:=in.BaseMonthlySpend-monthly
  if sc.SwitchingCost>0&&savingPerMonth>0{
   m:=int(math.Ceil(sc.SwitchingCost/savingPerMonth))
   if m<=in.Months{be=&m}
  }else if sc.SwitchingCost==0&&savingPerMonth>0{m:=1;be=&m}
  results=append(results,Result{Name:sc.Name,Monthly:r2(monthly),Total:r2(total),
   VsStatusQuo:r2(total-reference),VsStatusQuoPct:r2((total-reference)/reference*100),BreakEvenMonth:be})
 }
 sorted:=append([]Result{},results...)
 sort.Slice(sorted,func(i,j int)bool{return sorted[i].Total<sorted[j].Total})
 return Simulation{Agent:"ara1244",ReferenceDate:"2026-12-17",BaseMonthlySpend:in.BaseMonthlySpend,Months:in.Months,
  Results:results,Cheapest:sorted[0].Name,MostExpensive:sorted[len(sorted)-1].Name,
  Spread:r2(sorted[len(sorted)-1].Total-sorted[0].Total)},nil
}
var DemoInput=Input{BaseMonthlySpend:20000,Months:12,Scenarios:[]Scenario{
 {Name:"status_quo"},{Name:"negotiated_discount",InflationPct:4,DiscountPct:8},
 {Name:"growth",InflationPct:4,DiscountPct:3,VolumeChangePct:15},
 {Name:"new_supplier",InflationPct:2,DiscountPct:12,VolumeChangePct:5,SwitchingCost:6000}}}
func Demo()Simulation{d,_:=Simulate(DemoInput);return d}
func FormatDemo(d Simulation,lang string)string{
 titles:=map[string]string{"en":"ARA 1244 Purchasing Simulator — demo (fictional scenarios)",
  "pt":"ARA 1244 Simulador de Compras — demo (cenários fictícios)",
  "es":"ARA 1244 Simulador de Compras — demo (escenarios ficticios)"}
 t,ok:=titles[lang];if !ok{t=titles["en"]}
 out:=fmt.Sprintf("%s (2026-12-17)\nBase monthly spend: %.2f · horizon %d months\n",t,d.BaseMonthlySpend,d.Months)
 for _,r:=range d.Results{
  be:="-";if r.BreakEvenMonth!=nil{be=fmt.Sprintf("%d",*r.BreakEvenMonth)}
  out+=fmt.Sprintf("  %-22s monthly %10.2f · total %11.2f · vs status quo %+.2f (%+.2f%%) · break-even month %s\n",
   r.Name,r.Monthly,r.Total,r.VsStatusQuo,r.VsStatusQuoPct,be)}
 out+=fmt.Sprintf("Cheapest: %s · most expensive: %s · spread %.2f",d.Cheapest,d.MostExpensive,d.Spread)
 return out
}
