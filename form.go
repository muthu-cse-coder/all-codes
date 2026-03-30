package main
import "fmt"
import "net/http"
func main(){
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		// http.ServeFile(w,r,"/home/muthu-selvan/Desktop/go/instagram/index.html")
		if r.Method != http.MethodPost{
			http.ServeFile(w,r,"/home/muthu-selvan/Desktop/go/instagram/index.html")
		}else{
			user := r.FormValue("user")
			pass := r.FormValue("password")
			w.Header().Set("Content-Type", "text/html") 
			fmt.Fprintf(w,"<p>Your Username Is: <b>%s</b></p> <p>Possword is: <b>%s</b></p>",user,pass)
		}		
	})
	// http.Handle("/",http.FileServer(http.Dir("/home/muthu-selvan/Desktop/go/instagram")))
	http.ListenAndServe(":9000",nil)
}