package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"caesarcypher/internal/handlers"
)

func main() {
	fmt.Println("🔓 Caesar Cipher Decoder")
	fmt.Println("========================")
	fmt.Println("Enter the encrypted text (press Ctrl+D when done, or Enter on empty line):")

	scanner := bufio.NewScanner(os.Stdin)
	var lines []string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break // Single empty line ends input
		}
		lines = append(lines, line)
	}

	if len(lines) == 0 {
		fmt.Println("No input provided")
		return
	}

	ciphertext := strings.Join(lines, "\n")

	decoder := handlers.NewDecoder()
	display := handlers.NewDisplayHandler()

	analysis := decoder.TryAllShifts(ciphertext)
	display.ShowCompleteAnalysis(analysis)
}
