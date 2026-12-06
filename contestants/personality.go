package contestants

type personality struct {
	title     string
	code      string
	archetype string
}

func (p *personality) setPersonality(pType uint8) {
	switch pType {
	case 0:
		// Architects are imaginative and strategic thinkers, with a plan for everything.
		p.title = "Architect"
		p.code = "INTJ"
		p.archetype = "Analyst"
	case 1:
		// Logicians are innovative inventors with an unquenchable thirst for knowledge.
		p.title = "Logician"
		p.code = "INTP"
		p.archetype = "Analyst"
	case 2:
		// Commanders are bold, imaginative, and strong-willed, always finding a way – or making one.
		p.title = "Commander"
		p.code = "ENTJ"
		p.archetype = "Analyst"
	case 3:
		// Debaters are curious and flexible thinkers who cannot resist an intellectual challenge.
		p.title = "Debater"
		p.code = "ENTP"
		p.archetype = "Analyst"
	case 4:
		// Advocates are quiet visionaries, often serving as inspiring and tireless idealists.
		p.title = "Advocate"
		p.code = "INFJ"
		p.archetype = "Diplomat"
	case 5:
		// Mediators are poetic, kind, and altruistic people, always eager to help a good cause.
		p.title = "Mediator"
		p.code = "INFP"
		p.archetype = "Diplomat"
	case 6:
		// Protagonists are inspiring optimists, readily taking action to do what they feel is right.
		p.title = "Protagonist"
		p.code = "ENFJ"
		p.archetype = "Diplomat"
	case 7:
		// Campaigners are enthusiastic, creative, and sociable free spirits, who can always find a reason to smile.
		p.title = "Campaigner"
		p.code = "ENFP"
		p.archetype = "Diplomat"
	case 8:
		// Logisticians are practical and fact-minded individuals, whose reliability cannot be doubted.
		p.title = "Logitician"
		p.code = "ISTJ"
		p.archetype = "Sentinel"
	case 9:
		// Defenders are very dedicated and warm protectors, always ready to defend their loved ones.
		p.title = "Defender"
		p.code = "ISFJ"
		p.archetype = "Sentinel"
	case 10:
		// Executives are excellent organizers, unsurpassed at managing things – or people.
		p.title = "Executive"
		p.code = "ESTJ"
		p.archetype = "Sentinel"
	case 11:
		// Consuls are very caring, social, community-minded people who are always eager to help.
		p.title = "Consul"
		p.code = "ESFJ"
		p.archetype = "Sentinel"
	case 12:
		// Virtuosos are innovative and practical experimenters, masters of all kinds of tools.
		p.title = "Virtuoso"
		p.code = "ISTP"
		p.archetype = "Explorer"
	case 13:
		// Adventurers are flexible and charming, always ready to explore and experience something new.
		p.title = "Adventurer"
		p.code = "ISFP"
		p.archetype = "Explorer"
	case 14:
		// Entrepreneurs are savvy, energetic, and very perceptive people who truly enjoy living on the edge.
		p.title = "Entrepreneur"
		p.code = "ESTP"
		p.archetype = "Explorer"
	case 15:
		// Entertainers are spontaneous, energetic, and enthusiastic people – life is never boring around them.
		p.title = "Entertainer"
		p.code = "ESFP"
		p.archetype = "Explorer"
	}
}

func (p *personality) Titel() string {
	return p.title
}

func (p *personality) Code() string {
	return p.code
}

func (p *personality) Archetype() string {
	return p.archetype
}
