package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestScriptGeneration(t *testing.T) {
	os.Remove("setup")
	cmd := exec.Command("go", "run", ".")
	cmd.Stdin = strings.NewReader("test@example.com\n\n") // Simulate email and Enter for gitconfig
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Program failed: %v\nOutput: %s", err, string(output))
	}
	expectedFile := "setup-darwin"
	expectedData, err := os.ReadFile("testdata/expected/" + expectedFile)
	if err != nil {
		t.Fatalf("Error %s: %v", expectedFile, err)
	}
	generatedData, err := os.ReadFile("setup")
	if err != nil {
		t.Fatalf("Could not read generated script: %v", err)
	}
	if string(generatedData) != string(expectedData) {
		t.Errorf("Generated script does not match expected.\nExpected:\n%s\nGot:\n%s", string(expectedData), string(generatedData))
	}
}
