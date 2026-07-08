package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Job struct {
	Id     int
	PID    int
	cmd    string
	status string
}

type Shell struct {
	mapCompleteScripts map[string][]string // map of complete builtin command scripts
	setBuiltIn         map[string]struct{} //set of builtin commands
	mapShellVariable   map[string]string   //map of shell variable using 'declare' command

	jobs []*Job

	historyList     []string
	historyInd      int
	startHistoryInd int
}

func NewShell() *Shell {
	s := &Shell{
		mapCompleteScripts: make(map[string][]string),
		setBuiltIn:         make(map[string]struct{}),
		mapShellVariable:   make(map[string]string),

		jobs:        make([]*Job, 0),
		historyList: make([]string, 0),
	}

	//set of builtin command
	builtInCmds := []string{"echo", "type", "exit", "pwd", "cd", "complete", "jobs", "history", "declare"}

	//Initialize built-in Commands
	for _, cmd := range builtInCmds {
		s.setBuiltIn[cmd] = struct{}{}
	}

	return s

}

func (s *Shell) Run() {

	//read history on startup
	s.readHistory(os.Getenv("HISTFILE"))

	for {

		s.cleanupJobs()

		fmt.Print("$ ")

		input := s.readInput()
		// fmt.Println("input:",input)

		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		// Parse the input
		args, ind, doRedirectStderr, doRedirectStdout, doAppend := s.parse(input)

		if len(args) == 0 {
			continue
		}

		s.executeCommand(input, args, ind, doRedirectStderr, doRedirectStdout, doAppend)

	}

}

func (s *Shell) cleanupJobs() {
	newJobs := s.jobs[:0]
	size := len(s.jobs)
	time.Sleep(10 * time.Millisecond)

	for i, job := range s.jobs {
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

	s.jobs = newJobs
}

func (s *Shell) nextJobID() int {
	used := make(map[int]struct{})

	for _, job := range s.jobs {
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
