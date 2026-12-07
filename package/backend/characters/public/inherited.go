package public

import "azurpromilia/combat"

// InheritedBuff belongs to the active slot and follows it on a switch.
// Each grant snapshots its magnitude and expiry, including across repeated switches.
type InheritedBuff struct {
	id, stat  string
	value     float64
	slot, end int
}

func (b *InheritedBuff) Grant(c combat.Context, id, stat string, value float64, durationMS int) {
	*b = InheritedBuff{id, stat, value, c.Active(), c.Now() + durationMS}
	c.Buff(b.slot, id, stat, value, durationMS)
}

func (b *InheritedBuff) Active(c combat.Context) bool {
	return b.end > c.Now() && c.HasBuff(b.slot, b.id)
}

func (b *InheritedBuff) Transfer(c combat.Context) {
	if b.slot == c.Active() || !b.Active(c) {
		return
	}
	c.RemoveBuff(b.slot, b.id)
	b.slot = c.Active()
	c.Buff(b.slot, b.id, b.stat, b.value, b.end-c.Now())
}
