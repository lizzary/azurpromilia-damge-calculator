// Package public contains rules used by multiple character cards.
package public

import "azurpromilia/combat"

func Stats(attack, hp, defense, strength float64) combat.Stats {
	return combat.Stats{Attack: attack, HP: hp, Defense: defense, Strength: strength, CritRate: .05, CritDamage: 1.5}
}

// A character's base break power is constant across all level brackets.
func WithBreakPower(power float64, levels map[int]combat.Stats) map[int]combat.Stats {
	for level, stats := range levels {
		stats.BreakPower = power
		levels[level] = stats
	}
	return levels
}

// Charges tracks a two-charge skill. The zero value starts full. Spent charges
// recover one at a time, including while the owner is off field.
type Charges struct {
	first, second int // times at which the earlier and later charges are usable
}

func (c Charges) ReadyIn(nowMS int) int { return max(0, c.first-nowMS) }

// Spend consumes an available charge at action completion.
func (c *Charges) Spend(nowMS, cooldownMS int) {
	c.first, c.second = c.second, max(nowMS, c.second)+cooldownMS
}

func (c *Charges) Reset() { *c = Charges{} }
