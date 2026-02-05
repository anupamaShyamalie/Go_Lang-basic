package main

import (
	"fmt"
	"time"
)

func main() {

	fmt.Println("Let's learn time go")
	presenttime := time.Now()
	fmt.Println(presenttime)
	cls := presenttime.Format("01-02-2006 15:04:05 monday")
	fmt.Println(cls)

	createDate := time.Date(2020, time.April, 10, 23, 23, 0, 0, time.UTC)
	fmt.Println(createDate)
}
