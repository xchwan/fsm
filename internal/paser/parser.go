package paser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Event interface {
	Name() string
}

type InputLine struct {
	LineNo int
	Raw    string
	Event  Event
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

type StartedEvent struct {
	Time  string `json:"time"`
	Quota int    `json:"quota"`
}

func (e StartedEvent) Name() string {
	return "started"
}

type LoginEvent struct {
	UserID  string `json:"userId"`
	IsAdmin bool   `json:"isAdmin"`
}

func (e LoginEvent) Name() string {
	return "login"
}

type LogoutEvent struct {
	UserID string `json:"userId"`
}

func (e LogoutEvent) Name() string {
	return "logout"
}

type EndEvent struct{}

func (e EndEvent) Name() string {
	return "end"
}

type MessageEvent struct {
	AuthorID string   `json:"authorId"`
	Content  string   `json:"content"`
	Tags     []string `json:"tags"`
}

func (e MessageEvent) Name() string {
	return "new message"
}

type PostEvent struct {
	ID       string   `json:"id"`
	AuthorID string   `json:"authorId"`
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	Tags     []string `json:"tags"`
}

func (e PostEvent) Name() string {
	return "new post"
}

type ElapsedEvent struct {
	Amount int
	Unit   string
}

func (e ElapsedEvent) Name() string {
	return "elapsed"
}

type GoBroadcastingEvent struct {
	SpeakerID string `json:"speakerId"`
}

func (e GoBroadcastingEvent) Name() string {
	return "go broadcasting"
}

type StopBroadcastingEvent struct {
	SpeakerID string `json:"speakerId"`
}

func (e StopBroadcastingEvent) Name() string {
	return "stop broadcasting"
}

type SpeakEvent struct {
	SpeakerID string `json:"speakerId"`
	Content   string `json:"content"`
}

func (e SpeakEvent) Name() string {
	return "speak"
}

func Parse(r io.Reader) ([]Event, error) {
	input, err := ParseInput(r)
	if err != nil {
		return nil, err
	}

	events := make([]Event, 0, len(input))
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

func parseLine(line string) (Event, error) {
	if line == "[end]" {
		return EndEvent{}, nil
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
		var event StartedEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse started event: %w", err)
		}
		return event, nil
	case "login":
		var event LoginEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse login event: %w", err)
		}
		return event, nil
	case "logout":
		var event LogoutEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse logout event: %w", err)
		}
		return event, nil
	case "new message":
		var event MessageEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse new message event: %w", err)
		}
		return event, nil
	case "new post":
		var event PostEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse new post event: %w", err)
		}
		return event, nil
	case "go broadcasting":
		var event GoBroadcastingEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse go broadcasting event: %w", err)
		}
		return event, nil
	case "stop broadcasting":
		var event StopBroadcastingEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse stop broadcasting event: %w", err)
		}
		return event, nil
	case "speak":
		var event SpeakEvent
		if err := decodePayload(payload, &event); err != nil {
			return nil, fmt.Errorf("parse speak event: %w", err)
		}
		return event, nil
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

func parseElapsedEvent(name string) (Event, error) {
	parts := strings.Split(name, " ")
	if len(parts) != 3 || parts[2] != "elapsed" {
		return nil, fmt.Errorf("invalid elapsed event %q", name)
	}

	amount, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid elapsed amount %q", parts[0])
	}

	return ElapsedEvent{
		Amount: amount,
		Unit:   parts[1],
	}, nil
}
