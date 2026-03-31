package platform

import "fmt"

type Platform struct {
	members map[string]*Member
}

func NewPlatform() *Platform {
	return &Platform{
		members: make(map[string]*Member),
	}
}

func (p *Platform) AddMember(id string) (*Member, error) {
	if _, exists := p.members[id]; exists {
		return nil, fmt.Errorf("member %q already exists", id)
	}

	member := NewMember(id)
	p.members[id] = member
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
