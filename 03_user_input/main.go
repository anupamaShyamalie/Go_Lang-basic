package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "Hello  User"
	fmt.Println(welcome)

	newReader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter your rating")

	//comma , ok
	input , _ := newReader.ReadString('\n')
	fmt.Println("thank you for rating",input)
}