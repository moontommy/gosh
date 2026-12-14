package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunBuiltinHelp(t *testing.T) {
	var stdout bytes.Buffer

	handled, err := runBuiltin([]string{"help"}, nil, &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("runBuiltin(help) returned an error: %v", err)
	}
	if !handled {
		t.Fatal("help was not handled as a built-in command")
	}

	output := stdout.String()
	for _, expected := range includeHelpSections() {
		if !strings.Contains(output, expected) {
			t.Errorf("help output does not contain %q", expected)
		}
	}
}

func TestRunBuiltinHelpForCommand(t *testing.T) {
	var stdout bytes.Buffer

	handled, err := runBuiltin([]string{"help", "set"}, nil, &stdout, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("runBuiltin(help set) returned an error: %v", err)
	}
	if !handled {
		t.Fatal("help set was not handled as a built-in command")
	}
	if !strings.Contains(stdout.String(), "set KEY VALUE") {
		t.Errorf("unexpected help set output: %q", stdout.String())
	}
}

func includeHelpSections() []string {
	return []string{
		"G0Sh - available commands",
		"Built-in commands:",
		"External commands:",
		"Variables:",
		"Pipelines:",
		"History:",
	}
}
