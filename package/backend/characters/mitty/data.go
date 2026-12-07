package mitty

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	skillCooldownMS = 24000
	exitCooldownMS  = 24000
	buffMS          = 24000
	huntPerStack    = .06
	maxHunt         = 3
	orbMS           = 2000
	orbHits         = 12
	attackBonus     = .1
	thunderBonus    = .2
	energySeconds   = 10
	energyPerTick   = 1
)

var lightPercent = [...]float64{30, 60, 80}
var lightEnergy = [...]float64{2 * .5799, 3 * .56, 4 * .5799}

const arrowEnergy = 2.5699
const skillEnergy = 11 * .34
const exitEnergy = 11 * .27

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "mitty", Name: "米蒂", Role: "增幅", Element: "thunder",
		Levels: public.WithBreakPower(375, map[int]combat.Stats{
			1:   public.Stats(43, 242, 2, 8),
			10:  public.Stats(75, 415, 11, 20),
			20:  public.Stats(110, 612, 21, 33),
			30:  public.Stats(153, 859, 31, 47),
			40:  public.Stats(197, 1107, 41, 67),
			50:  public.Stats(267, 1499, 59, 94),
			60:  public.Stats(337, 1891, 78, 120),
			70:  public.Stats(407, 2286, 98, 147),
			80:  public.Stats(486, 2728, 118, 188),
			90:  public.Stats(565, 3175, 137, 228),
			100: public.Stats(635, 3572, 157, 268),
		}),
		// 公测 3217420 单段破韧倍率按本卡实际命中数合计。
		BreakRatios: map[string]float64{
			"破空箭·第1段": 2 * .1458,
			"破空箭·第2段": 3 * .1388,
			"破空箭·第3段": 4 * .1458,
			"破空箭·满蓄力": .6416,
			"闪电球":     .0833,
			"迅风箭":     11 * .0848,
			"雷电强袭":    4 * .4166,
			"闪电链":     .0925,
			"唤雷箭":     11 * .0681,
		},
		Skills: map[string][]float64{
			"light":       {1.7, 1.87, 2.04, 2.21, 2.38, 2.55, 2.72, 2.89, 3.06, 3.23, 3.4, 3.57},
			"shortHeavy":  {0.25, 0.28, 0.3, 0.33, 0.35, 0.38, 0.4, 0.43, 0.45, 0.48, 0.5, 0.53},
			"mediumHeavy": {0.2, 0.22, 0.24, 0.26, 0.28, 0.3, 0.32, 0.34, 0.36, 0.38, 0.4, 0.42},
			"weakOrb":     {0.08, 0.088, 0.096, 0.104, 0.112, 0.12, 0.128, 0.136, 0.144, 0.152, 0.16, 0.168},
			"heavy":       {1.4, 1.54, 1.68, 1.82, 1.96, 2.1, 2.24, 2.38, 2.52, 2.66, 2.8, 2.94},
			"orb":         {0.08, 0.088, 0.096, 0.104, 0.112, 0.12, 0.128, 0.136, 0.144, 0.152, 0.16, 0.168},
			"dodge":       {0.24, 0.26, 0.29, 0.31, 0.34, 0.36, 0.38, 0.41, 0.43, 0.46, 0.48, 0.5},
			"jump":        {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"skill":       {2.1, 2.31, 2.52, 2.73, 2.94, 3.15, 3.36, 3.57, 3.78, 3.99, 4.2, 4.41},
			"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":    {3.4, 3.74, 4.08, 4.42, 4.76, 5.1, 5.44, 5.78, 6.12, 6.46, 6.8, 7.14},
			"chain":       {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
			"exit":        {0.05, 0.055, 0.06, 0.065, 0.07, 0.075, 0.08, 0.085, 0.09, 0.095, 0.1, 0.105},
			"counter":     {0.75, 0.83, 0.9, 0.98, 1.05, 1.13, 1.2, 1.28, 1.35, 1.43, 1.5, 1.58},
			"parry":       {1.31, 1.44, 1.57, 1.7, 1.83, 1.97, 2.1, 2.23, 2.36, 2.49, 2.62, 2.75},
		},
		SkillGroups: map[string]string{
			"shortHeavy":  "light",
			"mediumHeavy": "light",
			"weakOrb":     "light",
			"heavy":       "light",
			"orb":         "light",
			"dodge":       "light",
			"jump":        "light",
			"jointAttack": "skill",
			"chain":       "ultimate",
			"counter":     "exit",
			"parry":       "exit",
		},
		Parameters: map[string]float64{
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "exitCooldownMS": exitCooldownMS,
			"ultimateEnergy": 100, "energyPerSecond": .417, "benchEnergyPerSecond": .2084,
			"buffMS": buffMS, "huntPerStack": huntPerStack, "maxHunt": maxHunt, "orbMS": orbMS, "orbHits": orbHits, "attackBonus": attackBonus, "thunderBonus": thunderBonus, "energyPerTick": energyPerTick, "energySeconds": energySeconds,
		},
	},
}
