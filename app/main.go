package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Uncomment the code below to pass the first stage

	for{
	fmt.Print("$ ")

	// Wait for user input
	reader := bufio.NewReader(os.Stdin)
	
	command,_ := reader.ReadString('\n');
	command=strings.TrimSpace(command);
	if command=="exit"{
        os.Exit(0)
	}
	fmt.Print(command,": command not found")
	fmt.Println();
	}
}
