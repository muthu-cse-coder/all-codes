package main

import (
	"fmt"
	"net/http"
)

func myhandle(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Muthu SElvan E Backend Developer !!!!\n")
	fmt.Fprintf(w, "You have selected Riser one !!!")
}
func main() {
	http.HandleFunc("/", myhandle)
	http.ListenAndServe(":3000", nil)
}
