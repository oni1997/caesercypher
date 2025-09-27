package models

type DecryptionResult struct {
	Shift       int
	DecodedText string
	Score       int
}

type DecryptionAnalysis struct {
	OriginalText string
	Results      []DecryptionResult
	BestResult   DecryptionResult
}

func NewDecryptionAnalysis(originalText string) *DecryptionAnalysis {
	return &DecryptionAnalysis{
		OriginalText: originalText,
		Results:      make([]DecryptionResult, 0, 25),
	}
}

func (da *DecryptionAnalysis) AddResult(result DecryptionResult) {
	da.Results = append(da.Results, result)
	
	if result.Score > da.BestResult.Score {
		da.BestResult = result
	}
}

func (da *DecryptionAnalysis) GetResultByShift(shift int) *DecryptionResult {
	for _, result := range da.Results {
		if result.Shift == shift {
			return &result
		}
	}
	return nil
}