package psy

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// JsonParameters represents the parameters for structured output generations.
type JsonParameters struct {
	OutputFile string `json:"outputFile,omitzero"` // output file name
	SystemFile string `json:"systemFile,omitzero"` // system message file
	PromptFile string `json:"promptFile,omitzero"` // prompt template file
	AnswerFile string `json:"answerFile,omitzero"` // answer template file
	Model      string `json:"model,omitzero"`      // model ID
	MaxTokens  int64  `json:"maxTokens,omitzero"`  // max tokens to generate
}

// String produces a simple text display of the JsonParameters intended for console output.
func (p *JsonParameters) String() string {
	s := fmt.Sprintf("PsyCode JSON Parameters\nModel: %s\nMaxTokens: %d",
		p.Model, p.MaxTokens)
	if p.OutputFile != "" {
		s += "\nOutput File: " + p.OutputFile
	}
	if p.AnswerFile != "" {
		s += "\nAnswer File: " + p.AnswerFile
	}
	if p.PromptFile != "" {
		s += "\nPrompt File: " + p.PromptFile
	}
	if p.SystemFile != "" {
		s += "\nSystem File: " + p.SystemFile
	}
	s += "\n"
	return s
}

// CommandLine reproduces the command-line invocation for these JsonParameters
func (p *JsonParameters) CommandLine(cmd string) string {
	s := fmt.Sprintf("psycode json %s %s %s %s", cmd, p.OutputFile, p.AnswerFile, p.PromptFile)
	if p.SystemFile != "" {
		s += " " + p.SystemFile
	}
	s += fmt.Sprintf(" -t %d -m %s", p.MaxTokens, p.Model)
	return s
}

// Log writes these JsonParameters to a text file alongside the OutputFile.
func (p *JsonParameters) Log(cmd string) error {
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
