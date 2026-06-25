package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	

	//set of builtin command
	setBuiltIn:=make(map[string]struct{});
	setBuiltIn["echo"]=struct{}{}
	setBuiltIn["type"]=struct{}{}
	setBuiltIn["exit"]=struct{}{}
	setBuiltIn["pwd"]=struct{}{}
	setBuiltIn["cd"]=struct{}{}

	for{
	fmt.Print("$ ")

	// Wait for user input
	reader := bufio.NewReader(os.Stdin)
	
	input,_ := reader.ReadString('\n');
	
	args:=strings.Fields(input);

	command:=args[0];
	arr:=args[1:]

	statement:=strings.Join(arr, " ");
	statement=strings.TrimSpace(statement);


	switch command{
		case "cd":{
			if statement=="~"{
				 //windows:userprofile ,linux:home
                 statement=os.Getenv("HOME")
			}
		    _,err:=os.Stat(statement)
			
			if err==nil{
                  er:=os.Chdir(statement)

				  if(er!=nil){
					 fmt.Println("Unable to change dir")
				  }
			}else{
                fmt.Println("cd:",statement+":","No such file or directory")
			}
			
		}
		case"pwd":{
			path,err:=os.Getwd()
			if(err!=nil){
				fmt.Println("Error in getting pwd")
			}
			fmt.Println(path)
		}
        case "exit":{
             os.Exit(0)  
		}		
		case "echo":{
			 if arr[0][0]=='\'' || strings.Contains(statement,"'") {
				 cmdLen:=len(command)
				 str:=input[cmdLen:]
				 str=strings.TrimSuffix(str,"\n");
				//  fmt.Println(str)
                 commaSplit:=strings.Split(str, "'");
				 statement=strings.Join(commaSplit,"")
				 fmt.Println("inside")
			 }
             fmt.Println(statement)
		}
		case "type":{
             _,ok:=setBuiltIn[statement]

			 if ok{
                fmt.Println(statement,"is a shell builtin")
			 } else {
				path,err:=exec.LookPath(statement)

				if err==nil{
					fmt.Println(statement,"is",path)
				}else{
 					fmt.Println(statement+":","not found")
				}
			 }

		}
		default:{

             	_,err:=exec.LookPath(command)

				if err==nil{
                    
					cmd:=exec.Command(command,arr...)
					// fmt.Print(cmd)
					cmd.Stdout=os.Stdout
					err:=cmd.Run()

					if err!=nil{
						fmt.Println("Error in executing program")
					}
				}else{
 					fmt.Println(command+":","not found")
				}
		}
	}
	
	}
}
