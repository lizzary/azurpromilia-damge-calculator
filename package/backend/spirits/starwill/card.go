package starwill

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	// 共享池一次实际获得多枚仍是一次获得事件。
	if e.Kind == "markAdded" && c.Active() == c.Owner() {
		c.GainEnergy(energy)
	}
}
