package main
import "fmt"
import "time"
func main(){
	go sample()
	fmt.Println("Muthu Selvan E")
	fmt.Println("slected")
	go sample()
	fmt.Println("Developer")
	go sample()
	time.Sleep(time.Second)
}
func sample(){
	fmt.Println("a")
}