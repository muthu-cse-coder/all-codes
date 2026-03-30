package main
import "fmt"
import "math"
type shape interface{
		area() float64
	}
	type circle struct{
		radius float64
		name *string
	}
	func (c circle) area() float64 {
		return math.Pi * c.radius * c.radius
	}
func main(){
	
	s := circle{radius:4.6, name:nil}
	fmt.Println(s.area())
}