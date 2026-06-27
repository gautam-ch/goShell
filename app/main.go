package main

import (
	// "bufio"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/term"
)

// func reverse(str string) string{

// 	r:=[]rune(str)

// 	for i,j:=0,len(r)-1;i<j;i,j=i+1,j-1 {

// 		r[i],r[j]=r[j],r[i]
// 	}

// 	return string(r)
// }

func splitPath(token string) (dir, base string,doAppendDir bool) {
	idx := strings.LastIndex(token, "/")

	if idx == -1 {
		return ".", token,false
	}

	return token[:idx+1], token[idx+1:],true
}

func lcp(a, b string) string {
	if a == b {
		return a
	}

	n := min(len(a), len(b))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return a[:i]

}

func parse(input string) (args []string, ind int, doRedirectStderr, doRedirectStdout, doAppend bool) {

	insideQuote := false
	insideDoubleQuote := false
	var currArg string

	size := len(input)

	for i := 0; i < size; i++ {
		ch := input[i]

		if (!insideQuote && !insideDoubleQuote) && ch == '>' {
			ind = i

			if input[i-1] == '2' {
				doRedirectStderr = true
			} else {
				doRedirectStdout = true
			}

			if input[i+1] == '>' {
				doAppend = true
				i++
			}

		}

		if ch == '\\' && !insideQuote {
			if insideDoubleQuote && input[i+1] == '"' || input[i] == '\\' {
				if i != size-1 {
					currArg = currArg + string(input[i+1])
					i++
				}
				continue
			}
		}
		if ch == '"' && !insideQuote {
			insideDoubleQuote = !insideDoubleQuote

		} else if insideDoubleQuote {
			currArg = currArg + string(ch)
		} else if ch == '\'' {
			insideQuote = !insideQuote
		} else if ch == ' ' && !insideQuote {

			if currArg != "" {
				args = append(args, currArg)
				currArg = ""
			}

		} else {
			currArg = currArg + string(ch)
		}
	}
	if currArg != "" {
		args = append(args, currArg)
	}

	return

}

func readInput() string {
	var input []byte
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))

	if err != nil {
		panic(err)
	}

	defer term.Restore(int(os.Stdin.Fd()), oldState)

	buf := make([]byte, 1)
	lastTokenIndexStart:=0
	changeTokenIndex:=false

	multipleCompletionMode := false
	var exeList []string

	for {

		_, err := os.Stdin.Read(buf)
		if err != nil {
			panic(err)
		}
		ch := buf[0]
		isNewLine := false

		switch ch {
		case 127, '\b':
			{
				if len(input) > 0 {
					input = input[:len(input)-1]
					fmt.Printf("\b \b")
				}

			}
		case 3:
			{
				fmt.Println("^C")
				os.Exit(0)
			}
		case '\r', '\n':
			{
				isNewLine = true
				fmt.Printf("\r\n")
				break
			}
		case '\t':
			{
				if multipleCompletionMode {
					multipleCompletionMode = false
					fmt.Printf("\r\n")
					sort.Strings(exeList)
					fmt.Println(strings.Join(exeList, "  "))

					exeList = exeList[:0]

					fmt.Printf("\r$ %s", input)

					break
				}
				match := false
				prefixCount := 0
				var str string
				var prefixList []string
				commandCompletionMode:=true
				orgInput:=input
				var dirs [] string
				doAppendDir:=false

				if lastTokenIndexStart==0 {
                    str = string(input)   
				} else{
					str=string(input[lastTokenIndexStart:])
					commandCompletionMode=false
				}

				
				if commandCompletionMode &&  strings.HasPrefix("echo", str) {

					input = []byte{'e', 'c', 'h', 'o', ' '}

					match = true
				} else if commandCompletionMode && strings.HasPrefix("exit", str) {
					input = []byte{'e', 'x', 'i', 't', ' '}
					match = true
				} else {

					

					if commandCompletionMode {
					  dirs = filepath.SplitList(os.Getenv("PATH"))
					} else{
						dir,base,appendDir:=splitPath(str)
						doAppendDir=appendDir
						
						
						if strings.HasSuffix(str, "/") {
							dir = str
							base = ""
						}
						str=base
						dirs=append(dirs, dir)
					}

					minLenPrefix := math.MaxInt
					var minPrefix string
					dirMap := make(map[string]struct{})

					for _, path := range dirs {

						entries, err := os.ReadDir(path)
						if err != nil {
							continue
						}
						isStrEmpty:=len(str)==0
						// if isStrEmpty {
						// 	fmt.Println(entries)
						// }

						for _, entry := range entries {

							name := entry.Name()
							isDir:=entry.IsDir();

							if isStrEmpty || strings.HasPrefix(name, str) {
							   
								if size := len(name); size < minLenPrefix && !isStrEmpty {
									minLenPrefix = size
									minPrefix = name
									prefixList = prefixList[:0]
									prefixList = append(prefixList, name)
								} else if size == minLenPrefix {
									prefixList = append(prefixList, name)
								}
							   
								prefixCount++
								if isDir {
									dirMap[name]=struct{}{}
									name=name+"/"
								}
								exeList = append(exeList, name)
								

							}
						}
					}

					if size := len(prefixList); size == 1 {
						_,ok:=dirMap[minPrefix];
						if ok {
							minPrefix=minPrefix+"/"
						}
						if prefixCount > 1 || ok  {
							input = []byte(minPrefix)
						} else {
							input = []byte(minPrefix + " ")
						}
						match = true

					} else if size > 1 {
                        
						longestCommonPrefix := prefixList[0]

						for i := 1; i < size; i++ {

							longestCommonPrefix = lcp(longestCommonPrefix, prefixList[i])
						}
						  if _,ok:=dirMap[longestCommonPrefix]; ok {
                             longestCommonPrefix=longestCommonPrefix+"/"
						  }
						   input = []byte(longestCommonPrefix)

						
						if longestCommonPrefix != str {
							match = true
						} else {
							multipleCompletionMode = true
						}
					} else if size==0 {
						multipleCompletionMode=true
					}

				}

				if match {
					if commandCompletionMode {				
						fmt.Printf("\r$ %s", input)
					} else{
						if doAppendDir {
						 orgInput = append(orgInput[:lastTokenIndexStart],[]byte(dirs[0])... )
						} else{
						 orgInput = orgInput[:lastTokenIndexStart]	
						}
						input=append(orgInput,input...)
					    fmt.Printf("\r$ %s", input)
					}
				} else {
					fmt.Printf("\x07")
				}
			}
		default:
			{
				input = append(input, ch)
				fmt.Printf("%c", ch)

				if ch==' '{
                      lastTokenIndexStart=len(input);
					  changeTokenIndex=true
				}else{
					if changeTokenIndex {
						lastTokenIndexStart=len(input)-1;
						changeTokenIndex=false
					}
				}
			}
		}
		if isNewLine {
			break
		}
	}
	return string(input)
}

func main() {

	//set of builtin command
	setBuiltIn := make(map[string]struct{})
	setBuiltIn["echo"] = struct{}{}
	setBuiltIn["type"] = struct{}{}
	setBuiltIn["exit"] = struct{}{}
	setBuiltIn["pwd"] = struct{}{}
	setBuiltIn["cd"] = struct{}{}

	for {
		fmt.Print("$ ")

		// Wait for user input
		// reader := bufio.NewReader(os.Stdin)

		// input,_ := reader.ReadString('\n');

		//now we read user input one key at a time

		input := readInput()
		// fmt.Println("input:",input)

		input = strings.TrimSpace(input)

		args, ind, doRedirectStderr, doRedirectStdout, doAppend := parse(input)

		sizeArgs := len(args)

		limit := sizeArgs

		var file *os.File

		if ind != 0 {
			for i, str := range args {
				if str == ">" || str == "1>" || str == "2>" {
					limit = i
					break
				}
			}
			fileName := args[limit+1]
			var err error
			if doAppend {
				file, err = os.OpenFile(
					fileName,
					os.O_CREATE|os.O_WRONLY|os.O_APPEND,
					0644,
				)
			} else {
				file, err = os.Create(fileName)
			}

			if err != nil {
				fmt.Println("Error in creating file")
			}
		}

		command := args[0]
		arr := args[1:limit]
		//fmt.Println("args:",args)
		statement := strings.Join(arr, " ")
		//fmt.Println("statement:",statement)

		switch command {
		case "cd":
			{
				if statement == "~" {
					//windows:userprofile ,linux:home
					statement = os.Getenv("HOME")
				}
				_, err := os.Stat(statement)

				if err == nil {
					er := os.Chdir(statement)

					if er != nil {
						fmt.Println("Unable to change dir")
					}
				} else {
					fmt.Println("cd:", statement+":", "No such file or directory")
				}

			}
		case "pwd":
			{
				path, err := os.Getwd()
				if err != nil {
					fmt.Println("Error in getting pwd")
				}
				fmt.Println(path)
			}
		case "exit":
			{
				os.Exit(0)
			}
		case "echo":
			{
				if doRedirectStdout {
					fmt.Fprintln(file, statement)
				} else {
					fmt.Println(statement)
				}
			}
		case "type":
			{
				_, ok := setBuiltIn[statement]

				if ok {
					fmt.Println(statement, "is a shell builtin")
				} else {
					path, err := exec.LookPath(statement)

					if err == nil {
						fmt.Println(statement, "is", path)
					} else {
						fmt.Println(statement+":", "not found")
					}
				}

			}
		default:
			{

				_, err := exec.LookPath(command)

				if err == nil {
					cmd := exec.Command(command, arr...)
					// fmt.Print(cmd)
					if doRedirectStderr {
						cmd.Stderr = file
					} else {
						cmd.Stderr = os.Stderr
					}
					if doRedirectStdout {
						cmd.Stdout = file
					} else {
						cmd.Stdout = os.Stdout
					}
					err := cmd.Run()

					if err != nil {
						// fmt.Println("Error in executing program")
					}
				} else {
					fmt.Println(command+":", "not found")
				}
			}
		}

	}
}
