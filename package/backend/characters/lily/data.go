package lily

import "azurpromilia/combat"

const (
	lightSteps      = 5
	skillCooldownMS = 18000
	willMS          = 24000
	windBonus       = 0.20
	guardMS         = 6000
	guardCooldownMS = 24000 // 国服 skillsub_logic 技能 10200122。
	heavyEnergy     = 5 * .49
	skillEnergy     = 5 * .62
)

// 公测形态 0 单目标完整命中时各击回能；每段在动作结束统一结算。
var lightEnergy = [...]float64{3 * .2099, 4 * .28, 6 * .2199, 5 * .28, 5 * .55}

// 各级基础面板不含星赐、定弦、好感或装备。暴击伤害使用暴击时的总倍率。
func base(attack, hp, defense, strength float64) combat.Stats {
	return combat.Stats{Attack: attack, HP: hp, Defense: defense, BreakPower: 375, Strength: strength, CritRate: 0.05, CritDamage: 1.5}
}

var definition = combat.Definition{
	ID: "lily", Name: "莉莉", Role: "增幅", Element: "wind",
	// 公测 102001，按形态 0 完整命中的各段总和；守护反击需要来袭攻击。
	BreakRatios: map[string]float64{
		"皇家枪术·第1段": 3 * .0527, "皇家枪术·第2段": 4 * .0687,
		"皇家枪术·第3段": 6 * .0555, "皇家枪术·第4段": 5 * .07,
		"皇家枪术·第5段": 5 * .1366, "皇家枪术·重击": 5 * .1233,
		"不屈之心": 5 * .155, "绝境高墙": 12 * .1916,
	},
	Levels: map[int]combat.Stats{
		1:   base(43, 245, 3, 8),
		10:  base(74, 421, 13, 21),
		20:  base(109, 621, 24, 35),
		30:  base(152, 871, 35, 49),
		40:  base(195, 1123, 46, 69),
		50:  base(264, 1521, 66, 97),
		60:  base(333, 1919, 88, 125),
		70:  base(402, 2319, 110, 152),
		80:  base(480, 2768, 132, 194),
		90:  base(558, 3222, 154, 236),
		100: base(627, 3624, 176, 277),
	},
	Skills: map[string][]float64{
		"light":       {2.45, 2.70, 2.94, 3.19, 3.43, 3.68, 3.92, 4.17, 4.41, 4.66, 4.90, 5.15},
		"light1":      {.15, .165, .18, .195, .21, .225, .24, .255, .27, .285, .30, .315},
		"light2":      {.25, .275, .30, .325, .35, .375, .40, .425, .45, .475, .50, .525},
		"light3":      {.45, .495, .54, .585, .63, .675, .72, .765, .81, .855, .90, .945},
		"light4":      {.70, .77, .84, .91, .98, 1.05, 1.12, 1.19, 1.26, 1.33, 1.40, 1.47},
		"light5":      {.90, .99, 1.08, 1.17, 1.26, 1.35, 1.44, 1.53, 1.62, 1.71, 1.80, 1.89},
		"heavy":       {.60, .66, .72, .78, .84, .90, .96, 1.02, 1.08, 1.14, 1.20, 1.26},
		"dodgeAttack": {.20, .22, .24, .26, .28, .30, .32, .34, .36, .38, .40, .42},
		"jumpAttack":  {.40, .44, .48, .52, .56, .60, .64, .68, .72, .76, .80, .84},
		"skill":       {2, 2.2, 2.4, 2.6, 2.8, 3, 3.2, 3.4, 3.6, 3.8, 4, 4.2},
		"jointAttack": {.40, .44, .48, .52, .56, .60, .64, .68, .72, .76, .80, .84},
		"ultimate":    {4, 4.4, 4.8, 5.2, 5.6, 6, 6.4, 6.8, 7.2, 7.6, 8, 8.4},
		"guard":       {.19, .20, .21, .22, .23, .24, .25, .26, .27, .28, .29, .30},
		"counter":     {.75, .83, .90, .98, 1.05, 1.13, 1.20, 1.28, 1.35, 1.43, 1.50, 1.58},
		"parry":       {1.10, 1.21, 1.32, 1.43, 1.54, 1.65, 1.76, 1.87, 1.98, 2.09, 2.20, 2.31},
	},
	SkillGroups: map[string]string{
		"light1": "light", "light2": "light", "light3": "light", "light4": "light", "light5": "light",
		"light": "light", "heavy": "light", "dodgeAttack": "light", "jumpAttack": "light",
		"skill": "skill", "jointAttack": "skill", "ultimate": "ultimate",
		"guard": "exit", "counter": "exit", "parry": "exit",
	},
	Parameters: map[string]float64{
		"lightSteps": lightSteps, "skillCooldownMS": skillCooldownMS, "ultimateEnergy": 100,
		"willMS": willMS, "windDamage": windBonus, "guardMS": guardMS,
		"exitCooldownMS": guardCooldownMS, "actionDurationMS": combat.Missing,
		"energyPerSecond": .417, "benchEnergyPerSecond": .2084,
		"light1Energy": lightEnergy[0], "light2Energy": lightEnergy[1], "light3Energy": lightEnergy[2],
		"light4Energy": lightEnergy[3], "light5Energy": lightEnergy[4], "heavyEnergy": heavyEnergy,
		"skillEnergy": skillEnergy, "ultimateHitEnergy": 0,
	},
}
