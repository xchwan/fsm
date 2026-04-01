package paser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/xchwan/fsm/internal/event"
)

type InputLine struct {
	LineNo int
	Raw    string
	Event  event.Event
}

type OutputLine struct {
	LineNo int
	Raw    string
}

type OutputMismatch struct {
	LineNo   int
	Expected string
	Actual   string
}

func (m OutputMismatch) Error() string {
	switch {
	case m.Expected == "":
		return fmt.Sprintf("line %d: unexpected output %q", m.LineNo, m.Actual)
	case m.Actual == "":
		return fmt.Sprintf("line %d: missing output, expected %q", m.LineNo, m.Expected)
	default:
		return fmt.Sprintf("line %d: expected %q, got %q", m.LineNo, m.Expected, m.Actual)
	}
}

func Parse(r io.Reader) ([]event.Event, error) {
	input, err := ParseInput(r)
	if err != nil {
		return nil, err
	}

	events := make([]event.Event, 0, len(input))
	for _, line := range input {
		events = append(events, line.Event)
	}

	return events, nil
}

func ParseInput(r io.Reader) ([]InputLine, error) {
	scanner := bufio.NewScanner(r)
	var lines []InputLine
	lineNo := 0

	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		event, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}

		lines = append(lines, InputLine{
			LineNo: lineNo,
			Raw:    line,
			Event:  event,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func ParseOutput(r io.Reader) ([]OutputLine, error) {
	scanner := bufio.NewScanner(r)
	var lines []OutputLine
	lineNo := 0

	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		lines = append(lines, OutputLine{
			LineNo: lineNo,
			Raw:    line,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func ParseInputFile(path string) ([]InputLine, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return ParseInput(file)
}

func ParseOutputFile(path string) ([]OutputLine, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return ParseOutput(file)
}

func CompareOutput(expected []OutputLine, actual []string) error {
	maxLines := len(expected)
	if len(actual) > maxLines {
		maxLines = len(actual)
	}

	for i := 0; i < maxLines; i++ {
		lineNo := i + 1
		var want string
		var got string

		if i < len(expected) {
			lineNo = expected[i].LineNo
			want = expected[i].Raw
		}
		if i < len(actual) {
			got = actual[i]
		}

		if want != got {
			return OutputMismatch{
				LineNo:   lineNo,
				Expected: want,
				Actual:   got,
			}
		}
	}

	return nil
}

func parseLine(line string) (event.Event, error) {
	if line == "[end]" {
		return event.End{}, nil
	}

	if !strings.HasPrefix(line, "[") {
		return nil, fmt.Errorf("invalid event prefix: %q", line)
	}

	endBracket := strings.Index(line, "]")
	if endBracket < 0 {
		return nil, fmt.Errorf("missing closing bracket: %q", line)
	}

	name := line[1:endBracket]
	payload := strings.TrimSpace(line[endBracket+1:])

	if strings.HasSuffix(name, " elapsed") {
		return parseElapsedEvent(name)
	}

	switch name {
	case "started":
		var e event.Started
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse started event: %w", err)
		}
		return e, nil
	case "login":
		var e event.Login
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse login event: %w", err)
		}
		return e, nil
	case "logout":
		var e event.Logout
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse logout event: %w", err)
		}
		return e, nil
	case "new message":
		var e event.Message
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse new message event: %w", err)
		}
		return e, nil
	case "new post":
		var e event.Post
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse new post event: %w", err)
		}
		return e, nil
	case "go broadcasting":
		var e event.GoBroadcasting
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse go broadcasting event: %w", err)
		}
		return e, nil
	case "stop broadcasting":
		var e event.StopBroadcasting
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse stop broadcasting event: %w", err)
		}
		return e, nil
	case "speak":
		var e event.Speak
		if err := decodePayload(payload, &e); err != nil {
			return nil, fmt.Errorf("parse speak event: %w", err)
		}
		return e, nil
	default:
		return nil, fmt.Errorf("unsupported event %q", name)
	}
}

func decodePayload(payload string, target any) error {
	if payload == "" {
		return fmt.Errorf("missing payload")
	}

	return json.Unmarshal([]byte(payload), target)
}

func parseElapsedEvent(name string) (event.Event, error) {
	parts := strings.Split(name, " ")
	if len(parts) != 3 || parts[2] != "elapsed" {
		return nil, fmt.Errorf("invalid elapsed event %q", name)
	}

	amount, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid elapsed amount %q", parts[0])
	}

	return event.Elapsed{
		Amount: amount,
		Unit:   parts[1],
	}, nil
}
