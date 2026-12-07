// Package kibo lists selectable Kibo cards. Each species lives in its own subpackage.
package kibo

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/sencailingdie"
	"azurpromilia/kibo/tuotuolong"
	"azurpromilia/kibo/yinbawa"
)

func Cards() map[string]combat.Accessory {
	cards := make(map[string]combat.Accessory)
	for _, card := range []combat.Accessory{sencailingdie.Kibo, tuotuolong.Kibo, yinbawa.Kibo} {
		cards[card.Definition.ID] = card
	}
	return cards
}
