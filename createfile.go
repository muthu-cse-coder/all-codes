package main
import "fmt"
import "os"
func main(){
	file, err := os.Create("New.txt")
	defer file.Close()
	if err !=nil{
		fmt.Println(err)
	}
	file.WriteString("Hii Muthu Selven E Conguagulation !!! You have selected in Reiser one Company !!!")
	file.Sync()
}