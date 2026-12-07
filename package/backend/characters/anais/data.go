package anais

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "anais", Name: "艾妮丝", Role: "赋予", Element: "light", SecondaryElement: "earth",
		Levels: public.WithBreakPower(375, map[int]combat.Stats{
			1:   public.Stats(43, 252, 3, 7),
			10:  public.Stats(74, 434, 12, 18),
			20:  public.Stats(109, 639, 22, 30),
			30:  public.Stats(153, 897, 32, 42),
			40:  public.Stats(196, 1156, 42, 60),
			50:  public.Stats(266, 1565, 60, 84),
			60:  public.Stats(336, 1974, 80, 108),
			70:  public.Stats(405, 2387, 100, 132),
			80:  public.Stats(484, 2849, 120, 168),
			90:  public.Stats(562, 3315, 140, 204),
			100: public.Stats(632, 3730, 160, 240),
		}),
		// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
		BreakRatios: map[string]float64{
			"慈爱的惩戒·第1段":      2 * .0458,
			"慈爱的惩戒·第2段":      3 * .0694,
			"慈爱的惩戒·第3段":      7 * .1202,
			"慈爱的惩戒·重击":       3 * .1805,
			"慈爱的惩戒·重击第二型":    14 * .0595,
			"不许捣乱哦":          5 * .0916,
			"治疗时间到":          8 * .1802,
			"治疗时间到·超限/light": .0937,
		},
		Skills: map[string][]float64{
			"light":       {1.39, 1.53, 1.67, 1.81, 1.95, 2.09, 2.22, 2.36, 2.5, 2.64, 2.78, 2.92},
			"heavy":       {0.66, 0.73, 0.79, 0.86, 0.92, 0.99, 1.06, 1.12, 1.19, 1.25, 1.32, 1.39},
			"charged":     {2.24, 2.46, 2.69, 2.91, 3.14, 3.36, 3.58, 3.81, 4.03, 4.26, 4.48, 4.7},
			"dodgeAttack": {0.18, 0.2, 0.22, 0.23, 0.25, 0.27, 0.29, 0.31, 0.32, 0.34, 0.36, 0.38},
			"jumpAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"skill":       {1.36, 1.5, 1.63, 1.77, 1.9, 2.04, 2.18, 2.31, 2.45, 2.58, 2.72, 2.86},
			"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":    {2.8, 3.08, 3.36, 3.64, 3.92, 4.2, 4.48, 4.76, 5.04, 5.32, 5.6, 5.88},
			"exit":        {0.08, 0.08, 0.08, 0.08, 0.08, 0.08, 0.08, 0.08, 0.08, 0.08, 0.08, 0.08},
			"counter":     {0.45, 0.5, 0.54, 0.59, 0.63, 0.68, 0.72, 0.77, 0.81, 0.86, 0.9, 0.95},
			"parry":       {0.64, 0.7, 0.77, 0.83, 0.9, 0.96, 1.02, 1.09, 1.15, 1.22, 1.28, 1.34},
		},
		SkillGroups: map[string]string{
			"heavy":       "light",
			"charged":     "light",
			"dodgeAttack": "light",
			"jumpAttack":  "light",
			"jointAttack": "skill",
			"counter":     "exit",
			"parry":       "exit",
		},
		Parameters: map[string]float64{
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084, "ultimateEnergy": 100,
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "exitCooldownMS": exitCooldownMS,
			"buffDurationMS": buffMS, "healingDurationMS": healingMS, "healIntervalMS": healIntervalMS,
			"normalHealRatio": normalHeal, "skillHealRatio": skillHeal, "periodicHealRatio": tickHeal,
			"skillAttackPct": skillAttack, "heavyDamageBonus": heavyBuff, "overloadRatio": overloadRatio,
			"lowHPThreshold": .5, "lowHPHealBonus": .30,
		},
	},
}

const (
	skillCooldownMS = 24000
	exitCooldownMS  = 24000
	buffMS          = 24000
	healingMS       = 20000
	healIntervalMS  = 2000
	normalHeal      = .003
	skillHeal       = .06
	tickHeal        = .02
	skillAttack     = .08
	heavyBuff       = .15
	overloadRatio   = .40
	skillEnergy     = 5 * .37
	heavyEnergy     = 3 * .72
	chargedEnergy   = 14 * .2399
)

var lightRatios = [...]float64{10, 24, 105}
var lightEnergy = [...]float64{2 * .18, 3 * .28, 7 * .4799}
