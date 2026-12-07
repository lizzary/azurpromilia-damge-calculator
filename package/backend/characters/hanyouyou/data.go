package hanyouyou

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	skillCooldown    = 24000
	handoffCooldown  = 24000
	buffMS           = 24000
	fireworkMS       = 10000
	ultimateBuffMS   = 15000
	maxGlow          = 2
	strengthPerGlow  = .08
	ultimateStrength = .24
	talentFireBonus  = .10
	fireworkHits     = 5
	skillEnergy      = 7 * .4799
	exitEnergy       = 5 * .93
)

var heavyHits = [...]float64{4, 6}
var heavyEnergy = [...]float64{4 * .5099, 6 * .3899}
var fireworkEnergy = [...]float64{fireworkHits * .4099, fireworkHits * .4699}

var lightEnergy = [...]float64{.6, 2 * .6299, 3 * .36, 2 * .43, 4 * .7099}

var definition = combat.Definition{
	ID: "hanyouyou", Name: "寒悠悠", Role: "增幅", Element: "fire", SecondaryElement: "wood",
	// 101003，普攻取上方回能使用的单目标弹数。两次重击的焰火子动作各有独立削韧率。
	BreakRatios: map[string]float64{
		"鸢回影·第1段": .15, "鸢回影·第2段": 2 * .1583, "鸢回影·第3段": 3 * .0888,
		"鸢回影·第4段": 2 * .1062, "鸢回影·第5段": 4 * .177,
		"鸢回影·重击一段": 4 * .127, "鸢回影·重击二段": 6 * .0986,
		"焰火·一段引爆": 5 * .1016, "焰火·二段引爆": 5 * .1183,
		"花照夜": 7 * .119, "沐星雨": 7 * .2869, "缚风烟": 5 * .2333,
	},
	Levels: public.WithBreakPower(375, map[int]combat.Stats{
		1:   public.Stats(43, 196, 2, 7),
		10:  public.Stats(75, 338, 11, 19),
		20:  public.Stats(110, 497, 20, 33),
		30:  public.Stats(153, 698, 29, 46),
		40:  public.Stats(197, 900, 38, 66),
		50:  public.Stats(267, 1219, 55, 93),
		60:  public.Stats(337, 1537, 74, 119),
		70:  public.Stats(407, 1859, 92, 146),
		80:  public.Stats(486, 2218, 111, 186),
		90:  public.Stats(565, 2582, 129, 226),
		100: public.Stats(635, 2904, 148, 266),
	}),
	Skills: map[string][]float64{
		"light":       {3.8, 4.18, 4.56, 4.94, 5.32, 5.7, 6.08, 6.46, 6.84, 7.22, 7.6, 7.98},
		"heavy":       {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
		"secondHeavy": {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
		"firework":    {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
		"dodgeAttack": {0.48, 0.53, 0.58, 0.62, 0.67, 0.72, 0.77, 0.82, 0.86, 0.91, 0.96, 1.01},
		"jumpAttack":  {0.45, 0.5, 0.54, 0.59, 0.63, 0.68, 0.72, 0.77, 0.81, 0.86, 0.9, 0.95},
		"skill":       {1.05, 1.16, 1.26, 1.37, 1.47, 1.58, 1.68, 1.79, 1.89, 2, 2.1, 2.21},
		"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"ultimate":    {3.9, 4.29, 4.68, 5.07, 5.46, 5.85, 6.24, 6.63, 7.02, 7.41, 7.8, 8.19},
		"exit":        {1.3, 1.43, 1.56, 1.69, 1.82, 1.95, 2.08, 2.21, 2.34, 2.47, 2.6, 2.73},
		"counter":     {0.9, 0.99, 1.08, 1.17, 1.26, 1.35, 1.44, 1.53, 1.62, 1.71, 1.8, 1.89},
		"parry":       {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
	},
	SkillGroups: map[string]string{
		"light":       "light",
		"heavy":       "light",
		"secondHeavy": "light",
		"firework":    "light",
		"dodgeAttack": "light",
		"jumpAttack":  "light",
		"skill":       "skill",
		"jointAttack": "skill",
		"ultimate":    "ultimate",
		"exit":        "exit",
		"counter":     "exit",
		"parry":       "exit",
	},
	Parameters: map[string]float64{
		"lightSteps":             5,
		"skillCooldownMS":        skillCooldown,
		"exitCooldownMS":         handoffCooldown,
		"fireworkMS":             fireworkMS,
		"buffDurationMS":         buffMS,
		"ultimateBuffDurationMS": ultimateBuffMS,
		"strengthPerGlow":        strengthPerGlow,
		"maxGlow":                maxGlow,
		"talentFireDamage":       talentFireBonus,
		"ultimateStrengthPct":    ultimateStrength,
		"energyPerSecond":        0.417,
		"benchEnergyPerSecond":   0.2084,
		"ultimateEnergy":         100,
		"actionDurationMS":       combat.Missing,
	},
}
