package contestants

import (
	"math/rand"
)

type item uint8

const (
	meleeWeapon item = iota
	rangedWeapon
	armor
	explosive
	trap
	craftMaterial
	utility
	food
	water
)

type object interface {
	generate()
	isBroken() bool
}

type weapon struct {
	itemType   item
	name       string
	damage     uint8
	durability uint8
}

func (w weapon) generate() weapon {
	var newWeapon weapon
	newWeapon.name = "Weapon"
	if uint8(rand.Uint32())%2 == 0 {
		newWeapon.itemType = meleeWeapon
	} else {
		newWeapon.itemType = rangedWeapon
	}
	newWeapon.damage = (uint8(rand.Uint32()) % 8) + 4
	newWeapon.durability = (uint8(rand.Uint32()) % 12) + 1
	return newWeapon
}

func (w weapon) isBroken() bool {
	return w.durability == 0
}

type armorpiece struct {
	itemType   item
	defence    uint8
	durability uint8
}

func (a armorpiece) generate() armorpiece {
	var newArmorPiece armorpiece
	newArmorPiece.itemType = armor
	newArmorPiece.defence = (uint8(rand.Uint32()) % 8) + 1
	newArmorPiece.durability = (uint8(rand.Uint32()) % 12) + 1
	return newArmorPiece
}

func (a armorpiece) isBroken() bool {
	return a.durability == 0
}

type trapSet struct {
	itemType   item
	tripChance uint8
}
