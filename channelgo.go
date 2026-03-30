package main
import "fmt"
import "time"

func main(){
	ch1 := make(chan string)
	ch2 := make(chan string)
	ch3 := make(chan string)
	ch4 := make(chan string)
	go worker(1,ch1)
	go worker(2,ch2)
	go worker(3,ch3)
	go worker(4,ch4)

	fmt.Println(<-ch1)
	fmt.Println(<-ch2)
	fmt.Println(<-ch3)
	fmt.Println(<-ch4)
}
func worker(id int, ch chan string){
	time.Sleep(time.Duration(id)*time.Second)
	fmt.Printf("Worker finshed work: %d",id)
	close(ch)
}