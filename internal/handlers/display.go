// Package handlers contains display and formatting logic
package handlers

import (
	"fmt"
	"strings"

	"caesarcypher/internal/models"
)

type DisplayHandler struct{}

func NewDisplayHandler() *DisplayHandler {
	return &DisplayHandler{}
}

func (dh *DisplayHandler) ShowHeader() {
	fmt.Println("Caesar Cipher Decoder")
	fmt.Println("========================")
	fmt.Println()
}

func (dh *DisplayHandler) ShowAllResults(analysis *models.DecryptionAnalysis) {
	fmt.Println("Trying all possible shifts:")
	fmt.Println()

	for _, result := range analysis.Results {
		firstLine := strings.Split(result.DecodedText, "\n")[0]
		if len(firstLine) > 60 {
			firstLine = firstLine[:60] + "..."
		}
		fmt.Printf("Shift %2d (score: %3d): %s\n", result.Shift, result.Score, firstLine)
	}
}

func (dh *DisplayHandler) ShowBestResult(bestResult models.DecryptionResult) {
	fmt.Println()
	fmt.Println("=" + strings.Repeat("=", 60))
	fmt.Printf("Best guess (shift %d, score: %d):\n", bestResult.Shift, bestResult.Score)
	fmt.Println("=" + strings.Repeat("=", 60))
	fmt.Println()
	fmt.Println(bestResult.DecodedText)
	fmt.Println()
}

func (dh *DisplayHandler) ShowCompleteAnalysis(analysis *models.DecryptionAnalysis) {
	dh.ShowHeader()
	dh.ShowAllResults(analysis)
	dh.ShowBestResult(analysis.BestResult)
}

func (dh *DisplayHandler) ShowSummary(analysis *models.DecryptionAnalysis) {
	fmt.Printf("Decrypted with shift %d (score: %d)\n",
		analysis.BestResult.Shift, analysis.BestResult.Score)
	fmt.Println(analysis.BestResult.DecodedText)
}