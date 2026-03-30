package main
// import "fmt"
import "net/http"

//method 1
// func statichtml(w http.ResponseWriter,r *http.Request){
// 	fmt.Fprintf(w,"<h1>Muthu Selvan E  Backend Developer</h1>")
// }

//method 2 
func statichtml(w http.ResponseWriter, r *http.Request){
	http.ServeFile(w,r,"./index.html")
	
	// http.FileServer(http.Dir("/home/muthu-selvan/Desktop/go/instagram"))

}


func main(){
	http.HandleFunc("/",statichtml)
	// http.Handle("/",http.FileServer(http.Dir("/home/muthu-selvan/Desktop/go")))
	http.ListenAndServe(":3000",nil)
}





