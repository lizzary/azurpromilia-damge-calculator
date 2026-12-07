// Package spirits lists spirit cards of every supported rarity.
package spirits

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/accumulation"
	"azurpromilia/spirits/arrowedge"
	"azurpromilia/spirits/bluesky"
	"azurpromilia/spirits/catchsparkle"
	"azurpromilia/spirits/chargetime"
	"azurpromilia/spirits/cleanup"
	"azurpromilia/spirits/demolitionking"
	"azurpromilia/spirits/dreampledge"
	"azurpromilia/spirits/farmingtime"
	"azurpromilia/spirits/flowerdance"
	"azurpromilia/spirits/forestball"
	"azurpromilia/spirits/fullswing"
	"azurpromilia/spirits/futurestar"
	"azurpromilia/spirits/impatience"
	"azurpromilia/spirits/kitchensecret"
	"azurpromilia/spirits/moonritual"
	"azurpromilia/spirits/nightlonging"
	"azurpromilia/spirits/nightowl"
	"azurpromilia/spirits/onslaughtduel"
	"azurpromilia/spirits/rebirth"
	"azurpromilia/spirits/spiritcall"
	"azurpromilia/spirits/surgingwaves"
	"azurpromilia/spirits/training"
)

func Cards() map[string]combat.Accessory {
	cards := make(map[string]combat.Accessory)
	for _, spirit := range []combat.Accessory{
		accumulation.Spirit,
		arrowedge.Spirit,
		bluesky.Spirit,
		catchsparkle.Spirit,
		chargetime.Spirit,
		cleanup.Spirit,
		demolitionking.Spirit,
		dreampledge.Spirit,
		farmingtime.Spirit,
		flowerdance.Spirit,
		forestball.Spirit,
		fullswing.Spirit,
		futurestar.Spirit,
		impatience.Spirit,
		kitchensecret.Spirit,
		moonritual.Spirit,
		nightlonging.Spirit,
		nightowl.Spirit,
		onslaughtduel.Spirit,
		rebirth.Spirit,
		spiritcall.Spirit,
		surgingwaves.Spirit,
		training.Spirit,
	} {
		cards[spirit.Definition.ID] = spirit
	}
	return cards
}
