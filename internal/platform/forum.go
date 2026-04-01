package platform

import "fmt"

type Post struct {
	ID       string
	AuthorID string
	Title    string
	Content  string
	Tags     []string
	Comments []Comment
}

type Comment struct {
	AuthorID string
	Content  string
	Tags     []string
}

type Forum struct {
	platform *Platform
	posts    []Post
}

func NewForum(platform *Platform) *Forum {
	return &Forum{platform: platform}
}

func (f *Forum) CreatePost(id, authorID, title, content string, tags []string) error {
	member, ok := f.platform.Member(authorID)
	if !ok {
		return fmt.Errorf("member %q not found", authorID)
	}
	if !member.IsLoggedIn() {
		return fmt.Errorf("member %q is not logged in", authorID)
	}

	post := Post{
		ID:       id,
		AuthorID: authorID,
		Title:    title,
		Content:  content,
		Tags:     append([]string(nil), tags...),
		Comments: nil,
	}
	f.posts = append(f.posts, post)
	return nil
}

func (f *Forum) AddComment(postID, authorID, content string, tags []string) error {
	member, ok := f.platform.Member(authorID)
	if !ok {
		return fmt.Errorf("member %q not found", authorID)
	}
	if !member.IsLoggedIn() {
		return fmt.Errorf("member %q is not logged in", authorID)
	}

	for i := range f.posts {
		if f.posts[i].ID != postID {
			continue
		}

		f.posts[i].Comments = append(f.posts[i].Comments, Comment{
			AuthorID: authorID,
			Content:  content,
			Tags:     append([]string(nil), tags...),
		})
		return nil
	}

	return fmt.Errorf("post %q not found", postID)
}

func (f *Forum) Posts() []Post {
	posts := make([]Post, len(f.posts))
	for i, post := range f.posts {
		postCopy := post
		postCopy.Tags = append([]string(nil), post.Tags...)
		postCopy.Comments = append([]Comment(nil), post.Comments...)
		posts[i] = postCopy
	}
	return posts
}
