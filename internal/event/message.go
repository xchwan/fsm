package event

type Message struct {
	AuthorID string   `json:"authorId"`
	Content  string   `json:"content"`
	Tags     []string `json:"tags"`
}

func (e Message) Name() string {
	return "new message"
}
