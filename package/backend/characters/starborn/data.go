package starborn

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "starborn", Name: "星临者", Role: "增幅", Element: "none", SecondaryElement: "",
		Levels: public.WithBreakPower(375, map[int]combat.Stats{
			1:   public.Stats(44, 242, 2, 8),
			10:  public.Stats(76, 415, 11, 21),
			20:  public.Stats(112, 612, 21, 35),
			30:  public.Stats(156, 859, 31, 49),
			40:  public.Stats(201, 1107, 40, 70),
			50:  public.Stats(272, 1499, 58, 98),
			60:  public.Stats(343, 1891, 77, 126),
			70:  public.Stats(414, 2286, 97, 154),
			80:  public.Stats(494, 2728, 116, 196),
			90:  public.Stats(575, 3175, 135, 238),
			100: public.Stats(646, 3572, 155, 280),
		}),
		// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
		BreakRatios: map[string]float64{
			"跃动之星·第1段":  .1666,
			"跃动之星·第2段":  4 * .0812,
			"跃动之星·第3段":  6 * .0666,
			"跃动之星·第4段":  4 * .0937,
			"跃动之星·第5段":  5 * .0533,
			"跃动之星·重击":   .4581,
			"跃动之星·派生重击": 9 * .0555,
			"跃动之星·突刺":   combat.Missing,
			"明耀之光":      9 * .05,
			"终将归于星海":    1.2498,
		},
		Skills: map[string][]float64{
			"light":       {2.02, 2.22, 2.42, 2.63, 2.83, 3.03, 3.23, 3.43, 3.64, 3.84, 4.04, 4.24},
			"heavy":       {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"charged":     {1.26, 1.39, 1.51, 1.64, 1.76, 1.89, 2.02, 2.14, 2.27, 2.39, 2.52, 2.65},
			"thrust":      {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
			"dodgeAttack": {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
			"jumpAttack":  {0.45, 0.5, 0.54, 0.59, 0.63, 0.68, 0.72, 0.77, 0.81, 0.86, 0.9, 0.95},
			"skill":       {1.35, 1.49, 1.62, 1.76, 1.89, 2.03, 2.16, 2.3, 2.43, 2.57, 2.7, 2.84},
			"skillThrust": {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
			"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":    {3.9, 4.29, 4.68, 5.07, 5.46, 5.85, 6.24, 6.63, 7.02, 7.41, 7.8, 8.19},
			"exit":        {0.05, 0.055, 0.06, 0.065, 0.07, 0.075, 0.08, 0.085, 0.09, 0.095, 0.1, 0.105},
			"counter":     {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
			"parry":       {0.8, 0.88, 0.96, 1.04, 1.12, 1.2, 1.28, 1.36, 1.44, 1.52, 1.6, 1.68},
		},
		SkillGroups: map[string]string{
			"heavy":       "light",
			"charged":     "light",
			"thrust":      "light",
			"dodgeAttack": "light",
			"jumpAttack":  "light",
			"skillThrust": "skill",
			"jointAttack": "skill",
			"counter":     "exit",
			"parry":       "exit",
		},
		Parameters: map[string]float64{
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084, "ultimateEnergy": 100,
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "exitCooldownMS": exitCooldownMS,
			"buffDurationMS": buffMS, "glowPenetration": glowPenetration, "skillVulnerability": skillVulnerability,
			"thrustEnergy": thrustEnergy,
		},
	},
}

const (
	skillCooldownMS    = 24000
	exitCooldownMS     = 24000
	buffMS             = 24000
	glowPenetration    = .10
	skillVulnerability = .10
	heavyEnergy        = 3 * .61
	chargedEnergy      = 9 * .2199
	skillEnergy        = 9 * .2
	thrustEnergy       = combat.Missing
)

// 第一段15%、第二段32%、第三段45%、第四段50%、第五段60%，合计202%。
var lightRatios = [...]float64{15, 32, 45, 50, 60}
var lightEnergy = [...]float64{.67, 4 * .33, 6 * .27, 4 * .3799, 5 * .2099}
var markElements = [...]string{"fire", "wind", "earth", "wood", "ice", "water", "thunder", "light", "dark"}
