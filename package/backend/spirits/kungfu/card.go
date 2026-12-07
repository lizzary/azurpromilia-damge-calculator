package kungfu

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type card struct{ public.Passive }

func (card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind == "action" && e.Slot == c.Owner() && e.Action == combat.Skill && c.Marks("earth") >= requiredMarks {
		c.Buff(combat.Team, name, "attackPct", attackPct, durationMS)
	}
}
