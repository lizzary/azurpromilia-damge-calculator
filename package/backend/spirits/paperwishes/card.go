package paperwishes

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct {
	public.Passive
}

func (*card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() || e.Kind != "action" {
		return
	}
	var effect string
	switch e.EffectiveAction() {
	case combat.Light:
		effect = "扇底风·普攻"
	case combat.Heavy:
		effect = "扇底风·重击"
	case combat.Skill:
		effect = "扇底风·星鸣"
	case combat.Ultimate:
		effect = "扇底风·星决"
	default:
		return
	}
	c.Buff(c.Owner(), effect, "windDamage", windDamage, durationMS)
}
