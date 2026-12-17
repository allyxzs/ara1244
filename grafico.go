
package main
import "fmt"
func Grafico(d Simulation)string{
 max:=0.0;for _,r:=range d.Results{if r.Total>max{max=r.Total}}
 rows:=""
 for i,r:=range d.Results{y:=70+i*52;w:=int(r.Total/max*520)
  color:="#e0a878";if i%2==1{color="#f5c99b"}
  rows+=fmt.Sprintf("<text x=\"40\" y=\"%d\" fill=\"#f7e8d8\" font-family=\"sans-serif\" font-size=\"15\">%s</text><rect x=\"40\" y=\"%d\" width=\"520\" height=\"16\" rx=\"8\" fill=\"#ffffff22\"/><rect x=\"40\" y=\"%d\" width=\"%d\" height=\"16\" rx=\"8\" fill=\"%s\"/><text x=\"575\" y=\"%d\" fill=\"#f7e8d8\" font-family=\"sans-serif\" font-size=\"15\">%.0f</text>\n",y+16,r.Name,y+24,y+24,w,color,y+38,r.Total)}
 return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 640 360\"><rect width=\"640\" height=\"360\" rx=\"24\" fill=\"#20140c\"/><text x=\"40\" y=\"42\" fill=\"#fdf3e7\" font-family=\"sans-serif\" font-size=\"22\" font-weight=\"bold\">ARA 1244 · Purchasing scenarios</text>\n%s</svg>\n",rows)
}
