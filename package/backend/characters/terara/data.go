package terara

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	skillCooldownMS  = 16000
	enterCooldownMS  = 24000
	buffMS           = 15000
	overloadPerMark  = .4
	hunterDefense    = .3
	hunterEnergy     = 3
	ultimateStrength = .2
	healPerHit       = .02
	chargedHits      = 16
)

// 公测动作轨道中，第四段取普通分支的四次 11% 加四次 12%。
var lightPercent = [...]float64{20, 40, 72, 92, 110}
var lightEnergy = [...]float64{2 * .28, 4 * .2599, 7 * .2399, 8 * .25, 4 * .5299}

const heavyEnergy = 5 * .43
const chargedEnergy = 12*.33 + 4*.56
const skillEnergy = 9 * .31
const enterEnergy = 9 * .3499

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "terara", Name: "忒拉拉", Role: "猛攻", Element: "fire", SecondaryElement: "wind",
		Levels: public.WithBreakPower(375, map[int]combat.Stats{
			1:   public.Stats(46, 242, 2, 12),
			10:  public.Stats(80, 415, 11, 32),
			20:  public.Stats(117, 612, 21, 53),
			30:  public.Stats(164, 859, 31, 75),
			40:  public.Stats(211, 1107, 41, 107),
			50:  public.Stats(286, 1499, 59, 150),
			60:  public.Stats(361, 1891, 78, 194),
			70:  public.Stats(435, 2286, 98, 237),
			80:  public.Stats(520, 2728, 118, 301),
			90:  public.Stats(604, 3175, 137, 366),
			100: public.Stats(679, 3572, 157, 431),
		}),
		// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
		BreakRatios: map[string]float64{
			"狼行焰影·第1段":  2 * .0708,
			"狼行焰影·第2段":  4 * .0645,
			"狼行焰影·第3段":  7 * .0595,
			"狼行焰影·第4段":  8 * .0625,
			"狼行焰影·第5段":  4 * .1312,
			"狼行焰影·重击":   .5415,
			"狼行焰影·派生重击": 12*.0833 + 4*.1395,
			"跃空行枪":      .6912,
			"奔野之狼":      .783,
			"灼焰烈舞/fire": .1296,
			"灼焰烈舞/wind": 8 * .1296,
		},
		Skills: map[string][]float64{
			"light":        {3.34, 3.67, 4.01, 4.34, 4.68, 5.01, 5.34, 5.68, 6.01, 6.35, 6.68, 7.01},
			"heavy":        {1.4, 1.54, 1.68, 1.82, 1.96, 2.1, 2.24, 2.38, 2.52, 2.66, 2.8, 2.94},
			"chargedHeavy": {3.6, 3.96, 4.32, 4.68, 5.04, 5.4, 5.76, 6.12, 6.48, 6.84, 7.2, 7.56},
			"dodge":        {0.3, 0.33, 0.36, 0.39, 0.42, 0.45, 0.48, 0.51, 0.54, 0.57, 0.6, 0.63},
			"jump":         {0.45, 0.5, 0.54, 0.59, 0.63, 0.68, 0.72, 0.77, 0.81, 0.86, 0.9, 0.95},
			"skill":        {1.44, 1.58, 1.73, 1.87, 2.02, 2.16, 2.3, 2.45, 2.59, 2.74, 2.88, 3.02},
			"jointAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":     {0.5, 0.55, 0.6, 0.65, 0.7, 0.75, 0.8, 0.85, 0.9, 0.95, 1, 1.05},
			"ultimateWind": {1.6, 1.76, 1.92, 2.08, 2.24, 2.4, 2.56, 2.72, 2.88, 3.04, 3.2, 3.36},
			"enter":        {1.44, 1.58, 1.73, 1.87, 2.02, 2.16, 2.3, 2.45, 2.59, 2.74, 2.88, 3.02},
			"counter":      {1.22, 1.34, 1.46, 1.59, 1.71, 1.83, 1.95, 2.07, 2.2, 2.32, 2.44, 2.56},
			"parry":        {0.9, 0.99, 1.08, 1.17, 1.26, 1.35, 1.44, 1.53, 1.62, 1.71, 1.8, 1.89},
		},
		SkillGroups: map[string]string{
			"heavy":        "light",
			"chargedHeavy": "light",
			"dodge":        "light",
			"jump":         "light",
			"jointAttack":  "skill",
			"ultimateWind": "ultimate",
			"counter":      "enter",
			"parry":        "enter",
		},
		Parameters: map[string]float64{
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "enterCooldownMS": enterCooldownMS,
			"ultimateEnergy": 100, "energyPerSecond": .417, "benchEnergyPerSecond": .2084,
			"buffMS": buffMS, "overloadPerMark": overloadPerMark, "hunterDefense": hunterDefense, "hunterEnergy": hunterEnergy, "ultimateStrength": ultimateStrength, "healPerHit": healPerHit,
		},
	},
}
