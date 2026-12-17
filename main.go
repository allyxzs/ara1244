
package main
import ("encoding/json";"fmt";"net/http";"os")
func main(){
 args:=os.Args[1:];cmd:="demo";if len(args)>0{cmd=args[0]}
 lang:="en";for i,a:=range args{if a=="--lang"&&i+1<len(args){lang=args[i+1]}}
 switch cmd{
 case "--version","version":fmt.Println("ara1244 1.0.0")
 case "demo":fmt.Println(FormatDemo(Demo(),lang))
 case "simulate":
  if len(args)<2{fmt.Fprintln(os.Stderr,"usage: ara1244 simulate <scenarios.json>");os.Exit(2)}
  data,err:=os.ReadFile(args[1]);if err!=nil{fatal(err)}
  var in Input;if err:=json.Unmarshal(data,&in);err!=nil{fatal(err)}
  d,err:=Simulate(in);if err!=nil{fatal(err)}
  out,_:=json.MarshalIndent(d,""," ");fmt.Println(string(out))
 case "grafico":
  svg:=Grafico(Demo())
  if len(args)>1{if err:=os.WriteFile(args[1],[]byte(svg),0644);err!=nil{fatal(err)}}else{fmt.Print(svg)}
 case "serve":
  fmt.Println("ARA 1244 at http://127.0.0.1:12440")
  if err:=http.ListenAndServe("127.0.0.1:12440",handler());err!=nil{fatal(err)}
 default:fmt.Fprintln(os.Stderr,"usage: ara1244 [demo|simulate <file>|grafico [file]|serve|--version] [--lang en|pt|es]");os.Exit(2)
 }
}
func fatal(err error){fmt.Fprintln(os.Stderr,"error:",err);os.Exit(1)}
