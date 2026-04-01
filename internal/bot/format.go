package bot

import (
	"fmt"
	"strings"
)

func formatChat(authorID, content string, tags []string) string {
	if len(tags) == 0 {
		return fmt.Sprintf("💬 %s: %s", authorID, content)
	}
	mentions := make([]string, 0, len(tags))
	for _, tag := range tags {
		mentions = append(mentions, "@"+tag)
	}
	return fmt.Sprintf("💬 %s: %s %s", authorID, content, strings.Join(mentions, ", "))
}

func formatPost(authorID, title, content string, tags []string) string {
	line := fmt.Sprintf("%s: 【%s】%s", authorID, title, content)
	if len(tags) == 0 {
		return line
	}
	mentions := make([]string, 0, len(tags))
	for _, tag := range tags {
		mentions = append(mentions, "@"+tag)
	}
	return line + " " + strings.Join(mentions, ", ")
}

func formatBroadcastStart(speakerID string) string {
	return fmt.Sprintf("📢 %s is broadcasting...", speakerID)
}

func formatSpeak(speakerID, content string) string {
	return fmt.Sprintf("📢 %s: %s", speakerID, content)
}

func formatBroadcastStop(speakerID string) string {
	return fmt.Sprintf("📢 %s stop broadcasting", speakerID)
}

func formatElapsed(amount int, unit string) string {
	return fmt.Sprintf("🕑 %d %s elapsed...", amount, unit)
}
