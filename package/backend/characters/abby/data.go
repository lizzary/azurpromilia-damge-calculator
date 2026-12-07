package abby

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	heavyOneEnergy = 4 * .61
	heavyTwoEnergy = 3 + 4*.43
	// 三型按单击12%、30%、80%与每段总倍率还原，三段分别为10、6、4击。
	heavyThreeEnergy  = 20 * .43
	skillEnergy       = 5 + 9*.46
	enterEnergy       = 4 * .6299
	breakBonus        = .30
	breakBuffMS       = 24000
	lightSteps        = 4
	skillCooldownMS   = 24000
	enterCooldownMS   = 24000
	vulnerabilityMS   = 20000
	pursuitLimit      = 6
	overloadPerMark   = .4
	heavyMarkBreak    = 1.2177 - .1062
	ultimateMarkBreak = 2.4356 - .184
)

var lightWeights = [lightSteps]float64{35, 34, 80, 120}
var lightEnergy = [lightSteps]float64{3 * .34, 6 * .17, 3 * .3899, 2 * .8799}

var definition = combat.Definition{
	ID: "abby", Name: "阿比", Role: "破坏", Element: "water", SecondaryElement: "wood",
	Levels: public.WithBreakPower(770, map[int]combat.Stats{
		1:   public.Stats(54, 257, 3, 5),
		10:  public.Stats(93, 441, 12, 14),
		20:  public.Stats(136, 650, 23, 23),
		30:  public.Stats(190, 912, 33, 33),
		40:  public.Stats(244, 1176, 44, 47),
		50:  public.Stats(331, 1592, 63, 66),
		60:  public.Stats(418, 2008, 84, 85),
		70:  public.Stats(505, 2428, 105, 104),
		80:  public.Stats(602, 2898, 126, 133),
		90:  public.Stats(700, 3372, 147, 161),
		100: public.Stats(786, 3794, 168, 190),
	}),
	BreakRatios: map[string]float64{
		"阿比快打·第1段": 3 * .0861, "阿比快打·第2段": 6 * .043, "阿比快打·第3段": 3 * .0972, "阿比快打·第4段": 2 * .2208,
		"重击第一型": 4 * .152, "重击第二型": 4 * .1083,
		"重击第三型": .1062, // 每次接触，三组分别计 10、6、4 次。
		"阿比突击":  9 * .1148, "阿比咆哮": 4 * .1562, "饿龙吐息": 12 * .184,
	},
	Skills: map[string][]float64{
		"light":            {2.69, 2.96, 3.23, 3.5, 3.77, 4.04, 4.3, 4.57, 4.84, 5.11, 5.38, 5.65},
		"heavy":            {1.2, 1.32, 1.44, 1.56, 1.68, 1.8, 1.92, 2.04, 2.16, 2.28, 2.4, 2.52},
		"heavyTwo":         {1.6, 1.76, 1.92, 2.08, 2.24, 2.4, 2.56, 2.72, 2.88, 3.04, 3.2, 3.36},
		"heavyThreeStart":  {1.2, 1.32, 1.44, 1.56, 1.68, 1.8, 1.92, 2.04, 2.16, 2.28, 2.4, 2.52},
		"heavyThreeMiddle": {1.8, 1.98, 2.16, 2.34, 2.52, 2.7, 2.88, 3.06, 3.24, 3.42, 3.6, 3.78},
		"heavyThreeEnd":    {3.2, 3.52, 3.84, 4.16, 4.48, 4.8, 5.12, 5.44, 5.76, 6.08, 6.4, 6.72},
		"dodgeAttack":      {0.5, 0.55, 0.6, 0.65, 0.7, 0.75, 0.8, 0.85, 0.9, 0.95, 1, 1.05},
		"jumpAttack":       {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
		"skill":            {1.8, 1.98, 2.16, 2.34, 2.52, 2.7, 2.88, 3.06, 3.24, 3.42, 3.6, 3.78},
		"jointAttack":      {9, 9.9, 10.8, 11.7, 12.6, 13.5, 14.4, 15.3, 16.2, 17.1, 18, 18.9},
		"ultimate":         {11.7, 12.87, 14.04, 15.21, 16.38, 17.55, 18.72, 19.89, 21.06, 22.23, 23.4, 24.57},
		"vulnerability":    {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
		"enter":            {1.25, 1.38, 1.5, 1.63, 1.75, 1.88, 2, 2.13, 2.25, 2.38, 2.5, 2.63},
		"counter":          {0.55, 0.61, 0.66, 0.72, 0.77, 0.83, 0.88, 0.94, 0.99, 1.05, 1.1, 1.16},
		"parry":            {1.2, 1.32, 1.44, 1.56, 1.68, 1.8, 1.92, 2.04, 2.16, 2.28, 2.4, 2.52},
	},
	SkillGroups: map[string]string{
		"light": "light", "heavy": "light", "heavyTwo": "light", "heavyThreeStart": "light",
		"heavyThreeMiddle": "light", "heavyThreeEnd": "light", "dodgeAttack": "light", "jumpAttack": "light",
		"skill": "skill", "jointAttack": "skill", "ultimate": "ultimate", "vulnerability": "ultimate",
		"enter": "enter", "counter": "enter", "parry": "enter",
	},
	Parameters: map[string]float64{
		"heavyThreeMarkExtraBreak": heavyMarkBreak, "ultimateMarkExtraBreak": ultimateMarkBreak,
		"lightSteps": lightSteps, "skillCooldownMS": skillCooldownMS, "enterCooldownMS": enterCooldownMS,
		"vulnerabilityMS": vulnerabilityMS, "overloadPerMark": overloadPerMark, "maxPursuitStacks": pursuitLimit,
		"heavyOneEnergy": heavyOneEnergy, "heavyTwoEnergy": heavyTwoEnergy, "heavyThreeEnergy": heavyThreeEnergy,
		"skillEnergy": skillEnergy, "enterEnergy": enterEnergy, "breakBonus": breakBonus, "breakBuffMS": breakBuffMS,
		"actionDurationMS": combat.Missing, "ultimateEnergy": 100, "energyPerSecond": .417, "benchEnergyPerSecond": .2084,
	},
}
