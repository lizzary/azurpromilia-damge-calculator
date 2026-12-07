package public

import "azurpromilia/combat"

const (
	EntryTraitBonus = .14
	EntryTraitMS    = 16000
)

// EntryTrait implements 机灵可爱. A partner enters alongside its character.
// Before combat, selecting the opening slot only determines who enters on the first action.
type EntryTrait struct {
	started bool
}

func (trait *EntryTrait) OnEvent(c combat.Context, e combat.Event) {
	switch e.Kind {
	case "start":
		if trait.started {
			return
		}
		trait.started = true
	case "switch":
		if !trait.started {
			return
		}
	default:
		return
	}
	if c.Active() == c.Owner() {
		self := combat.KiboTarget(c.Owner())
		c.Buff(self, "机灵可爱", "attackPct", EntryTraitBonus, EntryTraitMS)
		c.Buff(self, "机灵可爱", "breakEfficiency", EntryTraitBonus, EntryTraitMS)
	}
}
