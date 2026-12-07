// Package public contains the progression choices shared by Kibo cards.
package public

import "azurpromilia/combat"

// Levels exposes selectable levels while keeping the unmodelled panel visible as missing.
func Levels() map[int]combat.Stats {
	m := combat.Missing
	panel := combat.Stats{Attack: m, HP: m, Defense: m, BreakPower: m, Strength: m, CritRate: m, CritDamage: m}
	levels := map[int]combat.Stats{1: panel}
	for level := 10; level <= 100; level += 10 {
		levels[level] = panel
	}
	return levels
}

// SourceStages counts fully completed stages, starting with an untrained Kibo.
func SourceStages() []int { return []int{0, 1, 2, 3, 4, 5} }
