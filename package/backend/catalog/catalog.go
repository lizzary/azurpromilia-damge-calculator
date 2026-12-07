// Package catalog composes the built-in roster. Simulation code never imports concrete cards.
package catalog

import (
	"azurpromilia/characters/abby"
	"azurpromilia/characters/anais"
	"azurpromilia/characters/cathbelle"
	"azurpromilia/characters/dummy"
	"azurpromilia/characters/faridah"
	"azurpromilia/characters/hanyouyou"
	"azurpromilia/characters/kataru"
	"azurpromilia/characters/lanxiangzi"
	"azurpromilia/characters/lily"
	"azurpromilia/characters/luruka"
	"azurpromilia/characters/maple"
	"azurpromilia/characters/metsa"
	"azurpromilia/characters/mitty"
	"azurpromilia/characters/morwyn"
	"azurpromilia/characters/nono"
	"azurpromilia/characters/peipei"
	"azurpromilia/characters/pengpeng"
	"azurpromilia/characters/ruby"
	"azurpromilia/characters/shalle"
	"azurpromilia/characters/starborn"
	"azurpromilia/characters/symphoria"
	"azurpromilia/characters/terara"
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
		cathbelle.Character, hanyouyou.Character, pengpeng.Character,
		symphoria.Character, terara.Character, mitty.Character,
		kataru.Character, anais.Character, starborn.Character, nono.Character,
	} {
		chars[c.Definition.ID] = c
	}
	return combat.Registry{Characters: chars, Dummy: dummy.Target, Accessories: map[combat.Category]map[string]combat.Accessory{
		combat.Kibos: kibo.Cards(), combat.Items: items.Cards(), combat.Spirits: spirits.Cards(),
	}}
}
