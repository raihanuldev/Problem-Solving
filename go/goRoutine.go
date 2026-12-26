package main

import (
	"fmt"
	"time"
)

func bigTask(){
	fmt.Println("Iam inside go routine function")
}

// func main(){
// 	bigTask()
// 	go bigTask()
// 	fmt.Println("Hello Iam  from main functions")
// 	time.Sleep(100* time.Millisecond)
// }