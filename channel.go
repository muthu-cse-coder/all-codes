package main
import "fmt"
func Main(){
	mychannel := make(chan string)
	go func(){
		mychannel <- "Muthu"
		mychannel <- "Selvan"
		mychannel <- "E"
		}()
	
	fmt.Println(<- mychannel)
	fmt.Println(<- mychannel)
	fmt.Println(<- mychannel)

	select {
	case <- mychannel:
		""
	case:
	}
}