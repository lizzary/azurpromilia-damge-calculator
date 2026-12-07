package morwyn

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	lightThunderTotal = 363
	lightWindTotal    = 203
	heavyHits         = 3
	heavyEnergy       = heavyHits * .92
	heavyMarkedEnergy = heavyHits * 1.
	skillEnergy       = 4 * .33
	enterEnergy       = 4 * .8999
	followEnergy      = 3 * .37
	ultimateMarks     = 2
	skillCooldownMS   = 15000
	enterCooldownMS   = 24000
	brillianceMS      = 8000
	overloadPerMark   = .40
	finalOverload     = .20
)

// 国服动作轨道的五段雷、风倍率各自合计 363%、203%。每段均在动作结束合并结算。
var lightThunder = [...]float64{14, 30, 56, 94, 169}
var lightWind = [...]float64{14, 29, 70, 54, 36}
var lightEnergy = [...]float64{2 * .27, 4 * .2599, 9 * .2399, 7 * .3, 10 * .2599}

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "morwyn", Name: "末音", Role: "猛攻", Element: "thunder", SecondaryElement: "wind",
		Levels: public.WithBreakPower(375, map[int]combat.Stats{
			1:   public.Stats(56, 256, 3, 13),
			10:  public.Stats(97, 439, 12, 32),
			20:  public.Stats(142, 647, 22, 54),
			30:  public.Stats(199, 909, 33, 76),
			40:  public.Stats(256, 1171, 43, 108),
			50:  public.Stats(347, 1586, 62, 152),
			60:  public.Stats(437, 2001, 82, 196),
			70:  public.Stats(528, 2419, 103, 239),
			80:  public.Stats(630, 2887, 124, 304),
			90:  public.Stats(732, 3360, 144, 370),
			100: public.Stats(823, 3780, 165, 435),
		}),
		// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
		BreakRatios: map[string]float64{
			"哈库茵剑舞·重击":          .6915,
			"涌雷动之跃":             .3332,
			"绽华章之舞":             1.9572,
			"凝飓风之旋":             .9,
			"涌雷动之跃·追击":          .2748,
			"凝飓风之旋·追击":          .2748,
			"哈库茵剑舞·第1段/thunder": 1 * .0666,
			"哈库茵剑舞·第1段/wind":    1 * .0666,
			"哈库茵剑舞·第2段/thunder": 3 * .0645,
			"哈库茵剑舞·第2段/wind":    1 * .0645,
			"哈库茵剑舞·第3段/thunder": 4 * .0601,
			"哈库茵剑舞·第3段/wind":    5 * .0601,
			"哈库茵剑舞·第4段/thunder": 4 * .0761,
			"哈库茵剑舞·第4段/wind":    3 * .0761,
			"哈库茵剑舞·第5段/thunder": 8 * .065,
			"哈库茵剑舞·第5段/wind":    2 * .065,
		},
		Skills: map[string][]float64{
			"light":       {3.63, 3.99, 4.36, 4.72, 5.08, 5.45, 5.81, 6.17, 6.53, 6.9, 7.26, 7.62},
			"lightWind":   {2.03, 2.23, 2.44, 2.64, 2.84, 3.05, 3.25, 3.45, 3.65, 3.86, 4.06, 4.26},
			"heavy":       {1.89, 2.08, 2.27, 2.46, 2.65, 2.84, 3.02, 3.21, 3.4, 3.59, 3.78, 3.97},
			"dodgeAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"jumpAttack":  {0.68, 0.75, 0.82, 0.88, 0.95, 1.02, 1.09, 1.16, 1.22, 1.29, 1.36, 1.43},
			"skill":       {1.44, 1.58, 1.73, 1.87, 2.02, 2.16, 2.3, 2.45, 2.59, 2.74, 2.88, 3.02},
			"skillFollow": {1.26, 1.39, 1.51, 1.64, 1.76, 1.89, 2.02, 2.14, 2.27, 2.39, 2.52, 2.65},
			"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":    {6.84, 7.52, 8.21, 8.89, 9.58, 10.26, 10.94, 11.63, 12.31, 13, 13.68, 14.36},
			"enter":       {1.8, 1.98, 2.16, 2.34, 2.52, 2.7, 2.88, 3.06, 3.24, 3.42, 3.6, 3.78},
			"enterFollow": {1.26, 1.39, 1.51, 1.64, 1.76, 1.89, 2.02, 2.14, 2.27, 2.39, 2.52, 2.65},
			"counter":     {0.69, 0.76, 0.83, 0.9, 0.97, 1.04, 1.1, 1.17, 1.24, 1.31, 1.38, 1.45},
			"parry":       {0.7, 0.77, 0.84, 0.91, 0.98, 1.05, 1.12, 1.19, 1.26, 1.33, 1.4, 1.47},
		},
		SkillGroups: map[string]string{"lightWind": "light", "heavy": "light", "dodgeAttack": "light", "jumpAttack": "light", "skillFollow": "skill", "jointAttack": "skill", "enterFollow": "enter", "counter": "enter", "parry": "enter"},
		Parameters: map[string]float64{
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084, "ultimateEnergy": 100,
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "enterCooldownMS": enterCooldownMS,
			"brillianceMS": brillianceMS, "skillCharges": 2, "finalOverloadDamage": finalOverload, "overloadPerMark": overloadPerMark,
		},
	},
}
