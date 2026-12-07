package public

import "azurpromilia/combat"

// Pursuit applies 趁胜追击 to the single target. All party members contribute
// to the same six stacks. The training dummy does not enter a broken stance.
func Pursuit(c combat.Context, consumed int) {
	if consumed <= 0 {
		return
	}
	const stat = "brokenNormalVulnerability"
	amount := min(.60, c.Stat(combat.Enemy, stat)+.10*float64(consumed))
	c.Buff(combat.Enemy, "趁胜追击", stat, amount, combat.Permanent)
}
