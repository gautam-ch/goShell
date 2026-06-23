package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// Uncomment the code below to pass the first stage
	fmt.Print("$ ")

	// Wait for user input
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	command := scanner.Text()
	fmt.Print(command,": command not found")
}
