package main


func main(){
	// ctx,cancel :=context.WithTimeout(context.Background(),2*time.Second)
	// defer cancel()
	select{
	// case <-time.After(3 * time.Second):
		// fmt.Println("Work Finished")

	// case <-ctx.Done():
		// fmt.Println("Stopped:",ctx.Err())
	}
}