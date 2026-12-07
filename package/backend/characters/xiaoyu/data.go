package xiaoyu

import "azurpromilia/combat"

const (
	bondDuration      = 10000
	bondStrength      = 0.25
	bondThreshold     = 100
	bondMarks         = 2
	gaugePerHeavy     = 7 * 5 // 单木桩吃满：5 × 15% + 2 × 35% = 145%。
	gaugePerSpecial   = 40
	jadeDuration      = 8000
	jadeAttack        = 0.04
	jadeMaxStacks     = 4
	skillCooldown     = 16000
	enterCooldown     = 24000
	overloadPerMark   = 0.4
	ordinaryStages    = 5
	bondStages        = 3
	skillEnergy       = 8 * .36
	enterEnergy       = 8 * .4
	heavyEnergy       = 7 * .36
	bondHeavyEnergy   = 5 * .43
	specialEnergy     = 8 * .37
	bondSpecialEnergy = 12 * .17
)

// 公测逐击回能。普攻三、四段缺完整命中数；已知其余段合计198%，
// 剩下160%均摊为80%：三段按10击×8%，四段按4击×20%。
var lightEnergy = [...]float64{.67, 4 * .2899, 10 * .1599, 4 * .25, 8 * .15}
var bondLightEnergy = [...]float64{9 * .27, 12 * .2099, 5 * .27}

// 强化三段在星原档案室的公测轨道与 BWIKI 的 380% 整套倍率吻合。
// 第一段 6×10+3×20，第二段 4×30+8×5，末段 5×20。
var bondLightShares = [...]float64{120.0 / 380, 160.0 / 380, 100.0 / 380}

func stats(attack, hp, defense, strength float64) combat.Stats {
	return combat.Stats{Attack: attack, HP: hp, Defense: defense, BreakPower: 375, Strength: strength, CritRate: .05, CritDamage: 1.5}
}

var Character = combat.Character{
	New: func(combat.Build) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "xiaoyu", Name: "涂山小玉", Role: "猛攻", Element: "wind", SecondaryElement: "light",
		// 公测 101010 各形态的单击削韧率；整招合并命中，次数与上方单目标回能一致。
		BreakRatios: map[string]float64{
			"印记超限/light": .0937,
			"画扇春·1":      .1666, "画扇春·2": 4 * .0729, "画扇春·3": 10 * .0391,
			"画扇春·4": 4 * .0625, "画扇春·5": 8 * .0385,
			"结缘普攻·1": 9 * .0666, "结缘普攻·2": 12 * .052, "结缘普攻·3": 5 * .0666,
			"重击": 7 * .0892, "强化重击": 5 * .1066,
			"特殊重击": 8 * .0927, "强化特殊重击": 12 * .0416,
			"落花影": 8 * .0895, "世间缘": 12 * .1909, "驭仙风": 8 * .0989,
		},
		Levels: map[int]combat.Stats{
			1: stats(54, 254, 3, 13), 10: stats(94, 436, 12, 34),
			20: stats(138, 643, 22, 58), 30: stats(192, 902, 33, 81),
			40: stats(247, 1163, 43, 116), 50: stats(335, 1574, 62, 163),
			60: stats(422, 1986, 82, 209), 70: stats(510, 2401, 103, 256),
			80: stats(609, 2866, 124, 326), 90: stats(707, 3335, 144, 396),
			100: stats(795, 3752, 165, 466),
		},
		// BWIKI 的普攻数据是整套连段总倍率。每个等级独立保留公示值。
		Skills: map[string][]float64{
			"light":        {3.58, 3.94, 4.30, 4.65, 5.01, 5.37, 5.73, 6.09, 6.44, 6.80, 7.16, 7.52},
			"bondLight":    {3.80, 4.18, 4.56, 4.94, 5.32, 5.70, 6.08, 6.46, 6.84, 7.22, 7.60, 7.98},
			"heavy":        {1.45, 1.60, 1.74, 1.89, 2.03, 2.18, 2.32, 2.47, 2.61, 2.76, 2.90, 3.05},
			"bondHeavy":    {1.35, 1.49, 1.62, 1.76, 1.89, 2.03, 2.16, 2.30, 2.43, 2.57, 2.70, 2.84},
			"specialHeavy": {1.60, 1.76, 1.92, 2.08, 2.24, 2.40, 2.56, 2.72, 2.88, 3.04, 3.20, 3.36},
			"bondSpecial":  {2.16, 2.38, 2.59, 2.81, 3.02, 3.24, 3.46, 3.67, 3.89, 4.10, 4.32, 4.54},
			"skill":        {3, 3.30, 3.60, 3.90, 4.20, 4.50, 4.80, 5.10, 5.40, 5.70, 6, 6.30},
			"ultimate":     {7.60, 8.36, 9.12, 9.88, 10.64, 11.40, 12.16, 12.92, 13.68, 14.44, 15.20, 15.96},
			"enter":        {2, 2.20, 2.40, 2.60, 2.80, 3, 3.20, 3.40, 3.60, 3.80, 4, 4.20},
			"dodgeAttack":  {.39, .43, .47, .51, .55, .59, .62, .66, .70, .74, .78, .82},
			"jumpAttack":   {.62, .68, .74, .81, .87, .93, .99, 1.05, 1.12, 1.18, 1.24, 1.30},
			"jointAttack":  {.40, .44, .48, .52, .56, .60, .64, .68, .72, .76, .80, .84},
			"counter":      {1.68, 1.85, 2.02, 2.18, 2.35, 2.52, 2.69, 2.86, 3.02, 3.19, 3.36, 3.53},
			"parry":        {1.56, 1.72, 1.87, 2.03, 2.18, 2.34, 2.50, 2.65, 2.81, 2.96, 3.12, 3.28},
		},
		SkillGroups: map[string]string{
			"heavy": "light", "bondLight": "light", "bondHeavy": "light", "specialHeavy": "light", "bondSpecial": "light",
			"dodgeAttack": "light", "jumpAttack": "light", "jointAttack": "skill", "counter": "enter", "parry": "enter",
		},
		Parameters: map[string]float64{
			"energyPerSecond": .417, "benchEnergyPerSecond": .2084,
			"actionDurationMS": combat.Missing,
			"skillCooldownMS":  skillCooldown, "enterCooldownMS": enterCooldown, "ultimateEnergy": 100,
			"bondDurationMS": bondDuration, "bondStrength": bondStrength, "bondThreshold": bondThreshold,
			"bondMarks": bondMarks, "jadeDurationMS": jadeDuration, "jadeAttackPerStack": jadeAttack, "jadeMaxStacks": jadeMaxStacks,
		},
	},
}
