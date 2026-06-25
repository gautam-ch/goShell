package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func parse(input string)[] string{
	 var args []string

	 insideQuote:=false;
	 insideDoubleQuote:=false;
	 var currArg string
     
	 size:=len(input)

	 for i:=0; i<size; i++{
		ch:=input[i]

		if(ch=='\\'  && !insideQuote){
			 if(insideDoubleQuote && input[i+1]=='"' || input[i]=='\\'){
              if i!=size-1{
				    currArg=currArg+string(input[i+1])
					i++;
			  }
			  continue;
			 }
		}
        if ch=='"' && !insideQuote {
            insideDoubleQuote=!insideDoubleQuote

		}else if insideDoubleQuote{
            currArg=currArg+string(ch) 
		}else if ch=='\'' {
			insideQuote=!insideQuote
		}else if ch==' ' && !insideQuote{
			  
			if currArg!=""{
			  args=append(args,currArg) 
              currArg="" 
			}
			
		}else {
			currArg=currArg+string(ch)
		}
	 }
	 if(currArg!=""){
		args=append(args,currArg)
	 }

	 return args

}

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
	
	input = strings.TrimSpace(input)

	args := parse(input)

	command := args[0]
	arr:=args[1:]
	// fmt.Println("args:",args)
	statement:=strings.Join(arr," ");
	// fmt.Println("statement:",statement)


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
