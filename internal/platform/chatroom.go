package platform

import "fmt"

type Message struct {
	AuthorID string
	Content  string
	Tags     []string
}

type ChatRoom struct {
	platform *Platform
	messages []Message
}

func NewChatRoom(platform *Platform) *ChatRoom {
	return &ChatRoom{platform: platform}
}

func (c *ChatRoom) SendMessage(authorID, content string, tags []string) error {
	member, ok := c.platform.Member(authorID)
	if !ok {
		return fmt.Errorf("member %q not found", authorID)
	}
	if !member.IsLoggedIn() {
		return fmt.Errorf("member %q is not logged in", authorID)
	}

	message := Message{
		AuthorID: authorID,
		Content:  content,
		Tags:     append([]string(nil), tags...),
	}
	c.messages = append(c.messages, message)
	return nil
}

func (c *ChatRoom) Post(authorID, content string, tags []string) error {
	return c.SendMessage(authorID, content, tags)
}

func (c *ChatRoom) Messages() []Message {
	messages := make([]Message, len(c.messages))
	copy(messages, c.messages)
	return messages
}
