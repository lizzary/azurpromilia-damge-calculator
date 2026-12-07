package symphoria

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	skillCooldownMS  = 18000
	enterCooldownMS  = 24000
	lumiIntervalMS   = combat.Missing // 公测轨道尚未给出自动攻击间隔，模拟按一秒。
	breathMS         = 15000
	whispersRequired = 10
	bloomsRequired   = 4
	breathBonus      = .18
	overloadPerMark  = .4
)

// 按普攻单箭和整套倍率还原三段（15 + 2×15 + 3×22 = 111）。
var lightHits = [...]int{1, 2, 3}
var lightPercent = [...]float64{15, 30, 66}
var lightEnergy = [...]float64{.67, 2 * .3799, 3 * .67}

const heavyEnergy = 2 * .6299
const skillEnergy = 9 * .43
const enterEnergy = 2 * .3499

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "symphoria", Name: "西芙莉雅", Role: "猛攻", Element: "wind", SecondaryElement: "wood",
		// 107001，E 木伤四击，风弹五击。露米每轮按一级总倍率与子弹单击倍率还原。
		BreakRatios: map[string]float64{
			"疾风之箭·第1段": .1666, "疾风之箭·第2段": 2 * .0958, "疾风之箭·第3段": 3 * .1666,
			"疾风之箭·重击": 2 * .1583, "绽放": .1583, "露米·重击": 5 * .10,
			"穿流之舞": 4 * .1083, "穿流之舞·风": 5 * .1083, "露米·穿流之舞": 5 * .10,
			"露米·自动攻击": 3 * .1833, "烈风回旋曲": 6 * .1416, "余音之痕": 2 * .0883,
		},
		Levels: public.WithBreakPower(375, map[int]combat.Stats{
			1:   public.Stats(50, 240, 2, 12),
			10:  public.Stats(87, 412, 11, 31),
			20:  public.Stats(128, 607, 21, 52),
			30:  public.Stats(179, 852, 30, 73),
			40:  public.Stats(230, 1098, 40, 105),
			50:  public.Stats(311, 1487, 57, 147),
			60:  public.Stats(393, 1876, 76, 190),
			70:  public.Stats(475, 2268, 95, 232),
			80:  public.Stats(566, 2707, 114, 295),
			90:  public.Stats(658, 3150, 133, 359),
			100: public.Stats(740, 3544, 153, 422),
		}),
		Skills: map[string][]float64{
			"light":        {1.11, 1.22, 1.33, 1.44, 1.55, 1.67, 1.78, 1.89, 2, 2.11, 2.22, 2.33},
			"movingShot":   {0.32, 0.35, 0.38, 0.42, 0.45, 0.48, 0.51, 0.54, 0.58, 0.61, 0.64, 0.67},
			"lumiLight":    {0.12, 0.132, 0.144, 0.156, 0.168, 0.18, 0.192, 0.204, 0.216, 0.228, 0.24, 0.252},
			"heavy":        {0.48, 0.528, 0.576, 0.624, 0.672, 0.72, 0.768, 0.816, 0.864, 0.912, 0.96, 1.008},
			"bloom":        {0.8, 0.88, 0.96, 1.04, 1.12, 1.2, 1.28, 1.36, 1.44, 1.52, 1.6, 1.68},
			"lumiHeavy":    {0.25, 0.28, 0.3, 0.33, 0.35, 0.38, 0.4, 0.43, 0.45, 0.48, 0.5, 0.53},
			"dodge":        {0.54, 0.59, 0.65, 0.7, 0.76, 0.81, 0.86, 0.92, 0.97, 1.03, 1.08, 1.13},
			"jump":         {0.45, 0.5, 0.54, 0.59, 0.63, 0.68, 0.72, 0.77, 0.81, 0.86, 0.9, 0.95},
			"skill":        {0.8, 0.88, 0.96, 1.04, 1.12, 1.2, 1.28, 1.36, 1.44, 1.52, 1.6, 1.68},
			"skillWind":    {0.75, 0.83, 0.9, 0.98, 1.05, 1.13, 1.2, 1.28, 1.35, 1.43, 1.5, 1.58},
			"lumiSkill":    {1.2, 1.32, 1.44, 1.56, 1.68, 1.8, 1.92, 2.04, 2.16, 2.28, 2.4, 2.52},
			"jointAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
			"ultimate":     {2, 2.2, 2.4, 2.6, 2.8, 3, 3.2, 3.4, 3.6, 3.8, 4, 4.2},
			"enter":        {0.15, 0.165, 0.18, 0.195, 0.21, 0.225, 0.24, 0.255, 0.27, 0.285, 0.3, 0.315},
			"ground":       {0.2, 0.22, 0.24, 0.26, 0.28, 0.3, 0.32, 0.34, 0.36, 0.38, 0.4, 0.42},
			"counter":      {0.25, 0.28, 0.3, 0.33, 0.35, 0.38, 0.4, 0.43, 0.45, 0.48, 0.5, 0.53},
			"counterArrow": {0.08, 0.088, 0.096, 0.104, 0.112, 0.12, 0.128, 0.136, 0.144, 0.152, 0.16, 0.168},
			"parry":        {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
		},
		SkillGroups: map[string]string{
			"movingShot":   "light",
			"lumiLight":    "light",
			"heavy":        "light",
			"bloom":        "light",
			"lumiHeavy":    "light",
			"dodge":        "light",
			"jump":         "light",
			"skillWind":    "skill",
			"lumiSkill":    "skill",
			"jointAttack":  "skill",
			"ground":       "enter",
			"counter":      "enter",
			"counterArrow": "enter",
			"parry":        "enter",
		},
		Parameters: map[string]float64{
			"actionDurationMS": combat.Missing, "skillCooldownMS": skillCooldownMS, "enterCooldownMS": enterCooldownMS,
			"ultimateEnergy": 100, "energyPerSecond": .417, "benchEnergyPerSecond": .2084,
			"lumiIntervalMS": lumiIntervalMS, "breathMS": breathMS, "whispersRequired": whispersRequired, "bloomsRequired": bloomsRequired, "breathOverloadBonus": breathBonus, "overloadPerMark": overloadPerMark,
		},
	},
}
