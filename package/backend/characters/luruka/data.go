package luruka

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	wisdomMS            = 10000
	wisdomCrit          = .10
	wisdomCritCap       = .20
	wisdomHPStep        = 1600
	vigorTicks          = 6
	vigorTickMS         = 2000
	vigorHealRatio      = .03
	prayerCritDamage    = .15
	prayerCritDamageCap = .30
	prayerHPStep        = 1000
	bonusPerHPStep      = .01
	heavyEnergy         = 9 * .7599
	lightSteps          = 3
	buffMS              = 24000
	skillCooldownMS     = 24000
	exitCooldownMS      = 24000
	wisdomHits          = 8
	wisdomTickMS        = 1000
	courageMS           = 40000
	courageTickMS       = 2000
	fastHeavyMS         = 750
	overloadPerMark     = .4
)

var lightWeights = [lightSteps]float64{20, 30, 92}
var lightEnergy = [lightSteps]float64{2 * .37, 2 * .4799, 10 * .2899}

var definition = combat.Definition{
	ID: "luruka", Name: "璐璐卡", Role: "赋予", Element: "water", SecondaryElement: "ice",
	Levels: public.WithBreakPower(375, map[int]combat.Stats{
		1:   public.Stats(51, 267, 3, 7),
		10:  public.Stats(88, 459, 12, 17),
		20:  public.Stats(130, 676, 22, 29),
		30:  public.Stats(181, 949, 33, 41),
		40:  public.Stats(233, 1223, 43, 59),
		50:  public.Stats(316, 1656, 62, 83),
		60:  public.Stats(398, 2089, 82, 106),
		70:  public.Stats(481, 2526, 103, 130),
		80:  public.Stats(574, 3015, 124, 166),
		90:  public.Stats(667, 3508, 144, 201),
		100: public.Stats(750, 3947, 165, 237),
	}),
	// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
	BreakRatios: map[string]float64{
		"涟漪之舞·第1段":  2 * .0916,
		"涟漪之舞·第2段":  2 * .1208,
		"涟漪之舞·第3段":  10 * .0725,
		"涟漪之舞·三阶蓄力": .1898,
		"智慧之灵":      0,
		"勇气之灵·降临":   0,
		"勇气之灵·啃咬":   0,
		"勇气之灵·撕裂":   0,
		"勇气之灵·冰锥":   0,
		"万灵的誓约":     1.9416,
	},
	Skills: map[string][]float64{
		"light":       {1.42, 1.56, 1.7, 1.85, 1.99, 2.13, 2.27, 2.41, 2.56, 2.7, 2.84, 2.98},
		"defenseDown": {0.1, 0.11, 0.12, 0.13, 0.14, 0.15, 0.16, 0.17, 0.18, 0.19, 0.2, 0.21},
		"heavyOne":    {0.25, 0.28, 0.3, 0.33, 0.35, 0.38, 0.4, 0.43, 0.45, 0.48, 0.5, 0.53},
		"heavyTwo":    {1.3, 1.43, 1.56, 1.69, 1.82, 1.95, 2.08, 2.21, 2.34, 2.47, 2.6, 2.73},
		"heavy":       {2.4, 2.64, 2.88, 3.12, 3.36, 3.6, 3.84, 4.08, 4.32, 4.56, 4.8, 5.04},
		"dodgeAttack": {0.3, 0.33, 0.36, 0.39, 0.42, 0.45, 0.48, 0.51, 0.54, 0.57, 0.6, 0.63},
		"jumpAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"skill":       {1.6, 1.76, 1.92, 2.08, 2.24, 2.4, 2.56, 2.72, 2.88, 3.04, 3.2, 3.36},
		"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"ultimate":    {1.5, 1.65, 1.8, 1.95, 2.1, 2.25, 2.4, 2.55, 2.7, 2.85, 3, 3.15},
		"crit":        {0.1, 0.11, 0.12, 0.13, 0.14, 0.15, 0.16, 0.17, 0.18, 0.19, 0.2, 0.21},
		"arrival":     {1.7, 1.87, 2.04, 2.21, 2.38, 2.55, 2.72, 2.89, 3.06, 3.23, 3.4, 3.57},
		"bite":        {0.28, 0.31, 0.34, 0.36, 0.39, 0.42, 0.45, 0.48, 0.5, 0.53, 0.56, 0.59},
		"tear":        {0.35, 0.39, 0.42, 0.46, 0.49, 0.53, 0.56, 0.6, 0.63, 0.67, 0.7, 0.74},
		"icicle":      {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"counter":     {0.55, 0.61, 0.66, 0.72, 0.77, 0.83, 0.88, 0.94, 0.99, 1.05, 1.1, 1.16},
		"parry":       {0.7, 0.77, 0.84, 0.91, 0.98, 1.05, 1.12, 1.19, 1.26, 1.33, 1.4, 1.47},
	},
	SkillGroups: map[string]string{
		"light": "light", "defenseDown": "light", "heavyOne": "light", "heavyTwo": "light", "heavy": "light",
		"dodgeAttack": "light", "jumpAttack": "light", "skill": "skill", "jointAttack": "skill",
		"ultimate": "ultimate", "crit": "ultimate", "arrival": "ultimate", "bite": "ultimate", "tear": "ultimate",
		"icicle": "ultimate", "counter": "exit", "parry": "exit",
	},
	Parameters: map[string]float64{
		"lightSteps": lightSteps, "skillCooldownMS": skillCooldownMS, "exitCooldownMS": exitCooldownMS,
		"buffMS": buffMS, "wisdomMS": wisdomMS, "wisdomHits": wisdomHits, "wisdomTickMS": wisdomTickMS,
		"courageMS": courageMS, "courageTickMS": courageTickMS, "fastHeavyMS": fastHeavyMS,
		"overloadPerMark": overloadPerMark,
		"wisdomCrit":      wisdomCrit, "wisdomCritCap": wisdomCritCap, "wisdomHPStep": wisdomHPStep, "heavyEnergy": heavyEnergy,
		"vigorTicks": vigorTicks, "vigorTickMS": vigorTickMS, "vigorHealRatio": vigorHealRatio,
		"prayerCritDamage": prayerCritDamage, "prayerCritDamageCap": prayerCritDamageCap,
		"prayerHPStep": prayerHPStep, "bonusPerHPStep": bonusPerHPStep,
		"actionDurationMS": combat.Missing, "ultimateEnergy": 100, "energyPerSecond": .417, "benchEnergyPerSecond": .2084,
	},
}
