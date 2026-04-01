package event

type Post struct {
	ID       string   `json:"id"`
	AuthorID string   `json:"authorId"`
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	Tags     []string `json:"tags"`
}

func (e Post) Name() string {
	return "new post"
}
