package platform

import "fmt"

type Platform struct {
	members   map[string]*Member
	order     []string
	chatRoom  *ChatRoom
	forum     *Forum
	broadcast *Broadcast
}

func NewPlatform() *Platform {
	platform := &Platform{
		members: make(map[string]*Member),
	}
	platform.chatRoom = NewChatRoom(platform)
	platform.forum = NewForum(platform)
	platform.broadcast = NewBroadcast(platform)
	return platform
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

func (p *Platform) Login(id string) error {
	member, ok := p.members[id]
	if !ok {
		return fmt.Errorf("member %q not found", id)
	}

	return member.Login()
}

func (p *Platform) Logout(id string) error {
	member, ok := p.members[id]
	if !ok {
		return fmt.Errorf("member %q not found", id)
	}

	return member.Logout()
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

func (p *Platform) ChatRoom() *ChatRoom {
	return p.chatRoom
}

func (p *Platform) Forum() *Forum {
	return p.forum
}

func (p *Platform) Broadcast() *Broadcast {
	return p.broadcast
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
