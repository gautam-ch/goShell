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
	
	input,_ := reader.ReadString('\n');
	// command=strings.TrimSpace(input);

	args:=strings.Fields(input);

	command:=args[0];
	arr:=args[1:]

	statement:=strings.Join(arr, " ");


	switch command{
        case "exit":{
             os.Exit(1)  
		}		
		case "echo":{
             fmt.Print(statement)
		}
		default:{
        	 fmt.Print(command,": command not found")
		}
	}
	
		fmt.Println();
	}
}
