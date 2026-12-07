package flowerdance

import "azurpromilia/combat"

const (
	strengthBonus    = .20
	strengthDuration = 8000
	critPerStack     = .065
	danceDuration    = 4000
	maxStacks        = 3
)

// 国服公测灵子 10122，等级面板取各档原值，技能取定弦 0。
var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "flowerdance", Name: "花之舞", Role: "猛攻",
		Levels: map[int]combat.Stats{
			1:   {Attack: 78, HP: 430, Defense: 18, Strength: 41},
			10:  {Attack: 130, HP: 718, Defense: 30, Strength: 63},
			20:  {Attack: 187, HP: 1038, Defense: 43, Strength: 86},
			30:  {Attack: 245, HP: 1358, Defense: 56, Strength: 109},
			40:  {Attack: 303, HP: 1679, Defense: 69, Strength: 132},
			50:  {Attack: 361, HP: 1999, Defense: 82, Strength: 155},
			60:  {Attack: 419, HP: 2319, Defense: 95, Strength: 178},
			70:  {Attack: 477, HP: 2639, Defense: 109, Strength: 201},
			80:  {Attack: 534, HP: 2960, Defense: 122, Strength: 224},
			90:  {Attack: 592, HP: 3280, Defense: 135, Strength: 247},
			100: {Attack: 650, HP: 3600, Defense: 148, Strength: 270},
		},
		Parameters: map[string]float64{
			"strengthPct": strengthBonus, "strengthDurationMS": strengthDuration,
			"overloadCritPerStack": critPerStack, "danceDurationMS": danceDuration, "maxStacks": maxStacks,
		},
	},
}
