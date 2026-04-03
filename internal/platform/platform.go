package platform

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot"
)

type Platform struct {
	members   map[string]*Member
	order     []string
	chatRoom  *ChatRoom
	forum     *Forum
	broadcast *Broadcast
	bot       *bot.Bot
}

func NewPlatform() *Platform {
	p := &Platform{
		members: make(map[string]*Member),
	}
	p.chatRoom = NewChatRoom(p)
	p.forum = NewForum(p)
	p.broadcast = NewBroadcast(p)
	p.bot = bot.New(p, 0)
	return p
}

func (p *Platform) AddMember(id string, isAdmin ...bool) (*Member, error) {
	if _, exists := p.members[id]; exists {
		return nil, fmt.Errorf("member %q already exists", id)
	}

	admin := false
	if len(isAdmin) > 0 {
		admin = isAdmin[0]
	}

	member := NewMember(id, admin)
	p.members[id] = member
	p.order = append(p.order, id)
	return member, nil
}

func (p *Platform) Member(id string) (*Member, bool) {
	member, ok := p.members[id]
	return member, ok
}

func (p *Platform) LoggedInCount() int {
	count := 0
	for _, member := range p.members {
		if member.IsLoggedIn() {
			count++
		}
	}
	return count
}

func (p *Platform) MembersInLoginOrder() []*Member {
	members := make([]*Member, 0, len(p.order))
	for _, id := range p.order {
		member, ok := p.members[id]
		if ok {
			members = append(members, member)
		}
	}
	return members
}

func (p *Platform) ChatRoom() *ChatRoom  { return p.chatRoom }
func (p *Platform) Forum() *Forum        { return p.forum }
func (p *Platform) Broadcast() *Broadcast { return p.broadcast }

// bot.PlatformContext implementation

func (p *Platform) MemberIsAdmin(userID string) bool {
	member, ok := p.Member(userID)
	return ok && member.IsAdmin()
}

func (p *Platform) BroadcastActive() bool {
	return p.broadcast.ActiveSpeaker() != ""
}

func (p *Platform) OnlineMentions() []string {
	mentions := []string{}
	for _, member := range p.MembersInLoginOrder() {
		if member.IsLoggedIn() {
			mentions = append(mentions, "@"+member.ID())
		}
	}
	return mentions
}

func (p *Platform) OnlineCount() int {
	return p.LoggedInCount() + 1
}

// Combined platform + bot operations

func (p *Platform) SetQuota(quota int) {
	p.bot.SetQuota(quota)
}

func (p *Platform) EnsureMember(userID string, isAdmin bool) error {
	if _, exists := p.Member(userID); exists {
		return nil
	}
	_, err := p.AddMember(userID, isAdmin)
	return err
}

func (p *Platform) Login(userID string) ([]string, error) {
	member, ok := p.members[userID]
	if !ok {
		return nil, fmt.Errorf("member %q not found", userID)
	}
	if err := member.Login(); err != nil {
		return nil, err
	}
	return p.bot.OnLogin(userID), nil
}

func (p *Platform) Logout(userID string) ([]string, error) {
	member, ok := p.members[userID]
	if !ok {
		return nil, fmt.Errorf("member %q not found", userID)
	}
	if err := member.Logout(); err != nil {
		return nil, err
	}
	return p.bot.OnLogout(userID), nil
}

func (p *Platform) SendMessage(authorID, content string, tags []string) ([]string, error) {
	if err := p.chatRoom.SendMessage(authorID, content, tags); err != nil {
		return nil, err
	}
	return p.bot.OnMessage(authorID, content, tags), nil
}

func (p *Platform) CreatePost(id, authorID, title, content string, tags []string) ([]string, error) {
	if err := p.forum.CreatePost(id, authorID, title, content, tags); err != nil {
		return nil, err
	}
	return p.bot.OnPost(id, authorID, title, content, tags), nil
}

func (p *Platform) GoBroadcasting(speakerID string) ([]string, error) {
	if err := p.broadcast.GoBroadcasting(speakerID); err != nil {
		return nil, err
	}
	return p.bot.OnGoBroadcasting(speakerID), nil
}

func (p *Platform) StopBroadcasting(speakerID string) ([]string, error) {
	if err := p.broadcast.StopBroadcasting(speakerID); err != nil {
		return nil, err
	}
	return p.bot.OnStopBroadcasting(speakerID), nil
}

func (p *Platform) Speak(speakerID, content string) ([]string, error) {
	if err := p.broadcast.Speak(speakerID, content); err != nil {
		return nil, err
	}
	return p.bot.OnSpeak(speakerID, content), nil
}

func (p *Platform) Elapsed(amount int, unit string) ([]string, error) {
	return p.bot.OnElapsed(amount, unit), nil
}
