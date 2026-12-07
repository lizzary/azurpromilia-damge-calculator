package peipei

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	lightTotalPercent        = 322
	chargedEarthTotalPercent = 875
	chargedLightTotalPercent = 570
	heavyEnergy              = 4 * .46
	skillEnergy              = 11 * .3
	enterEnergy              = 4 * .8799
	skillCD                  = 12000
	enterCD                  = 24000
	focusMS                  = 15000
	penetration              = .08
	maxStacks                = 3
)

// 普攻第四段剩余四击各为 22%；强化段数按公测元素轨道合计。
var lightPercent = [...]float64{25, 55, 64, 178}
var lightEnergy = [...]float64{.5, 2 * .5799, 4 * .3, 7 * .4399}
var chargedEarthPercent = [...]float64{135, 200, 240, 300}
var chargedLightPercent = [...]float64{100, 100, 120, 250}
var chargedEnergy = [...]float64{2 * .92, 2 * .92, 5 * .6, 9 * .4399}

var definition = combat.Definition{
	ID: "peipei", Name: "佩佩", Role: "爆发", Element: "earth", SecondaryElement: "light",
	// 101008，地、光两段各自使用该元素的命中数。Q 地伤按 7 × 75% + 300% + 125%。
	BreakRatios: map[string]float64{
		"佩式拳掌·第1段": .125, "佩式拳掌·第2段": 2 * .1458,
		"佩式拳掌·第3段": 4 * .075, "佩式拳掌·第4段": 7 * .1107, "佩式拳掌·重击": 4 * .1145,
		"佩式拳掌·强化重击1": .2291, "佩式拳掌·强化重击1·光": .2291,
		"佩式拳掌·强化重击2": .2291, "佩式拳掌·强化重击2·光": .2291,
		"佩式拳掌·强化重击3": 3 * .15, "佩式拳掌·强化重击3·光": 2 * .15,
		"佩式拳掌·强化重击4": 4 * .1111, "佩式拳掌·强化重击4·光": 5 * .1111,
		"聚阴纳阳": 5 * .0757, "聚阴纳阳·光": 6 * .0757,
		"佩佩元气弹": 9 * .2447, "佩佩元气弹·光": 2 * .2447, "侠佩掌": 4 * .2187,
	},
	Levels: public.WithBreakPower(560, map[int]combat.Stats{
		1:   public.Stats(50, 243, 2, 6),
		10:  public.Stats(86, 417, 11, 15),
		20:  public.Stats(126, 614, 21, 25),
		30:  public.Stats(177, 862, 31, 35),
		40:  public.Stats(227, 1111, 41, 50),
		50:  public.Stats(308, 1505, 59, 70),
		60:  public.Stats(389, 1898, 78, 90),
		70:  public.Stats(469, 2295, 98, 110),
		80:  public.Stats(560, 2739, 118, 140),
		90:  public.Stats(651, 3187, 137, 170),
		100: public.Stats(731, 3585, 157, 200),
	}),
	Skills: map[string][]float64{
		"light":         {3.22, 3.54, 3.86, 4.19, 4.51, 4.83, 5.15, 5.47, 5.8, 6.12, 6.44, 6.76},
		"heavy":         {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
		"chargedEarth":  {8.75, 9.63, 10.5, 11.38, 12.25, 13.13, 14, 14.88, 15.75, 16.63, 17.5, 18.38},
		"chargedLight":  {5.7, 6.27, 6.84, 7.41, 7.98, 8.55, 9.12, 9.69, 10.26, 10.83, 11.4, 11.97},
		"chargedBonus":  {0.2, 0.2, 0.2, 0.2, 0.2, 0.2, 0.2, 0.2, 0.2, 0.2, 0.2, 0.2},
		"dodgeAttack":   {0.55, 0.61, 0.66, 0.72, 0.77, 0.83, 0.88, 0.94, 0.99, 1.05, 1.1, 1.16},
		"jumpAttack":    {0.65, 0.72, 0.78, 0.85, 0.91, 0.98, 1.04, 1.11, 1.17, 1.24, 1.3, 1.37},
		"skill":         {1.8, 1.98, 2.16, 2.34, 2.52, 2.7, 2.88, 3.06, 3.24, 3.42, 3.6, 3.78},
		"skillLight":    {1.8, 1.98, 2.16, 2.34, 2.52, 2.7, 2.88, 3.06, 3.24, 3.42, 3.6, 3.78},
		"jointAttack":   {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"ultimate":      {9.5, 10.45, 11.4, 12.35, 13.3, 14.25, 15.2, 16.15, 17.1, 18.05, 19, 19.95},
		"ultimateLight": {3.75, 4.13, 4.5, 4.88, 5.25, 5.63, 6, 6.38, 6.75, 7.13, 7.5, 7.88},
		"ultimateBonus": {0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3},
		"enter":         {2.5, 2.75, 3, 3.25, 3.5, 3.75, 4, 4.25, 4.5, 4.75, 5, 5.25},
		"counter":       {1.3, 1.43, 1.56, 1.69, 1.82, 1.95, 2.08, 2.21, 2.34, 2.47, 2.6, 2.73},
		"parry":         {1.2, 1.32, 1.44, 1.56, 1.68, 1.8, 1.92, 2.04, 2.16, 2.28, 2.4, 2.52},
	},
	SkillGroups: map[string]string{
		"light":         "light",
		"heavy":         "light",
		"chargedEarth":  "light",
		"chargedLight":  "light",
		"chargedBonus":  "light",
		"dodgeAttack":   "light",
		"jumpAttack":    "light",
		"skill":         "skill",
		"skillLight":    "skill",
		"jointAttack":   "skill",
		"ultimate":      "ultimate",
		"ultimateLight": "ultimate",
		"ultimateBonus": "ultimate",
		"enter":         "enter",
		"counter":       "enter",
		"parry":         "enter",
	},
	Parameters: map[string]float64{
		"lightSteps":           4,
		"skillCooldownMS":      skillCD,
		"enterCooldownMS":      enterCD,
		"focusMS":              focusMS,
		"penetrationPerStack":  penetration,
		"maxPenetrationStacks": maxStacks,
		"energyPerSecond":      .417,
		"benchEnergyPerSecond": .2084,
		"actionDurationMS":     combat.Missing,
		"ultimateEnergy":       100,
	},
}
