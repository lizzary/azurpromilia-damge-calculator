package nono

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	skillCD           = 16000
	enterCD           = 24000
	attackBuff        = .15
	attackBuffMS      = 24000
	overloadPerMark   = .4
	heavyMarkBreak    = .9636 - .3366
	ultimateMarkBreak = 3.0931 - .2145
	heavyEnergy       = 5 * 1.35
	skillEnergy       = 5 * .8299
	enterEnergy       = 5 * .79
)

// 一级普攻各段的逐击倍率之和，按相同占比分配其余等级的总倍率。
var lightWeights = [...]float64{20, 36, 70, 80, 130}
var lightEnergy = [...]float64{2 * .3499, 3 * .33, 5 * .36, 2 * .5799, 6 * .37}

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "nono", Name: "诺诺", Role: "破坏", Element: "earth",
		Levels: public.WithBreakPower(770, map[int]combat.Stats{
			1:   public.Stats(45, 247, 3, 5),
			10:  public.Stats(77, 425, 12, 14),
			20:  public.Stats(113, 626, 22, 24),
			30:  public.Stats(158, 879, 32, 33),
			40:  public.Stats(204, 1133, 42, 48),
			50:  public.Stats(276, 1534, 60, 67),
			60:  public.Stats(348, 1935, 81, 87),
			70:  public.Stats(420, 2339, 101, 106),
			80:  public.Stats(502, 2792, 121, 135),
			90:  public.Stats(583, 3249, 142, 164),
			100: public.Stats(655, 3655, 162, 194),
		}),
		BreakRatios: map[string]float64{
			"咻咻嘿咻·第1段": 2 * .0875, "咻咻嘿咻·第2段": 3 * .0833, "咻咻嘿咻·第3段": 5 * .09,
			"咻咻嘿咻·第4段": 2 * .1458, "咻咻嘿咻·第5段": 6 * .093,
			"咻咻嘿咻·三段蓄力": 5 * .3366, "轰隆隆锤": 5 * .2083, "呼拉拉猛锤": 8 * .2145, "嘭咚锤": 5 * .1966,
		},
		Skills: map[string][]float64{
			"light":       {3.36, 3.7, 4.03, 4.37, 4.7, 5.04, 5.38, 5.71, 6.05, 6.38, 6.72, 7.06},
			"chargeOne":   {.75, .83, .9, .98, 1.05, 1.13, 1.2, 1.28, 1.35, 1.43, 1.5, 1.58},
			"chargeTwo":   {1.2, 1.32, 1.44, 1.56, 1.68, 1.8, 1.92, 2.04, 2.16, 2.28, 2.4, 2.52},
			"heavy":       {1.95, 2.15, 2.34, 2.54, 2.73, 2.93, 3.12, 3.32, 3.51, 3.71, 3.9, 4.1},
			"dodgeAttack": {.4, .44, .48, .52, .56, .6, .64, .68, .72, .76, .8, .84},
			"jumpAttack":  {.55, .61, .66, .72, .77, .83, .88, .94, .99, 1.05, 1.1, 1.16},
			"skill":       {2.1, 2.31, 2.52, 2.73, 2.94, 3.15, 3.36, 3.57, 3.78, 3.99, 4.2, 4.41},
			"jointAttack": {6, 6.6, 7.2, 7.8, 8.4, 9, 9.6, 10.2, 10.8, 11.4, 12, 12.6},
			"ultimate":    {7, 7.7, 8.4, 9.1, 9.8, 10.5, 11.2, 11.9, 12.6, 13.3, 14, 14.7},
			"enter":       {1.15, 1.27, 1.38, 1.5, 1.61, 1.73, 1.84, 1.96, 2.07, 2.19, 2.3, 2.42},
			"counter":     {.6, .66, .72, .78, .84, .9, .96, 1.02, 1.08, 1.14, 1.2, 1.26},
			"parry":       {.71, .78, .85, .92, .99, 1.07, 1.14, 1.21, 1.28, 1.35, 1.42, 1.49},
		},
		SkillGroups: map[string]string{"chargeOne": "light", "chargeTwo": "light", "heavy": "light", "dodgeAttack": "light", "jumpAttack": "light", "jointAttack": "skill", "counter": "enter", "parry": "enter"},
		Parameters: map[string]float64{
			"heavyMarkExtraBreak": heavyMarkBreak, "ultimateMarkExtraBreak": ultimateMarkBreak,
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084, "ultimateEnergy": 100,
			"lightSteps": 5, "actionDurationMS": combat.Missing, "followWindowMS": combat.Missing, "skillCooldownMS": skillCD, "enterCooldownMS": enterCD,
			"attackBonus": attackBuff, "attackBuffMS": attackBuffMS, "overloadPerMark": overloadPerMark,
		},
	},
}
