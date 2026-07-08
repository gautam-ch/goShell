package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// executeCommand orchestrates file redirection, pipes, and command execution
func (s *Shell) executeCommand(input string, args []string, ind int, doRedirectStderr, doRedirectStdout, doAppend bool) {

	limit := len(args)
	var file *os.File
	var err error

	// Handle File Redirection Setup
	if ind != 0 {
		for i, str := range args {
			if str == ">" || str == "1>" || str == "2>" {
				limit = i
				break
			}
		}
		fileName := args[limit+1]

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
			return
		}

		defer file.Close() //file close after execution
	}

	command := args[0]

	arr, flags, enableBackgroundJob, pipes := getFlags(limit, args)
	// arr := args[1:limit]
	//fmt.Println("args:",args)

	statement := strings.Join(arr, " ")
	//fmt.Println("statement:",statement)

	// If there are pipes, route to the pipe executor and exit early
	if len(pipes) > 0 {
		s.runPipe(pipes, args, flags, command)
		return
	}

	// Update History
	s.historyList = append(s.historyList, string(input))
	s.historyInd = len(s.historyList)

	// Main Execution Switch
	switch command {
	case "declare":
		{
			if len(flags) > 0 {

				switch flags[0] {
				case "-p":
					{
						value := s.mapShellVariable[arr[0]]

						if value == "" {

							fmt.Printf("declare: %s: not found\n", arr[0])

						} else {
							fmt.Printf("declare -- %s=\"%s\"\n", arr[0], s.mapShellVariable[arr[0]])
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

				s.mapShellVariable[variable] = arr[0][ind+1:]
			}
		}
	case "history":
		{

			if len(flags) > 0 {

				switch flags[0] {
				case "-a":
					{
						s.writeHistory(arr[0])
					}
				case "-w":
					{

						content := strings.Join(s.historyList, "\n")
						content = content + "\n"

						_, err := ReadWriteFile(arr[0], content, false, true)

						if err != nil {
							panic(err)
						}

					}
				case "-r":
					{
						s.readHistory(arr[0])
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
				ind = len(s.historyList) - limit + 1
			}

			for ind <= len(s.historyList) {
				hist := s.historyList[ind-1]
				fmt.Printf("\t%d  %s\n", ind, hist)
				ind++
			}

		}
	case "jobs":
		{
			sign := " "
			size := len(s.jobs)
			newJobs := s.jobs[:0]

			for i, job := range s.jobs {
				if i == size-1 {
					sign = "+"
				} else if i == size-2 {
					sign = "-"
				}
				if job.status[0] == 'R' {
					newJobs = append(newJobs, job)
					fmt.Printf("[%d]%s  %s%s\n", job.Id, sign, job.status, job.cmd)
				}
			}
			s.jobs = newJobs
		}
	case "complete":
		{
			size := len(flags)

			if size > 0 {
				switch flags[0] {

				case "-r":
					{
						delete(s.mapCompleteScripts, arr[0])

					}
				case "-C":
					{
						s.mapCompleteScripts[arr[1]] = append(s.mapCompleteScripts[arr[1]], arr[0])

					}
				case "-p":
					{
						scripts, ok := s.mapCompleteScripts[arr[0]]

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
			s.writeHistory(os.Getenv("HISTFILE"))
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
			_, ok := s.setBuiltIn[statement]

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
						Id:     s.nextJobID(),
						PID:    cmd.Process.Pid,
						cmd:    command + " " + statement,
						status: "Running                 ",
					}
					s.jobs = append(s.jobs, job)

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

func (s *Shell) runBuiltin(
	command, statement string,
	flags, arr []string,
	stdout, stderr io.Writer) (check bool) {

	check = true
	switch command {
	case "jobs":
		{
			sign := " "
			size := len(s.jobs)
			newJobs := s.jobs[:0]

			time.Sleep(10 * time.Millisecond)

			for i, job := range s.jobs {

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

			s.jobs = newJobs

		}
	case "complete":
		{
			size := len(flags)

			if size > 0 {
				switch flags[0] {

				case "-r":
					{
						delete(s.mapCompleteScripts, arr[0])

					}
				case "-C":
					{
						s.mapCompleteScripts[arr[1]] = append(s.mapCompleteScripts[arr[1]], arr[0])

					}
				case "-p":
					{
						scripts, ok := s.mapCompleteScripts[arr[0]]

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
			_, ok := s.setBuiltIn[statement]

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

func (s *Shell) runPipe(pipes []int, args, flags []string, command string) {
	size := len(pipes)
	pipes = append(pipes, len(args))
	var pipePrev io.ReadCloser

	var indPrev = 1
	var cmds []*exec.Cmd

	var err error

	for i, ind := range pipes {

		if _, ok := s.setBuiltIn[command]; ok {

			stageArgs := args[indPrev:ind]
			stageStatement := strings.Join(stageArgs, " ")

			if i != size {
				r, w := io.Pipe()
				pipePrev = r

				go func(cmd string, stmt string, a []string, w *io.PipeWriter) {
					s.runBuiltin(cmd, stmt, flags, a, w, os.Stderr)
					w.Close()
				}(command, stageStatement, stageArgs, w)

			} else {
				s.runBuiltin(command, stageStatement, flags, stageArgs, os.Stdout, os.Stderr)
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
