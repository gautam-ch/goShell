package main

import (
	// "bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

func writeHistory(fileName string) {

	if fileName != "" {
		content := strings.Join(historyList[startHistoryInd:], "\n")
		content = content + "\n"

		_, err := ReadWriteFile(fileName, content, false, true)

		if err != nil {
			panic(err)
		}
		startHistoryInd = len(historyList)
	}
}

func readHistory(fileName string) {

	if fileName != "" {
		data, err := ReadWriteFile(fileName, "", true, false)

		if err == nil {
			list := strings.Split(string(data), "\n")

			for _, hst := range list {
				if len(hst) > 0 {
					historyList = append(historyList, hst)
				}
			}
			startHistoryInd = len(historyList)
		} else {
			panic(err)
		}
	}
}

func ReadWriteFile(fileName, writeData string, read, append bool) (readData []byte, err error) {

	if read {
		readData, err = os.ReadFile(fileName)
	} else {
		if append {

			var file *os.File

			file, err = os.OpenFile(
				fileName,
				os.O_CREATE|os.O_WRONLY|os.O_APPEND,
				0644,
			)
			file.WriteString(writeData)

			defer file.Close()
		} else {
			err = os.WriteFile(fileName, []byte(writeData), 0644)
		}
	}
	return
}

func getFlags(limit int, args []string) (arr, flags []string, enableBackgroundJob bool, pipes []int) {

	if args[limit-1] == "&" {
		enableBackgroundJob = true
		limit--
	}
	for i := 1; i < limit; i++ {

		if args[i] == "|" {
			pipes = append(pipes, i)
		} else if strings.HasPrefix(args[i], "-") {
			flags = append(flags, args[i])
		} else {
			arr = append(arr, args[i])
		}
	}
	return
}

func splitPath(token string) (dir, base string, doAppendDir bool) {
	idx := strings.LastIndex(token, "/")

	if idx == -1 {
		return ".", token, false
	}

	return token[:idx+1], token[idx+1:], true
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
			if ch == '$' {

				endAt := ' '

				if i+1 < size && input[i+1] == '{' {
					endAt = '}'
					i++
				}

				var shellVar strings.Builder
				i++
				ch = input[i]
				for ch != byte(endAt) {
					shellVar.WriteByte(ch)
					i++
					if i == size {
						break
					}
					ch = input[i]
				}
				if mapShellVariable[shellVar.String()] != "" {
					currArg = currArg + mapShellVariable[shellVar.String()]
					if endAt == '}' && i+1 < size && input[i+1] == ' ' {
						args = append(args, currArg)
						currArg = ""
					} else if endAt == ' ' {
						args = append(args, currArg)
						currArg = ""
					}
				}
			} else {
				currArg = currArg + string(ch)
			}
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
	lastTokenIndexStart := 0
	changeTokenIndex := false
	var command string
	var prev string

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
		case 27:
			{
				//ESC
				os.Stdin.Read(buf)

				if buf[0] != '[' {
					continue
				}

				os.Stdin.Read(buf)

				switch buf[0] {
				case 'A':
					{

						if historyInd > 0 {
							fmt.Printf("\r\033[K$ %s", historyList[historyInd-1])
							input = append(input[:0], historyList[historyInd-1]...)
							historyInd--
						}
					}
				case 'B':
					{

						if historyInd+1 < len(historyList) {
							fmt.Printf("\r\033[K$ %s", historyList[historyInd+1])
							input = append(input[:0], historyList[historyInd+1]...)
							historyInd++
						} else if historyInd+1 == len(historyList) {
							fmt.Printf("\r\033[K$ ")
							input = input[:0]
							historyInd++
						}

					}
				}

			}
		case 127, '\b':
			{
				if len(input) > 0 {
					input = input[:len(input)-1]
					fmt.Printf("\b \b")
				}

			}
		case 3:
			{
				writeHistory(os.Getenv("HISTFILE"))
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
					fmt.Printf("\r$ %s", input)

					break
				}
				exeList = exeList[:0]
				match := false
				var str string
				commandCompletionMode := true
				copyInput := append([]byte(nil), input...)
				var dirs []string
				doAppendDir := false

				if lastTokenIndexStart == 0 {
					str = string(input)
				} else {
					str = string(input[lastTokenIndexStart:])
					commandCompletionMode = false
				}
				isStrEmpty := len(str) == 0

				scriptCompleteMode := false
				if command != "" {
					scripts, ok := mapCompleteScripts[command]

					if ok {

						for _, path := range scripts {
							// fmt.Println("complte",path,command,str,prev)
							if prev == "" {
								prev = command
							}
							fullLine := string(input)
							os.Setenv("COMP_LINE", fullLine)
							os.Setenv("COMP_POINT", strconv.Itoa(len(fullLine)))
							cmd := exec.Command(path, command, str, prev)

							out, err := cmd.Output()
							if err != nil {
								// no completions or command failed
								panic(err)
							}

							candidates := strings.Fields(string(out))

							for _, name := range candidates {

								if isStrEmpty || strings.HasPrefix(name, str) {

									exeList = append(exeList, name)

								}
							}
						}
						if len(exeList) > 0 {
							scriptCompleteMode = true
						}

					}
				}
				if !scriptCompleteMode && commandCompletionMode && strings.HasPrefix("echo", str) {

					copyInput = []byte{'e', 'c', 'h', 'o', ' '}

					match = true
				} else if !scriptCompleteMode && commandCompletionMode && strings.HasPrefix("exit", str) {
					copyInput = []byte{'e', 'x', 'i', 't', ' '}
					match = true
				} else {

					if commandCompletionMode {
						dirs = filepath.SplitList(os.Getenv("PATH"))
					} else if !scriptCompleteMode {
						dir, base, appendDir := splitPath(str)
						doAppendDir = appendDir

						str = base
						dirs = append(dirs, dir)
						// fmt.Println(str,dir)
					}

					dirMap := make(map[string]struct{})

					if !scriptCompleteMode {
						for _, path := range dirs {

							entries, err := os.ReadDir(path)
							if err != nil {
								continue
							}

							// fmt.Println(isStrEmpty,entries)

							for _, entry := range entries {

								name := entry.Name()
								isDir := entry.IsDir()

								if isStrEmpty || strings.HasPrefix(name, str) {

									if isDir {
										name = name + "/"
										dirMap[name] = struct{}{}
									}
									exeList = append(exeList, name)

								}
							}
						}
					}

					if size := len(exeList); size == 1 {
						minPrefix := exeList[0]
						// fmt.Println(minPrefix)
						_, ok := dirMap[minPrefix]
						if ok {
							copyInput = []byte(minPrefix)
						} else {
							copyInput = []byte(minPrefix + " ")
							changeTokenIndex = true
						}
						match = true

					} else if size > 1 {

						longestCommonPrefix := exeList[0]

						for i := 1; i < size; i++ {

							longestCommonPrefix = lcp(longestCommonPrefix, exeList[i])
						}
						copyInput = []byte(longestCommonPrefix)

						if longestCommonPrefix != str {
							match = true
						} else {
							multipleCompletionMode = true
						}
					}

				}

				if match {
					if commandCompletionMode {
						fmt.Printf("\r$ %s", copyInput)
					} else {
						if doAppendDir {
							input = append(input[:lastTokenIndexStart], []byte(dirs[0])...)
						} else {
							input = input[:lastTokenIndexStart]
						}
						copyInput = append(input, copyInput...)
						fmt.Printf("\r$ %s", copyInput)
					}
					input = append(input[:0], copyInput...)
				} else {
					fmt.Printf("\x07")
				}
			}
		default:
			{
				input = append(input, ch)
				fmt.Printf("%c", ch)

				if ch == ' ' {

					if command == "" {
						// fmt.Println("entered command")
						command = strings.TrimSpace(string(input[lastTokenIndexStart:]))
						// fmt.Println(command)

					} else if prev == "" {
						// fmt.Println("entered prev")
						prev = strings.TrimSpace(string(input[lastTokenIndexStart:]))
						//  fmt.Println("prev",prev)
					}
					lastTokenIndexStart = len(input)
					changeTokenIndex = true

				} else {
					if changeTokenIndex {
						lastTokenIndexStart = len(input) - 1
						changeTokenIndex = false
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

// map of complete builtin command scripts
var mapCompleteScripts map[string][]string

type Job struct {
	Id     int
	PID    int
	cmd    string
	status string
}

var jobs []*Job

func nextJobID() int {
	used := make(map[int]struct{})

	for _, job := range jobs {
		used[job.Id] = struct{}{}
	}

	id := 1
	for {
		if _, ok := used[id]; !ok {
			return id
		}
		id++
	}
}

func runBuiltin(
	command, statement string,
	flags, arr []string,
	stdout, stderr io.Writer) (check bool) {

	check = true
	switch command {
	case "jobs":
		{
			sign := " "
			size := len(jobs)
			newJobs := jobs[:0]

			for i, job := range jobs {

				if i == size-1 {
					sign = "+"
				} else if i == size-2 {
					sign = "-"
				}
				if job.status[0] == 'R' {
					newJobs = append(newJobs, job)
				}
				fmt.Fprintf(stdout, "[%d]%s  %s%s\n", job.Id, sign, job.status, job.cmd)
			}

			jobs = newJobs

		}
	case "complete":
		{
			size := len(flags)

			if size > 0 {
				switch flags[0] {

				case "-r":
					{
						delete(mapCompleteScripts, arr[0])

					}
				case "-C":
					{
						mapCompleteScripts[arr[1]] = append(mapCompleteScripts[arr[1]], arr[0])

					}
				case "-p":
					{
						scripts, ok := mapCompleteScripts[arr[0]]

						if ok {

							fmt.Fprintln(stdout, "complete -C", "'"+scripts[0]+"'", arr[0])

						} else {
							fmt.Fprintln(stdout, "complete:", statement+":", "no completion specification")
						}
					}
				}
			}
		}
	case "pwd":
		{
			path, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(stderr, "Error in getting pwd")
			}
			fmt.Fprintln(stdout, path)
		}

	case "echo":
		{
			fmt.Fprintln(stdout, statement)

		}
	case "type":
		{
			_, ok := setBuiltIn[statement]

			if ok {
				fmt.Fprintln(stdout, statement, "is a shell builtin")
			} else {
				path, err := exec.LookPath(statement)

				if err == nil {
					fmt.Fprintln(stdout, statement, "is", path)
				} else {
					fmt.Fprintln(stdout, statement+":", "not found")
				}
			}

		}
	default:
		{
			check = false
		}
	}
	return
}

func runPipe(pipes []int, args, flags []string, command string) {
	size := len(pipes)
	pipes = append(pipes, len(args))
	var pipePrev io.ReadCloser

	var indPrev = 1
	var cmds []*exec.Cmd

	var err error

	for i, ind := range pipes {

		if _, ok := setBuiltIn[command]; ok {

			stageArgs := args[indPrev:ind]
			stageStatement := strings.Join(stageArgs, " ")

			if i != size {
				r, w := io.Pipe()
				pipePrev = r

				go func(cmd string, stmt string, a []string, w *io.PipeWriter) {
					runBuiltin(cmd, stmt, flags, a, w, os.Stderr)
					w.Close()
				}(command, stageStatement, stageArgs, w)

			} else {
				runBuiltin(command, stageStatement, flags, stageArgs, os.Stdout, os.Stderr)
			}

			if i != size {
				indPrev = ind + 2
				command = args[ind+1]
			}

		} else {
			_, err = exec.LookPath(command)

			if err == nil {

				cmd := exec.Command(command, args[indPrev:ind]...)

				if pipePrev != nil {
					cmd.Stdin = pipePrev
				}
				if i != size {

					pipePrev, err = cmd.StdoutPipe()

					indPrev = ind + 2
					command = args[ind+1]
				} else {
					cmd.Stdout = os.Stdout
				}
				cmd.Stderr = os.Stderr
				cmds = append(cmds, cmd)
			} else {
				//error
				panic(err)
			}

		}
	}

	for _, cmd := range cmds {
		cmd.Start()
	}

	for _, cmd := range cmds {
		cmd.Wait()
	}
}

var setBuiltIn map[string]struct{}
var mapShellVariable map[string]string

var historyList []string
var historyInd int
var startHistoryInd int

func main() {

	mapCompleteScripts = make(map[string][]string)
	mapShellVariable = make(map[string]string)

	//set of builtin command
	setBuiltIn = make(map[string]struct{})
	setBuiltIn["echo"] = struct{}{}
	setBuiltIn["type"] = struct{}{}
	setBuiltIn["exit"] = struct{}{}
	setBuiltIn["pwd"] = struct{}{}
	setBuiltIn["cd"] = struct{}{}
	setBuiltIn["complete"] = struct{}{}
	setBuiltIn["jobs"] = struct{}{}
	setBuiltIn["history"] = struct{}{}
	setBuiltIn["declare"] = struct{}{}

	//read history on startup
	readHistory(os.Getenv("HISTFILE"))

	for {
		newJobs := jobs[:0]
		size := len(jobs)
		time.Sleep(10 * time.Millisecond)

		for i, job := range jobs {
			sign := " "
			if i == size-1 {
				sign = "+"
			} else if i == size-2 {
				sign = "-"
			}
			if job.status[0] == 'R' {
				newJobs = append(newJobs, job)
			} else {
				fmt.Printf("[%d]%s  %s%s\n", job.Id, sign, job.status, job.cmd)
			}
		}

		jobs = newJobs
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

		arr, flags, enableBackgroundJob, pipes := getFlags(limit, args)
		// arr := args[1:limit]
		//fmt.Println("args:",args)

		statement := strings.Join(arr, " ")
		//fmt.Println("statement:",statement)

		if len(pipes) > 0 {
			runPipe(pipes, args, flags, command)
			continue
		}

		historyList = append(historyList, string(input))
		historyInd = len(historyList)

		switch command {
		case "declare":
			{
				if len(flags) > 0 {

					switch flags[0] {
					case "-p":
						{
							value := mapShellVariable[arr[0]]

							if value == "" {

								fmt.Printf("declare: %s: not found\n", arr[0])

							} else {
								fmt.Printf("declare -- %s=\"%s\"\n", arr[0], mapShellVariable[arr[0]])
							}
						}
					}
				} else {

					ind := strings.LastIndex(arr[0], "=")

					variable := arr[0][0:ind]
					re := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

					if !(((variable[0] >= 'a' && variable[0] <= 'z') || (variable[0] >= 'A' && variable[0] <= 'Z') || variable[0] == '_') && re.MatchString(variable)) {
						fmt.Printf("declare: `%s': not a valid identifier\n", arr[0])
						break
					}

					mapShellVariable[variable] = arr[0][ind+1:]
				}
			}
		case "history":
			{

				if len(flags) > 0 {

					switch flags[0] {
					case "-a":
						{
							writeHistory(arr[0])
						}
					case "-w":
						{

							content := strings.Join(historyList, "\n")
							content = content + "\n"

							_, err := ReadWriteFile(arr[0], content, false, true)

							if err != nil {
								panic(err)
							}

						}
					case "-r":
						{
							readHistory(arr[0])
						}
					}

					break
				}

				ind := 1
				if len(arr) > 0 {
					limit, er := strconv.Atoi(arr[0])

					if er != nil {
						panic(er)
					}
					ind = len(historyList) - limit + 1
				}

				for ind <= len(historyList) {
					hist := historyList[ind-1]
					fmt.Printf("\t%d  %s\n", ind, hist)
					ind++
				}

			}
		case "jobs":
			{
				sign := " "
				size := len(jobs)
				newJobs := jobs[:0]
				time.Sleep(10 * time.Millisecond)

				for i, job := range jobs {

					if i == size-1 {
						sign = "+"
					} else if i == size-2 {
						sign = "-"
					}
					if job.status[0] == 'R' {
						newJobs = append(newJobs, job)
					}
					fmt.Printf("[%d]%s  %s%s\n", job.Id, sign, job.status, job.cmd)
				}

				jobs = newJobs
			}
		case "complete":
			{
				size := len(flags)

				if size > 0 {
					switch flags[0] {

					case "-r":
						{
							delete(mapCompleteScripts, arr[0])

						}
					case "-C":
						{
							mapCompleteScripts[arr[1]] = append(mapCompleteScripts[arr[1]], arr[0])

						}
					case "-p":
						{
							scripts, ok := mapCompleteScripts[arr[0]]

							if ok {

								fmt.Println("complete -C", "'"+scripts[0]+"'", arr[0])

							} else {
								fmt.Println("complete:", statement+":", "no completion specification")
							}
						}
					}
				}
			}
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
				writeHistory(os.Getenv("HISTFILE"))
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
					var err error
					if enableBackgroundJob {

						err = cmd.Start()

						job := &Job{
							Id:     nextJobID(),
							PID:    cmd.Process.Pid,
							cmd:    command + " " + statement,
							status: "Running                 ",
						}
						jobs = append(jobs, job)

						go func(job *Job) {
							_ = cmd.Wait()

							job.status = "Done                    "

						}(job)

						fmt.Printf("[%d] %d\n", job.Id, job.PID)

					} else {
						err = cmd.Run()
					}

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
