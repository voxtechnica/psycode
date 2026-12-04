package psy

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// TextParameters represents the parameters for text prompts and completions.
type TextParameters struct {
	OutputFile     string    `json:"outputFile,omitzero"`     // output file name
	SystemFile     string    `json:"systemFile,omitzero"`     // system message file
	PromptFile     string    `json:"promptFile,omitzero"`     // prompt template file
	QuestionFile   string    `json:"questionFile,omitzero"`   // question template file
	QuestionField  string    `json:"questionField,omitzero"`  // question field name
	QuestionID     string    `json:"questionID,omitzero"`     // question ID
	AnswerFile     string    `json:"answerFile,omitzero"`     // answer template file
	AnswerID       string    `json:"answerID,omitzero"`       // answer ID
	CategoryField  string    `json:"categoryField,omitzero"`  // category field name
	CategorySelect Selection `json:"categorySelect,omitzero"` // category selection
	CategoryTerms  []string  `json:"categoryTerms,omitzero"`  // category terms
	ScoreField     string    `json:"scoreField,omitzero"`     // score field name
	ScoreSelect    Selection `json:"scoreSelect,omitzero"`    // score selection
	Model          string    `json:"model,omitzero"`          // model ID
	MaxTokens      int64     `json:"maxTokens,omitzero"`      // max tokens to generate
}

// String produces a simple text display of the TextParameters intended for console output.
func (p *TextParameters) String() string {
	s := fmt.Sprintf("PsyCode Text Parameters\nModel: %s\nMaxTokens: %d",
		p.Model, p.MaxTokens)
	if p.OutputFile != "" {
		s += "\nOutput File: " + p.OutputFile
	}
	if p.SystemFile != "" {
		s += "\nSystem File: " + p.SystemFile
	}
	if p.PromptFile != "" {
		s += "\nPrompt File: " + p.PromptFile
	}
	if p.QuestionFile != "" {
		s += "\nQuestion File: " + p.QuestionFile
	}
	if p.QuestionField != "" {
		s += "\nQuestion Field: " + p.QuestionField
	}
	if p.QuestionID != "" {
		s += "\nQuestion ID: " + p.QuestionID
	}
	if p.AnswerFile != "" {
		s += "\nAnswer File: " + p.AnswerFile
	}
	if p.AnswerID != "" {
		s += "\nAnswer ID: " + p.AnswerID
	}
	if p.CategorySelect.IsValid() {
		s += "\nCategory Selection: " + p.CategorySelect.String()
	}
	if p.CategoryField != "" && p.CategorySelect.IsSingle() {
		s += "\nCategory Field: " + p.CategoryField
	}
	if len(p.CategoryTerms) != 0 && p.CategorySelect != None {
		s += "\nCategory Terms: " + strings.Join(p.CategoryTerms, ", ")
	}
	if p.ScoreSelect.IsValid() {
		s += "\nScore Selection: " + p.ScoreSelect.String()
	}
	if p.ScoreField != "" && p.ScoreSelect != None {
		s += "\nScore Field: " + p.ScoreField
	}
	s += "\n"
	return s
}

// CommandLine reproduces the command-line invocation for these TextParameters
func (p *TextParameters) CommandLine(cmd string) string {
	s := fmt.Sprintf("psycode text %s %s %s %s %s",
		cmd, p.OutputFile, p.PromptFile, p.SystemFile, p.AnswerFile)
	if p.QuestionFile != "" {
		s += " " + p.QuestionFile
		if p.QuestionField != "" {
			s += " -q " + p.QuestionField
		}
		if p.QuestionID != "" {
			s += " -Q " + p.QuestionID
		}
	}
	if p.ScoreSelect != None {
		s += " -S " + p.ScoreSelect.String()
		if p.ScoreField != "" {
			s += " -s " + p.ScoreField
		}
	}
	if p.CategorySelect != None {
		s += " -C " + p.CategorySelect.String()
		if p.CategoryField != "" && p.CategorySelect.IsSingle() {
			s += " -c " + p.CategoryField
		}
		if len(p.CategoryTerms) != 0 {
			s += " -T " + strings.Join(p.CategoryTerms, ",")
		}
	}
	s += fmt.Sprintf(" -t %d -m %s", p.MaxTokens, p.Model)
	return s
}

// Log writes these TextParameters to a text file alongside the OutputFile.
func (p *TextParameters) Log(cmd string) error {
	if p.OutputFile == "" {
		return fmt.Errorf("log parameters: OutputFile required")
	}

	// Place the log file alongside the OutputFile,
	// with the same name and a different extension.
	logFile := strings.TrimSuffix(p.OutputFile, ".csv")
	logFile = strings.TrimSuffix(logFile, ".CSV") + ".log"

	// Open the file in append mode, creating it if it doesn't exist
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("log parameters %s: %w", logFile, err)
	}
	defer f.Close()

	// Generate the log file output
	s := "---------------------\n"
	s += (time.Now()).Format(time.DateTime) + "\n"
	s += p.CommandLine(cmd) + "\n"
	s += "---------------------\n"
	s += p.String()

	// Append parameters to the log file for this run
	if _, err := f.WriteString(s); err != nil {
		return fmt.Errorf("log parameters %s: %w", logFile, err)
	}
	return nil
}
