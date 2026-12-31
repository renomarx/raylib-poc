package game

import (
	"fmt"
	"slices"
)

type Inventory struct {
	Capacity    int
	Weight      int
	Consumables []Consumable
}

func NewInventory(capacity int) *Inventory {
	return &Inventory{
		Capacity:    capacity,
		Consumables: make([]Consumable, 0, capacity),
	}
}

func (i *Inventory) IsFull() bool {
	return len(i.Consumables) >= i.Capacity
}

func (i *Inventory) AddConsumable(c Consumable) error {
	if len(i.Consumables) >= i.Capacity {
		return fmt.Errorf("inventory reached its maximum capacity %d", i.Capacity)
	}
	i.Consumables = append(i.Consumables, c)

	return nil
}

func (i *Inventory) Consume(idx int) (Consumable, error) {
	if idx < 0 || idx >= len(i.Consumables) {
		return nil, fmt.Errorf("inventory index out of bounds %d", idx)
	}
	c := i.Consumables[idx]
	i.Consumables = slices.Delete(i.Consumables, idx, idx+1)

	return c, nil
}
