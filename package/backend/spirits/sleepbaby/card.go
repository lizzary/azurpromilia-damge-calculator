package sleepbaby

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (*card) Equip(c combat.Context, build combat.Build) {
	if build.Kibo != nil {
		c.Buff(c.Owner(), name, "kiboDamage", kiboDamage, combat.Permanent)
	}
}
