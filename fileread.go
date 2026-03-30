package main
import "fmt"
import "io/ioutil"
import "os"
import "bufio"

func main(){
	// .....methoed1....
	data, err :=ioutil.ReadFile("./test.txt")	
	if err != nil{
		fmt.Println("Text file is Empty !!")
	}
	fmt.Println(string(data))
	
	// .....methos 2 .....
	file, err := os.Open("./test.txt")
	if err != nil{
		fmt.Println(err)
	}
	
	reader := bufio.NewReader(file)
	f, err :=reader.Peek(54)
	if err != nil{
		fmt.Println(err)
	}
	fmt.Println(string(f))

	
}