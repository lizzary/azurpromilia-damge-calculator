// Package catalog composes the built-in roster. Simulation code never imports concrete cards.
package catalog

import (
	"azurpromilia/characters/abby"
	"azurpromilia/characters/dummy"
	"azurpromilia/characters/faridah"
	"azurpromilia/characters/lanxiangzi"
	"azurpromilia/characters/lily"
	"azurpromilia/characters/luruka"
	"azurpromilia/characters/maple"
	"azurpromilia/characters/metsa"
	"azurpromilia/characters/morwyn"
	"azurpromilia/characters/peipei"
	"azurpromilia/characters/ruby"
	"azurpromilia/characters/shalle"
	"azurpromilia/characters/xiaoyu"
	"azurpromilia/combat"
	"azurpromilia/items"
	"azurpromilia/kibo"
	"azurpromilia/spirits"
)

func New() combat.Registry {
	chars := map[string]combat.Character{}
	for _, c := range []combat.Character{
		xiaoyu.Character, maple.Character, lily.Character,
		peipei.Character, lanxiangzi.Character, ruby.Character,
		metsa.Character, abby.Character, luruka.Character,
		morwyn.Character, shalle.Character, faridah.Character,
	} {
		chars[c.Definition.ID] = c
	}
	return combat.Registry{Characters: chars, Dummy: dummy.Target, Accessories: map[combat.Category]map[string]combat.Accessory{
		combat.Kibos: kibo.Cards(), combat.Items: items.Cards(), combat.Spirits: spirits.Cards(),
	}}
}
