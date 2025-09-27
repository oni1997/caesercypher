package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"caesarcypher/internal/handlers"
)

func main() {
	demo := flag.Bool("demo", false, "Use the challenge text automatically")
	flag.Parse()

	var ciphertext string

	if *demo {
		ciphertext = `Nzyrclefwletzyd zy nclnvtyr esp Zneznz LT
nslwwpyrp - txacpddtgp aczmwpx-dzwgtyr!
Hp lcp ly LT Tyyzgletzy Defotz esle spwad
eplxd efcyc mzwo LT topld tyez glwflmwp,
fdlmwp, lyo dnlwlmwp aczofned. Dpyo jzfcc
NG lyo dzwfetzy nzop ez yzwly@zneznz.lt.
Wpe'd mftwo dzxpestyr pieclzcotylcj
ezrpespc!`
	} else {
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

		ciphertext = strings.Join(lines, "\n")
	}

	decoder := handlers.NewDecoder()
	display := handlers.NewDisplayHandler()

	analysis := decoder.TryAllShifts(ciphertext)
	display.ShowCompleteAnalysis(analysis)
}
