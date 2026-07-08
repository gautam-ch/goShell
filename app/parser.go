package main

import "strings"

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

func (s *Shell) parse(input string) (args []string, ind int, doRedirectStderr, doRedirectStdout, doAppend bool) {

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
				if s.mapShellVariable[shellVar.String()] != "" {
					currArg = currArg + s.mapShellVariable[shellVar.String()]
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
