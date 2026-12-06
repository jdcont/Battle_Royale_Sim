package contestants

import (
	"fmt"
	"math/rand"
)

var skillNames []string = []string{"Athletics", "Boating", "Brawn", "Combat", "Conceal", "Craft", "Deceit", "Drive",
	"Endurance", "Evade", "FirstAid", "Influence", "Insight", "Knowledge", "Language", "Locale", "Mechanism",
	"Navigation", "Oratory", "Perception", "Ride", "Seamanship", "Stealth", "Track", "Survival", "Swim", "Unarmed",
	"Willpower"}

type skillPair struct {
	name  string
	skill uint8
}

func (s *skillPair) setSkill(name string, skill uint8) {
	s.name = name
	s.skill = skill
}

type skills struct {
	skillList map[string]uint8
}

func (s *skills) generateSkills() {
	s.skillList = make(map[string]uint8)
	for _, skillName := range skillNames {
		var skillTemp uint8 = uint8(rand.Uint32() % 21)
		s.skillList[skillName] = skillTemp
	}
}

func (s *skills) Print() {
	var count = 0
	fmt.Printf("\t\t{[")
	for name, score := range s.skillList {
		if count == 6 {
			count = 0
			fmt.Printf("\n\t\t  ")
		}

		fmt.Printf("{%-10v %2v} ", name, score)
		count++
	}
	fmt.Printf("]}\n")
}
