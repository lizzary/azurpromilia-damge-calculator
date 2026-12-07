package metsa

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	heavyEnergy        = 7 * .46
	butterflyHealRatio = .03
	seedDamage         = .04
	seedBonusCap       = .08
	seedHPStep         = 4000
	prayerDamage       = .16
	prayerBonusCap     = .32
	prayerHPStep       = 1000
	bonusPerHPStep     = .01
	lightSteps         = 4
	buffMS             = 24000
	skillCooldownMS    = 24000
	exitCooldownMS     = 24000
	overloadPerMark    = .4
	maxSeedStacks      = 4
	lightEnergy        = combat.Missing
	skillHitEnergy     = combat.Missing
)

// 各段缺总命中数，回能只计可确认的最少命中。
var confirmedLightEnergy = [lightSteps]float64{.17, .7799, 2 * .2599, .36}

var definition = combat.Definition{
	ID: "metsa", Name: "米砂", Role: "赋予", Element: "wood", SecondaryElement: "wind",
	// 107002，普攻现有单击原值不足以反推各段接触总数。浮茵按形态 0 的 360% / 20%。
	BreakRatios: map[string]float64{
		"轻语·第1段": combat.Missing, "轻语·第2段": combat.Missing,
		"轻语·第3段": combat.Missing, "轻语·第4段": combat.Missing,
		"轻语·重击": 7 * .1142, "浮茵": 18 * .0666, "森之祈愿": 5 * .36,
	},
	Levels: public.WithBreakPower(375, map[int]combat.Stats{
		1:   public.Stats(51, 269, 3, 6),
		10:  public.Stats(88, 462, 12, 17),
		20:  public.Stats(129, 681, 22, 28),
		30:  public.Stats(181, 956, 33, 40),
		40:  public.Stats(232, 1232, 43, 57),
		50:  public.Stats(315, 1668, 62, 80),
		60:  public.Stats(397, 2104, 82, 103),
		70:  public.Stats(479, 2544, 103, 126),
		80:  public.Stats(572, 3036, 124, 161),
		90:  public.Stats(665, 3533, 144, 195),
		100: public.Stats(747, 3975, 165, 230),
	}),
	Skills: map[string][]float64{
		"light":        {3.55, 3.91, 4.26, 4.62, 4.97, 5.33, 5.68, 6.04, 6.39, 6.75, 7.1, 7.46},
		"thorns":       {0.1, 0.11, 0.12, 0.13, 0.14, 0.15, 0.16, 0.17, 0.18, 0.19, 0.2, 0.21},
		"heavy":        {1.05, 1.16, 1.26, 1.37, 1.47, 1.58, 1.68, 1.79, 1.89, 2, 2.1, 2.21},
		"dodgeAttack":  {0.3, 0.33, 0.36, 0.39, 0.42, 0.45, 0.48, 0.51, 0.54, 0.57, 0.6, 0.63},
		"jumpAttack":   {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"skill":        {3.6, 3.96, 4.32, 4.68, 5.04, 5.4, 5.76, 6.12, 6.48, 6.84, 7.2, 7.56},
		"jointAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"ultimate":     {6.25, 6.88, 7.5, 8.13, 8.75, 9.38, 10, 10.63, 11.25, 11.88, 12.5, 13.13},
		"ultimateHeal": {0.06, 0.066, 0.072, 0.078, 0.084, 0.09, 0.096, 0.102, 0.108, 0.114, 0.12, 0.126},
		"exit":         {0.02, 0.022, 0.024, 0.026, 0.028, 0.03, 0.032, 0.034, 0.036, 0.038, 0.04, 0.042},
		"counter":      {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
		"parry":        {0.95, 1.05, 1.14, 1.24, 1.33, 1.43, 1.52, 1.62, 1.71, 1.81, 1.9, 2},
	},
	SkillGroups: map[string]string{
		"light": "light", "thorns": "light", "heavy": "light", "dodgeAttack": "light", "jumpAttack": "light",
		"skill": "skill", "jointAttack": "skill", "ultimate": "ultimate", "ultimateHeal": "ultimate",
		"exit": "exit", "counter": "exit", "parry": "exit",
	},
	Parameters: map[string]float64{
		"lightSteps": lightSteps, "skillCooldownMS": skillCooldownMS, "exitCooldownMS": exitCooldownMS,
		"buffMS": buffMS, "maxSeedStacks": maxSeedStacks, "overloadPerMark": overloadPerMark,
		"actionDurationMS": combat.Missing, "ultimateEnergy": 100, "energyPerSecond": .417, "benchEnergyPerSecond": .2084,
		"seedDamage": seedDamage, "seedBonusCap": seedBonusCap, "seedHPStep": seedHPStep,
		"prayerDamage": prayerDamage, "prayerBonusCap": prayerBonusCap, "prayerHPStep": prayerHPStep,
		"bonusPerHPStep": bonusPerHPStep, "butterflyHealRatio": butterflyHealRatio, "heavyEnergy": heavyEnergy,
		"lightEnergy": lightEnergy, "skillHitEnergy": skillHitEnergy,
	},
}
