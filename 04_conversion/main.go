package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	fmt.Println("Enter your satings 1 to 5")
	reader := bufio.NewReader(os.Stdin)

	input , err := reader.ReadString('\n')

	if err!= nil{
fmt.Println(err)
	}else{
		fmt.Println("you eenter" , input)
		con,_ := strconv.ParseFloat(strings.TrimSpace(input),64)
		fmt.Println(con+3)
	}
}