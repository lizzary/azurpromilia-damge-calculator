package shalle

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	lightTotal           = 441
	heavyEnergy          = 5*.61 + .7699
	javelinEnergy        = 6 * .6899
	skillEnergy          = 11 * .2599
	enterEnergy          = 6 * .86
	javelinRequiredMarks = 2
	skillCooldownMS      = 16000
	enterCooldownMS      = 24000
	courageMS            = 8000
	attackBuffMS         = 16000
	attackBonus          = .20
)

// 将普攻 2 和 2.5 两条动作轨道分别列为第二、三段，总计恰为 Wiki 的 441%。
var lightRatios = [...]float64{25, 24, 42, 90, 125, 135}
var lightEnergy = [...]float64{2 * .33, 2 * .4199, 3 * .4199, 2 * .6999, 5 * .37, 9 * .2099}

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "shalle", Name: "夏儿", Role: "爆发", Element: "water", SecondaryElement: "light",
		Levels: public.WithBreakPower(560, map[int]combat.Stats{
			1:   public.Stats(59, 259, 3, 5),
			10:  public.Stats(102, 444, 12, 14),
			20:  public.Stats(149, 655, 23, 23),
			30:  public.Stats(209, 919, 34, 33),
			40:  public.Stats(268, 1184, 45, 47),
			50:  public.Stats(363, 1604, 64, 66),
			60:  public.Stats(458, 2023, 86, 85),
			70:  public.Stats(553, 2445, 107, 104),
			80:  public.Stats(660, 2919, 129, 133),
			90:  public.Stats(767, 3397, 151, 161),
			100: public.Stats(862, 3821, 172, 190),
		}),
		// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
		BreakRatios: map[string]float64{
			"流水贯石·第1段": 2 * .0833,
			"流水贯石·第2段": 2 * .105,
			"流水贯石·第3段": 3 * .105,
			"流水贯石·第4段": 2 * .175,
			"流水贯石·第5段": 5 * .0916,
			"流水贯石·第6段": 9 * .0537,
			"流水贯石·重击":  5*.1516 + .1916,
			"流水贯石·投枪":  combat.Missing,
			"旋光":       .7161,
			"恒世之枪":     1.8997,
			"踏波":       1.2828,
		},
		Skills: map[string][]float64{
			"light":        {4.41, 4.85, 5.29, 5.73, 6.17, 6.62, 7.06, 7.5, 7.94, 8.38, 8.82, 9.26},
			"heavy":        {0.5, 0.55, 0.6, 0.65, 0.7, 0.75, 0.8, 0.85, 0.9, 0.95, 1, 1.05},
			"heavyRush":    {0.5, 0.55, 0.6, 0.65, 0.7, 0.75, 0.8, 0.85, 0.9, 0.95, 1, 1.05},
			"javelin":      {3.5, 3.85, 4.2, 4.55, 4.9, 5.25, 5.6, 5.95, 6.3, 6.65, 7, 7.35},
			"javelinBoost": {3, 3.3, 3.6, 3.9, 4.2, 4.5, 4.8, 5.1, 5.4, 5.7, 6, 6.3},
			"dodgeAttack":  {0.51, 0.561, 0.612, 0.663, 0.714, 0.765, 0.816, 0.867, 0.918, 0.969, 1.02, 1.071},
			"jumpAttack":   {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
			"skill":        {4.6, 5.06, 5.52, 5.98, 6.44, 6.9, 7.36, 7.82, 8.28, 8.74, 9.2, 9.66},
			"jointAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":     {15.4, 15.88, 17.33, 18.77, 20.22, 21.66, 23.1, 24.55, 25.99, 27.44, 28.88, 30.32},
			"enter":        {2.6, 2.86, 3.12, 3.38, 3.64, 3.9, 4.16, 4.42, 4.68, 4.94, 5.2, 5.46},
			"counter":      {0.87, 0.96, 1.04, 1.13, 1.22, 1.31, 1.39, 1.48, 1.57, 1.65, 1.74, 1.83},
			"parry":        {1.1, 1.21, 1.32, 1.43, 1.54, 1.65, 1.76, 1.87, 1.98, 2.09, 2.2, 2.31},
		},
		SkillGroups: map[string]string{"heavy": "light", "heavyRush": "light", "javelin": "light", "javelinBoost": "light", "dodgeAttack": "light", "jumpAttack": "light", "jointAttack": "skill", "counter": "enter", "parry": "enter"},
		Parameters: map[string]float64{
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084, "ultimateEnergy": 100,
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "enterCooldownMS": enterCooldownMS,
			"courageMS": courageMS, "attackBuffMS": attackBuffMS, "attackBonus": attackBonus,
		},
	},
}
