// Package public contains the behavior shared by passive spirit cards.
package public

import "azurpromilia/combat"

// Passive leaves player actions to the character and Kibo.
type Passive struct{}

func (Passive) Plan(combat.Context, combat.Action, int) combat.Move { return combat.Move{} }
