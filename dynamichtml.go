package main
import "fmt"
import "net/http"
import "html/template"

type student struct{
	Title string
	Name string
	Age int 
	Role string
}
func main(){
	// basic 
	// http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
	// 	t, _ := template.ParseFiles("./dyhttp.html")
	// 	data := "Muthu Selvan E Backend Developer"
	// 	t.Execute(w, data)
	// })
	// http.ListenAndServe(":9000",nil)


	// method 2 
	http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
		data, _ := template.ParseFiles("./dyhttp.html")
		set_data := student{Title:"RiserOne.Com",Name:"Muthu Selvan E",Age:22,Role:"Backend developer"}
		data.Execute(w, set_data)
	})
	http.ListenAndServe(":9000",nil)
}