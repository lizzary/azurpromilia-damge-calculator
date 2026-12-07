package ruby

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	lightTotalPercent    = 90
	skillEnergy          = 7 * .3
	enterEnergy          = 5 * .5299
	enhancedHitPercent   = 20
	finisherHitPercent   = 40
	enhancedTotalPercent = 920
	enhancedHitEnergy    = .2599
	skillCD              = 16000
	enterCD              = 16000
	heatMS               = 22000
	heatPerStack         = .04
	maxHeat              = 6
	magazine             = 12
	heavyWindowMS        = 4000
	markIntervalMS       = 10000
	infinitePerMarkMS    = 5000
	overloadRatio        = .4
)

var lightPercent = [...]float64{16, 26, 48}

// 强化四段循环三次，第三轮的最后一段使用终结子弹。
var enhancedHits = [...]int{3, 3, 4, 4}
var lightEnergy = [...]float64{.5, .7699, 2 * .6299}

var definition = combat.Definition{
	ID: "ruby", Name: "红宝石", Role: "猛攻", Element: "fire", SecondaryElement: "thunder",
	// 103002。强化普攻每击均削韧 6.48%，最后四发使用终结伤害倍率。
	BreakRatios: map[string]float64{
		"灵感的火花·第1段": .125, "灵感的火花·第2段": .1916, "灵感的火花·第3段": 2 * .1583,
		"灵感的火花·强化普攻1": 3 * .0648, "灵感的火花·强化普攻2": 3 * .0648,
		"灵感的火花·强化普攻3": 4 * .0648, "灵感的火花·强化普攻4": 4 * .0648,
		"灵感的火花·强化普攻5": 3 * .0648, "灵感的火花·强化普攻6": 3 * .0648,
		"灵感的火花·强化普攻7": 4 * .0648, "灵感的火花·强化普攻8": 4 * .0648,
		"灵感的火花·强化普攻9": 3 * .0648, "灵感的火花·强化普攻10": 3 * .0648,
		"灵感的火花·强化普攻11": 4 * .0648, "灵感的火花·强化普攻12": 4 * .0648,
		"艺术的舞曲": 7 * .0761, "封印，解除！": 25 * .1096, "一瞬的灼热": 5 * .1333,
	},
	Levels: public.WithBreakPower(560, map[int]combat.Stats{
		1:   public.Stats(56, 255, 2, 13),
		10:  public.Stats(97, 438, 11, 33),
		20:  public.Stats(142, 645, 21, 55),
		30:  public.Stats(198, 905, 31, 77),
		40:  public.Stats(255, 1167, 41, 111),
		50:  public.Stats(345, 1580, 59, 155),
		60:  public.Stats(436, 1993, 79, 199),
		70:  public.Stats(526, 2410, 99, 244),
		80:  public.Stats(628, 2876, 119, 311),
		90:  public.Stats(730, 3347, 138, 377),
		100: public.Stats(820, 3765, 158, 444),
	}),
	Skills: map[string][]float64{
		"light":       {0.9, 0.99, 1.08, 1.17, 1.26, 1.35, 1.44, 1.53, 1.62, 1.71, 1.8, 1.89},
		"enhanced":    {9.2, 10.12, 11.04, 11.96, 12.88, 13.8, 14.72, 15.64, 16.56, 17.48, 18.4, 19.32},
		"dodgeAttack": {0.39, 0.43, 0.47, 0.51, 0.55, 0.59, 0.62, 0.66, 0.7, 0.74, 0.78, 0.82},
		"jumpAttack":  {0.62, 0.68, 0.74, 0.81, 0.87, 0.93, 0.99, 1.05, 1.12, 1.18, 1.24, 1.3},
		"skill":       {1.43, 1.57, 1.72, 1.86, 2, 2.15, 2.29, 2.43, 2.57, 2.72, 2.86, 3},
		"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"ultimate":    {12.12, 13.33, 14.54, 15.76, 16.97, 18.18, 19.39, 20.6, 21.82, 23.03, 24.24, 25.45},
		"enter":       {2.4, 2.64, 2.88, 3.12, 3.36, 3.6, 3.84, 4.08, 4.32, 4.56, 4.8, 5.04},
		"counter":     {1.05, 1.16, 1.26, 1.37, 1.47, 1.58, 1.68, 1.79, 1.89, 2, 2.1, 2.21},
		"parry":       {1.05, 1.16, 1.26, 1.37, 1.47, 1.58, 1.68, 1.79, 1.89, 2, 2.1, 2.21},
	},
	SkillGroups: map[string]string{
		"light":       "light",
		"enhanced":    "light",
		"dodgeAttack": "light",
		"jumpAttack":  "light",
		"skill":       "skill",
		"jointAttack": "skill",
		"ultimate":    "ultimate",
		"enter":       "enter",
		"counter":     "enter",
		"parry":       "enter",
	},
	Parameters: map[string]float64{
		"lightSteps":           3,
		"skillCooldownMS":      skillCD,
		"enterCooldownMS":      enterCD,
		"heatMS":               heatMS,
		"heatPerStack":         heatPerStack,
		"maxHeat":              maxHeat,
		"magazine":             magazine,
		"heavyWindowMS":        heavyWindowMS,
		"markIntervalMS":       markIntervalMS,
		"infinitePerMarkMS":    infinitePerMarkMS,
		"overloadRatio":        overloadRatio,
		"energyPerSecond":      .417,
		"benchEnergyPerSecond": .2084,
		"actionDurationMS":     combat.Missing,
		"ultimateEnergy":       100,
	},
}
