package test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xchwan/fsm/internal/paser"
)

func TestTestcasesReportMismatch(t *testing.T) {
	files, err := filepath.Glob("testcases/**/*.in")
	if err != nil {
		t.Fatalf("glob testcase inputs: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("expected testcase inputs")
	}

	for _, inputPath := range files {
		inputPath := inputPath
		t.Run(strings.TrimPrefix(inputPath, "testcases/"), func(t *testing.T) {
			inputLines, err := paser.ParseInputFile(inputPath)
			if err != nil {
				t.Fatalf("parse input %s: %v", inputPath, err)
			}

			events := make([]paser.Event, 0, len(inputLines))
			for _, line := range inputLines {
				events = append(events, line.Event)
			}

			var actual bytes.Buffer
			runner := paser.NewRunner(&actual)
			for _, event := range events {
				if err := runner.Apply(event); err != nil {
					t.Fatalf("apply input %s: %v", inputPath, err)
				}
			}
			logs, err := paser.ParseOutput(&actual)
			if err != nil {
				t.Fatalf("parse actual output for %s: %v", inputPath, err)
			}

			actualLines := make([]string, 0, len(logs))
			for _, line := range logs {
				actualLines = append(actualLines, line.Raw)
			}

			outputPath := inputPath[:len(inputPath)-len(".in")] + ".out"
			expected, err := paser.ParseOutputFile(outputPath)
			if err != nil {
				t.Fatalf("read output %s: %v", outputPath, err)
			}

			if err := paser.CompareOutput(expected, actualLines); err != nil {
				t.Fatalf(
					"testcase mismatch\ninput: %s\noutput: %s\nerror: %v\nactual:\n%s",
					inputPath,
					outputPath,
					err,
					strings.Join(actualLines, "\n"),
				)
			}
		})
	}
}
