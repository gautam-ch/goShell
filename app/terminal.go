package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/term"
)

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

func (s *Shell) readInput() string {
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

						if s.historyInd > 0 {
							fmt.Printf("\r\033[K$ %s", s.historyList[s.historyInd-1])
							input = append(input[:0], s.historyList[s.historyInd-1]...)
							s.historyInd--
						}
					}
				case 'B':
					{

						if s.historyInd+1 < len(s.historyList) {
							fmt.Printf("\r\033[K$ %s", s.historyList[s.historyInd+1])
							input = append(input[:0], s.historyList[s.historyInd+1]...)
							s.historyInd++
						} else if s.historyInd+1 == len(s.historyList) {
							fmt.Printf("\r\033[K$ ")
							input = input[:0]
							s.historyInd++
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
				s.writeHistory(os.Getenv("HISTFILE"))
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
					scripts, ok := s.mapCompleteScripts[command]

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
