// Package spirits lists spirit cards of every supported rarity.
package spirits

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/farmingtime"
	"azurpromilia/spirits/flowerdance"
	"azurpromilia/spirits/futurestar"
)

func Cards() map[string]combat.Accessory {
	cards := make(map[string]combat.Accessory)
	for _, spirit := range []combat.Accessory{flowerdance.Spirit, futurestar.Spirit, farmingtime.Spirit} {
		cards[spirit.Definition.ID] = spirit
	}
	return cards
}
