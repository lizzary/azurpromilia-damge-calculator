package farmingtime

import "azurpromilia/combat"

const shieldRatio = 0.065

var definition = combat.Definition{
	ID:   "farmingtime",
	Name: "耕种之时",
	Levels: map[int]combat.Stats{
		1:   {HP: 314, Attack: 53, Defense: 12, HPPct: 0.0315},
		10:  {HP: 524, Attack: 89, Defense: 20, HPPct: 0.0494},
		20:  {HP: 758, Attack: 128, Defense: 29, HPPct: 0.0672},
		30:  {HP: 992, Attack: 168, Defense: 38, HPPct: 0.0851},
		40:  {HP: 1225, Attack: 208, Defense: 47, HPPct: 0.1029},
		50:  {HP: 1459, Attack: 247, Defense: 56, HPPct: 0.1208},
		60:  {HP: 1693, Attack: 287, Defense: 64, HPPct: 0.1386},
		70:  {HP: 1927, Attack: 326, Defense: 73, HPPct: 0.1565},
		80:  {HP: 2160, Attack: 366, Defense: 82, HPPct: 0.1743},
		90:  {HP: 2394, Attack: 405, Defense: 91, HPPct: 0.1922},
		100: {HP: 2628, Attack: 445, Defense: 100, HPPct: 0.21},
	},
	Parameters: map[string]float64{
		"shieldHPRatio": shieldRatio, "shieldDurationMS": combat.Missing,
	},
}
