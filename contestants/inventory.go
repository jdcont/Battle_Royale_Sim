package contestants

type inventory struct {
	size          uint8
	inventoryList []object
}

func (i inventory) createInventory(c *Contestant) {
	if c.strength > 10 {
		i.size = c.strength
	} else {
		i.size = 10
	}

	i.inventoryList = []object{}
}

func (i inventory) addToInventory(o object) {
	i.inventoryList = append(i.inventoryList, o)
}

func (i inventory) cleanUpInventory() {
	var toRemove []uint8
	var offset uint8 = 0
	for idx, o := range i.inventoryList {
		if o.isBroken() {
			toRemove = append(toRemove, uint8(idx))
		}
	}

	for _, idx := range toRemove {
		i.inventoryList = append(i.inventoryList[:idx-offset], i.inventoryList[2:]...)
		offset++
	}
}
