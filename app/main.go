package main

import (
	"bufio"
	"fmt"
	"os"
	// "os/exec"
	"path/filepath"
	"strings"
)

func main() {
	

	//set of builtin command
	setBuiltIn:=make(map[string]struct{});
	setBuiltIn["echo"]=struct{}{}
	setBuiltIn["type"]=struct{}{}
	setBuiltIn["exit"]=struct{}{}

	for{
	fmt.Print("$ ")

	// Wait for user input
	reader := bufio.NewReader(os.Stdin)
	
	input,_ := reader.ReadString('\n');
	

	args:=strings.Fields(input);

	command:=args[0];
	arr:=args[1:]

	statement:=strings.Join(arr, " ");


	switch command{
        case "exit":{
             os.Exit(0)  
		}		
		case "echo":{
             fmt.Print(statement)
		}
		case "type":{
             _,ok:=setBuiltIn[statement]

			 if ok{
                fmt.Print(statement," is a shell builtin")
			 } else {

				statement:=strings.TrimSpace(statement);


				path:=os.Getenv("PATH")
				dirs:=strings.Split(path,";")

				for _,dir:=range dirs{
					fullPath:=filepath.Join(dir,statement)+".exe"
					
					info,error:=os.Stat(fullPath)
				
					 if error==nil && !info.IsDir() {
				         	fmt.Print(statement," is ",fullPath)		       
							break 
					 }

				}
 					fmt.Print(statement," not found")
				     

                
				// path,err:=exec.LookPath(statement)

				// if err==nil{
				// 	fmt.Print(statement," is ",path)
				// }else{
 				// 	fmt.Print(statement," not found")
				// }
			 }

		}
		default:{
        	 fmt.Print(command,": command not found")
		}
	}
	
		fmt.Println();
	}
}
