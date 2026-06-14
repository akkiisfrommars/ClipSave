package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/atotto/clipboard"
)

const historyFile = "clipboard_history.txt"

func main() {
	fmt.Println("Clipboard manager started. Monitoring clipboard...")
	var lastContent string

	for {
		content := clipboard.ReadAl l()
		if content != lastContent {
			log.Printf("Clipboard content changed: %s\n", truncateString(content, 50))
			saveToHistory(content)
			lastContent = content
		}
		time.Sleep(1 * time.Second)
	}
}

func saveToHistory(content string) {
	file, err := os.OpenFile(historyFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("Error opening history file: %v\n", err)
			return
		}
	defer file.Close()

	writer := bufio.NewWriter(file)
	_, err = writer.WriteString(fmt.Sprintf("%s: %s\n", time.Now().Format(time.RFC3339), content))
		if err != nil {
			log.Printf("Error writing to history file: %v\n", err)
			return
		}
	writer.Flush()
}

func truncateString(str string, length int) string {
	if len(str) <= length {
		return str
	}
	return strings.TrimSuffix(str[:length], " ") + "..."
}
