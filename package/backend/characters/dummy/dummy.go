package dummy

import "azurpromilia/combat"

// The stage 7 preset combines Keruixia's HP with the training lizard's
// defense and the initial stance bar at the selected level.
var levels = map[int]combat.TargetPanel{
	1:   {HP: 5140, Defense: 580, Toughness: 7000},
	10:  {HP: 23312, Defense: 632, Toughness: 7000},
	20:  {HP: 45216, Defense: 690, Toughness: 7000},
	30:  {HP: 77472, Defense: 747, Toughness: 7000},
	40:  {HP: 109492, Defense: 805, Toughness: 8857},
	50:  {HP: 266208, Defense: 862, Toughness: 10714},
	60:  {HP: 489664, Defense: 920, Toughness: 12571},
	70:  {HP: 1081188, Defense: 977, Toughness: 14429},
	80:  {HP: 1654192, Defense: 1035, Toughness: 16286},
	85:  {HP: 2511764, Defense: 1063, Toughness: 17214},
	90:  {HP: 3046376, Defense: 1092, Toughness: 18143},
	100: {HP: 4853364, Defense: 1150, Toughness: 20000},
}

var Target = combat.Target{Name: "训练木桩", Level: 90, Defense: levels[90].Defense, Levels: levels}
