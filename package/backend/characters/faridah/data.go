package faridah

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	lightTotal             = 263
	heavyEnergy            = 6 * .4399
	skillEnergy            = 6 * .56
	enterEnergy            = 7 * .6299
	skillMarks             = 2
	ultimateMarks          = 2
	skillCooldownMS        = 18000
	enterCooldownMS        = 24000
	pursuitWindowMS        = 2000
	exposedMS              = 15000
	brandBonus             = .15
	pursuitBonus           = .10
	overloadPerMark        = .40
	secondPursuitMarkBreak = .4835 - .056
	thirdPursuitMarkBreak  = 4 * (.2595 - .1312)
	ultimateMarkBreak      = 1.7321 - .25
	wingMS                 = 24000
	wingCrit               = .08
	maxStacks              = 6
)

var lightRatios = [...]float64{48, 50, 60, 105}
var lightEnergy = [...]float64{2 * .3499, 6 * .23, 5 * .33, 5 * .2899}

// 后两段未完整还原命中窗口，按技能总倍率和单击倍率估算命中数。
var pursuitEnergy = [...]float64{5 * .23, 11 * .2199, 4 * .5299}

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "faridah", Name: "法兰塔", Role: "破坏", Element: "wind", SecondaryElement: "thunder",
		Levels: public.WithBreakPower(770, map[int]combat.Stats{
			1:   public.Stats(54, 256, 3, 5),
			10:  public.Stats(93, 439, 12, 14),
			20:  public.Stats(137, 647, 23, 24),
			30:  public.Stats(191, 909, 33, 33),
			40:  public.Stats(245, 1171, 44, 48),
			50:  public.Stats(332, 1586, 63, 67),
			60:  public.Stats(419, 2001, 84, 87),
			70:  public.Stats(506, 2419, 105, 106),
			80:  public.Stats(604, 2887, 126, 135),
			90:  public.Stats(702, 3360, 147, 164),
			100: public.Stats(789, 3780, 168, 194),
		}),
		BreakRatios: map[string]float64{
			"疾风投羽·第1段": 2 * .0875, "疾风投羽·第2段": 6 * .0583, "疾风投羽·第3段": 5 * .0816, "疾风投羽·第4段": 5 * .0733,
			"疾风投羽·追击1": 5 * .0566, "疾风投羽·追击2": 11 * .056, "疾风投羽·追击3": 4 * .1312,
			"疾风投羽·重击": 6 * .1111, "斩彻裂空": 6 * .1388, "风暴再临": 8 * .25, "追猎之翼": 7 * .1583,
		},
		Skills: map[string][]float64{
			"light":           {2.63, 2.89, 3.16, 3.42, 3.68, 3.95, 4.21, 4.47, 4.73, 5, 5.26, 5.52},
			"pursuit1":        {1.05, 1.16, 1.26, 1.37, 1.47, 1.58, 1.68, 1.79, 1.89, 2, 2.1, 2.21},
			"pursuit2":        {1.5, 1.65, 1.8, 1.95, 2.1, 2.25, 2.4, 2.55, 2.7, 2.85, 3, 3.15},
			"pursuit3":        {1.8, 1.98, 2.16, 2.34, 2.52, 2.7, 2.88, 3.06, 3.24, 3.42, 3.6, 3.78},
			"heavy":           {1, 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 2, 2.1},
			"dodgeAttack":     {0.51, 0.56, 0.61, 0.66, 0.71, 0.77, 0.82, 0.87, 0.92, 0.97, 1.02, 1.07},
			"jumpAttack":      {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
			"skill":           {2.25, 2.48, 2.7, 2.93, 3.15, 3.38, 3.6, 3.83, 4.05, 4.28, 4.5, 4.73},
			"jointAttack":     {9, 9.9, 10.8, 11.7, 12.6, 13.5, 14.4, 15.3, 16.2, 17.1, 18, 18.9},
			"ultimate":        {11.1, 12.21, 13.32, 14.43, 15.54, 16.65, 17.76, 18.87, 19.98, 21.09, 22.2, 23.31},
			"breakEfficiency": {0.2, 0.22, 0.24, 0.26, 0.28, 0.3, 0.32, 0.34, 0.36, 0.38, 0.4, 0.42},
			"enter":           {1.85, 2.04, 2.22, 2.41, 2.59, 2.78, 2.96, 3.15, 3.33, 3.52, 3.7, 3.89},
			"counter":         {1.09, 1.2, 1.31, 1.42, 1.53, 1.64, 1.74, 1.85, 1.96, 2.07, 2.18, 2.29},
			"parry":           {0.92, 1.01, 1.1, 1.2, 1.29, 1.38, 1.47, 1.56, 1.66, 1.75, 1.84, 1.93},
		},
		SkillGroups: map[string]string{"pursuit1": "light", "pursuit2": "light", "pursuit3": "light", "heavy": "light", "dodgeAttack": "light", "jumpAttack": "light", "jointAttack": "skill", "breakEfficiency": "ultimate", "counter": "enter", "parry": "enter"},
		Parameters: map[string]float64{
			"secondPursuitMarkExtraBreak": secondPursuitMarkBreak, "thirdPursuitMarkExtraBreak": thirdPursuitMarkBreak, "ultimateMarkExtraBreak": ultimateMarkBreak,
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084, "ultimateEnergy": 100,
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "enterCooldownMS": enterCooldownMS,
			"pursuitWindowMS": pursuitWindowMS, "brandBonus": brandBonus, "pursuitBonus": pursuitBonus, "overloadPerMark": overloadPerMark,
			"wingCritPerStack": wingCrit, "wingMS": wingMS, "maxStacks": maxStacks, "exposedMS": exposedMS,
		},
	},
}
