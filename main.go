package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("What character do you want to see art for?")

	input, _ := reader.ReadString('\n')
	character := strings.TrimSpace(input)

	fmt.Printf(character + "\n")
}
