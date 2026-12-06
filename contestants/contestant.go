package contestants

import (
	"fmt"
	"math/rand"
)

// This package defines a struct for contestants in a hunger games

var numContestants int8 = 1

type Contestant struct {
	name                  string
	number                int8
	contestantSkills      skills
	contestantPersonality personality
	strength              uint8
	dexterity             uint8
	constitution          uint8
	wisdom                uint8
	intelligence          uint8
	charisma              uint8
	size                  uint8
}

func (c *Contestant) GenerateContestant() {
	// making contestants name
	var name string = fmt.Sprintf("Contestant %d", numContestants)
	c.name = name

	// contestants number and updating the value
	c.number = numContestants
	numContestants++

	// contestants personality
	c.contestantPersonality.setPersonality(uint8(rand.Uint32() % 16))

	// set contestants skills
	c.contestantSkills.generateSkills()

	// setting stats randomly
	c.strength = uint8(rand.Uint32() % 21)
	c.dexterity = uint8(rand.Uint32() % 21)
	c.constitution = uint8(rand.Uint32() % 21)
	c.wisdom = uint8(rand.Uint32() % 21)
	c.intelligence = uint8(rand.Uint32() % 21)
	c.charisma = uint8(rand.Uint32() % 21)
	c.size = uint8(rand.Uint32() % 21)
}

func (c *Contestant) Print() {
	fmt.Println("Contestant: ", c.name)
	fmt.Println("\tPersonality: ", c.contestantPersonality)
	fmt.Println("\tSkills:")
	c.contestantSkills.Print()
}
