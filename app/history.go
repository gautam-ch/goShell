package main

import (
	"os"
	"strings"
)

// writeHistory saves the current session's history to the specified file
func (s *Shell) writeHistory(fileName string) {

	if fileName != "" {
		content := strings.Join(s.historyList[s.startHistoryInd:], "\n")
		content = content + "\n"

		_, err := ReadWriteFile(fileName, content, false, true)

		if err != nil {
			panic(err)
		}
		s.startHistoryInd = len(s.historyList)
	}
}

// readHistory loads previous command history from the specified file on startup
func (s *Shell) readHistory(fileName string) {

	if fileName != "" {
		data, err := ReadWriteFile(fileName, "", true, false)

		if err == nil {
			list := strings.Split(string(data), "\n")

			for _, hst := range list {
				if len(hst) > 0 {
					s.historyList = append(s.historyList, hst)
				}
			}
			s.startHistoryInd = len(s.historyList)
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
