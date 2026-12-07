package cathbelle

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	lightTotal             = 381
	skillEnergy            = 6 * .4799
	mightBonus             = .30
	breakWindowMS          = 12000
	breakAttackMS          = 15000
	skillCooldown          = 16000
	handoffCooldown        = 24000
	heavyCooldownReduction = 3000
	mightMS                = 12000
	overloadRatio          = .40
	// 已计入本体的普通破韧倍率从强化值中扣除，按每次实际消印替换一击。
	heavyTwoMarkBreak   = .6256 - .2266
	heavyThreeMarkBreak = .3896 - .0903
	ultimateMarkBreak   = 1.2293 - .2175
)

var lightWeights = [...]float64{30, 50, 107, 66, 128}
var lightEnergy = [...]float64{1.83, 2 * .92, 3 * .6999, 3 * .4, 8 * .27}

var heavyEnergy = [...]float64{5 * .6399, 5 * .91, (9 + 2) * .36}

var definition = combat.Definition{
	ID: "cathbelle", Name: "姬瑟贝露", Role: "破坏", Element: "thunder", SecondaryElement: "dark",
	Levels: public.WithBreakPower(770, map[int]combat.Stats{
		1:   public.Stats(45, 244, 3, 6),
		10:  public.Stats(77, 419, 12, 15),
		20:  public.Stats(113, 617, 22, 25),
		30:  public.Stats(158, 866, 32, 35),
		40:  public.Stats(204, 1116, 42, 50),
		50:  public.Stats(276, 1511, 60, 70),
		60:  public.Stats(348, 1906, 80, 90),
		70:  public.Stats(420, 2304, 100, 111),
		80:  public.Stats(502, 2750, 120, 141),
		90:  public.Stats(583, 3200, 140, 171),
		100: public.Stats(655, 3600, 160, 202),
	}),
	BreakRatios: map[string]float64{
		"女仆的清扫·第1段": .4583, "女仆的清扫·第2段": 2 * .2291, "女仆的清扫·第3段": 3 * .175,
		"女仆的清扫·第4段": 3 * .10, "女仆的清扫·第5段": 8 * .0677,
		"女仆的清扫·重击": 5 * .16, "女仆的清扫·重击第二型": 5 * .2266,
		// 第三型按九击蓄力和四击满蓄派生匹配一级总倍率 290%。
		"女仆的清扫·重击第三型": 13 * .0903,
		"女仆的问候礼":      6 * .1194, "女仆的逐客令": 8 * .2175,
		// 入场已确定八击，剩余 54% 伤害的破韧系数未确认。
		"女仆的心得": 8 * .0677,
	},
	Skills: map[string][]float64{
		"light":           {3.81, 4.19, 4.57, 4.95, 5.33, 5.72, 6.1, 6.48, 6.86, 7.24, 7.62, 8},
		"heavy":           {0.61, 0.67, 0.73, 0.79, 0.85, 0.92, 0.98, 1.04, 1.1, 1.16, 1.22, 1.28},
		"heavyTwo":        {1.95, 2.15, 2.34, 2.54, 2.73, 2.93, 3.12, 3.32, 3.51, 3.71, 3.9, 4.1},
		"heavyTwoEarly":   {0.48, 0.53, 0.58, 0.62, 0.67, 0.72, 0.77, 0.82, 0.86, 0.91, 0.96, 1.01},
		"heavyThree":      {2.9, 3.19, 3.48, 3.77, 4.06, 4.35, 4.64, 4.93, 5.22, 5.51, 5.8, 6.09},
		"heavyThreeEarly": {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
		"dodgeAttack":     {0.54, 0.59, 0.65, 0.7, 0.76, 0.81, 0.86, 0.92, 0.97, 1.03, 1.08, 1.13},
		"jumpAttack":      {0.68, 0.75, 0.82, 0.88, 0.95, 1.02, 1.09, 1.16, 1.22, 1.29, 1.36, 1.43},
		"skill":           {3.1, 3.41, 3.72, 4.03, 4.34, 4.65, 4.96, 5.27, 5.58, 5.89, 6.2, 6.51},
		"jointAttack":     {9, 9.9, 10.8, 11.7, 12.6, 13.5, 14.4, 15.3, 16.2, 17.1, 18, 18.9},
		"ultimate":        {10.6, 11.66, 12.72, 13.78, 14.84, 15.9, 16.96, 18.02, 19.08, 20.14, 21.2, 22.26},
		"breakAttack":     {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
		"enter":           {2.58, 2.84, 3.1, 3.35, 3.61, 3.87, 4.13, 4.39, 4.64, 4.9, 5.16, 5.42},
		"counter":         {0.64, 0.7, 0.77, 0.83, 0.9, 0.96, 1.02, 1.09, 1.15, 1.22, 1.28, 1.34},
		"parry":           {2.04, 2.24, 2.45, 2.65, 2.86, 3.06, 3.26, 3.47, 3.67, 3.88, 4.08, 4.28},
	},
	SkillGroups: map[string]string{
		"light":           "light",
		"heavy":           "light",
		"heavyTwo":        "light",
		"heavyTwoEarly":   "light",
		"heavyThree":      "light",
		"heavyThreeEarly": "light",
		"dodgeAttack":     "light",
		"jumpAttack":      "light",
		"skill":           "skill",
		"jointAttack":     "skill",
		"ultimate":        "ultimate",
		"breakAttack":     "ultimate",
		"enter":           "enter",
		"counter":         "enter",
		"parry":           "enter",
	},
	Parameters: map[string]float64{
		"heavyTwoMarkExtraBreak": heavyTwoMarkBreak, "heavyThreeMarkExtraBreak": heavyThreeMarkBreak, "ultimateMarkExtraBreak": ultimateMarkBreak,
		"lightSteps":               5,
		"skillCooldownMS":          skillCooldown,
		"enterCooldownMS":          handoffCooldown,
		"heavyCooldownReductionMS": heavyCooldownReduction,
		"mightMS":                  mightMS,
		"overloadPerMark":          overloadRatio,
		"breakWindowMS":            breakWindowMS,
		"breakAttackMS":            breakAttackMS,
		"breakEfficiency":          mightBonus,
		"energyPerSecond":          0.417,
		"benchEnergyPerSecond":     0.2084,
		"ultimateEnergy":           100,
		"actionDurationMS":         combat.Missing,
	},
}
