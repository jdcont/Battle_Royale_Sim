package contestants

type party struct {
	members map[string]Contestant
}

func (p *party) addMember(member Contestant) {
	p.members[member.name] = member
}

func (p *party) removeMember(member Contestant) {
	delete(p.members, member.name)
}
