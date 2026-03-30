package main
import "fmt"
import "encoding/json"
type student struct{
	Name string
	Age int
	Skill []string
}
func main(){
	muthu := student{Name:"Muthu Selvan E",Age:22,Skill:[]string{"C","java","C#","Python","golan"}}
	data, _ := json.Marshal(muthu)
	fmt.Println(string(data))

	// json convert custom variable

	selvan := `{"Name":"Muthu Selvan E","Age":22,"Skill":["C","java","C#","Python","golan"]}`
	store_data :=&student{}
	json.Unmarshal([]byte(selvan),store_data)
	fmt.Println(store_data.Name)
	fmt.Println(store_data.Age)
	fmt.Println(store_data.Skill)

	
}