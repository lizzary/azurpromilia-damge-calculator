// Package catalog composes the built-in roster. Simulation code never imports concrete cards.
package catalog

import (
	"azurpromilia/characters/dummy"
	"azurpromilia/characters/lily"
	"azurpromilia/characters/maple"
	"azurpromilia/characters/xiaoyu"
	"azurpromilia/combat"
	"azurpromilia/items"
	"azurpromilia/kibo"
	"azurpromilia/spirits"
)

func New() combat.Registry {
	chars := map[string]combat.Character{}
	for _, c := range []combat.Character{xiaoyu.Character, maple.Character, lily.Character} {
		chars[c.Definition.ID] = c
	}
	return combat.Registry{Characters: chars, Dummy: dummy.Target, Accessories: map[combat.Category]map[string]combat.Accessory{
		combat.Kibos: kibo.Cards(), combat.Items: items.Cards(), combat.Spirits: spirits.Cards(),
	}}
}
