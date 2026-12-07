package kataru

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "kataru", Name: "卡塔露", Role: "赋予", Element: "earth", SecondaryElement: "fire",
		Levels: public.WithBreakPower(375, map[int]combat.Stats{
			1:   public.Stats(42, 244, 3, 6),
			10:  public.Stats(73, 420, 12, 17),
			20:  public.Stats(107, 619, 23, 28),
			30:  public.Stats(149, 869, 34, 39),
			40:  public.Stats(192, 1120, 45, 57),
			50:  public.Stats(260, 1516, 64, 79),
			60:  public.Stats(328, 1913, 85, 102),
			70:  public.Stats(396, 2312, 107, 125),
			80:  public.Stats(473, 2760, 128, 159),
			90:  public.Stats(550, 3212, 150, 193),
			100: public.Stats(618, 3614, 171, 228),
		}),
		// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
		BreakRatios: map[string]float64{
			"坚盾乱打·第1段":       2 * .1333,
			"坚盾乱打·第2段":       5 * .0866,
			"坚盾乱打·第3段/fire":  2 * .0861,
			"坚盾乱打·第3段/earth": 4 * .0861,
			"坚盾乱打·反击":        1,
			"掩身冲锋":           13 * .0865,
			"弯角的意志":          combat.Missing,
			"不屈者":            3 * .1666,
		},
		Skills: map[string][]float64{
			"light":       {1.07, 1.18, 1.28, 1.39, 1.5, 1.61, 1.71, 1.82, 1.93, 2.03, 2.14, 2.25},
			"lightEarth":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"heavy":       {0.94, 1.03, 1.13, 1.22, 1.32, 1.41, 1.5, 1.6, 1.69, 1.79, 1.88, 1.97},
			"dodgeAttack": {0.18, 0.2, 0.22, 0.23, 0.25, 0.27, 0.29, 0.31, 0.32, 0.34, 0.36, 0.38},
			"jumpAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"skill":       {3.25, 3.58, 3.9, 4.23, 4.55, 4.88, 5.2, 5.53, 5.85, 6.18, 6.5, 6.83},
			"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":    {5.5, 6.05, 6.6, 7.15, 7.7, 8.25, 8.8, 9.35, 9.9, 10.45, 11, 11.55},
			"exit":        {1.5, 1.65, 1.8, 1.95, 2.1, 2.25, 2.4, 2.55, 2.7, 2.85, 3, 3.15},
			"counter":     {0.86, 0.95, 1.03, 1.12, 1.2, 1.29, 1.38, 1.46, 1.55, 1.63, 1.72, 1.81},
			"parry":       {1.5, 1.65, 1.8, 1.95, 2.1, 2.25, 2.4, 2.55, 2.7, 2.85, 3, 3.15},
		},
		SkillGroups: map[string]string{
			"lightEarth":  "light",
			"heavy":       "light",
			"dodgeAttack": "light",
			"jumpAttack":  "light",
			"jointAttack": "skill",
			"counter":     "exit",
			"parry":       "exit",
		},
		Parameters: map[string]float64{
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084, "ultimateEnergy": 100,
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "exitCooldownMS": exitCooldownMS,
			"counterDurationMS": counterDurationMS, "buffDurationMS": effectMS,
			"heavyShieldRatio": guardShieldRatio, "ultimateShieldRatio": ultimateShieldRatio,
			"exitAttackRatio": exitAttackRatio, "skillVulnerability": skillVulnerability, "overloadRatio": overloadRatio,
			"talentCooldownMS": talentCooldownMS, "skillReductionMS": skillReductionMS,
		},
	},
}

const (
	skillCooldownMS     = 24000
	exitCooldownMS      = 24000
	effectMS            = 24000
	counterDurationMS   = 3000
	guardShieldRatio    = 2
	ultimateShieldRatio = 4
	exitAttackRatio     = .20
	skillVulnerability  = .10
	overloadRatio       = .40
	talentCooldownMS    = 10000
	skillReductionMS    = 1000
	heavyEnergy         = 8 * .5
	skillEnergy         = 13 * .3499
	exitEnergy          = 3 * .67
)

var lightFire = [...]float64{24, 48, 35}
var lightEnergy = [...]float64{2 * .5299, 5 * .3499, 6 * .34}
