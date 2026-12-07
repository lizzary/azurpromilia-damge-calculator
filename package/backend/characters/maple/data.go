package maple

import "azurpromilia/combat"

const (
	lightSteps      = 4
	echoCooldownMS  = 24000
	exitCooldownMS  = 24000
	rushMS          = 10000
	echoWindowMS    = 10000
	partyBuffMS     = 24000
	partyBuff       = 0.05
	rushRatio       = 0.02
	talentRatio     = 0.06
	maxTalentStacks = 3
	fieldTickMS     = 1000
	fieldMS         = 10000
	fieldLingerMS   = 10000
	fieldRatio      = 0.20
	fieldStrength   = 0.06
	echoHits        = 7  // 1级总倍率245%，单次35%。
	heavyHits       = 5  // 30% / 每击6%。
	exitHits        = 10 // 50% / 每击5%。
	heavyEnergy     = heavyHits * 0.43
	echoEnergy      = echoHits * 0.7599
	exitEnergy      = exitHits * 0.2
)

// 来源为公测动作轨道：各组表示相同倍率和回能的一组命中。
// 更高等级按客户端单击倍率（每级增加一级值的10%）缩放。
type hitGroup struct {
	count int
	ratio float64
}

var lightSequence = [lightSteps][]hitGroup{
	{{2, .05}, {2, .06}},
	{{6, .06}},
	{{6, .08}},
	{{8, .08}, {1, .16}},
}
var lightEnergy = [lightSteps]float64{4 * .23, 6 * .23, 6 * .18, 9 * .2399}

func base(attack, hp, defense, strength float64) combat.Stats {
	return combat.Stats{Attack: attack, HP: hp, Defense: defense, BreakPower: 375, Strength: strength, CritRate: .05, CritDamage: 1.5}
}

var definition = combat.Definition{
	ID: "maple", Name: "枫糖", Role: "增幅", Element: "light", SecondaryElement: "wood",
	// 公测 199008。普攻、重击、二段 E 和离场在卡内逐击调用，直接取每击削韧率。
	// 大招本体合并为一次结算，280% 攻击倍率对应 6 × 30% + 1 × 100%。
	BreakRatios: map[string]float64{
		"星喵舞步·第1段": .0583, "星喵舞步·第2段": .0583,
		"星喵舞步·第3段": .0444, "星喵舞步·第4段": .0611,
		"星喵舞步·重击": .1083, "闪亮旋风·二段": .1904, "元气鼓舞": .05,
		"肉垫冲击": 7 * .2261, field: .1583,
	},
	Levels: map[int]combat.Stats{
		1: base(50, 247, 3, 8), 10: base(86, 425, 12, 21), 20: base(126, 626, 22, 35),
		30: base(176, 879, 32, 49), 40: base(226, 1133, 42, 70), 50: base(306, 1534, 60, 98),
		60: base(386, 1935, 81, 126), 70: base(466, 2339, 101, 154), 80: base(556, 2792, 121, 196),
		90: base(646, 3249, 142, 238), 100: base(726, 3655, 162, 280),
	},
	Skills: map[string][]float64{
		"light":         {1.86, 2.05, 2.23, 2.42, 2.60, 2.79, 2.98, 3.16, 3.35, 3.53, 3.72, 3.91},
		"lightHitScale": {1, 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 2, 2.1},
		"heavy":         {.30, .33, .36, .39, .42, .45, .48, .51, .54, .57, .60, .63},
		"dodgeAttack":   {.40, .44, .48, .52, .56, .60, .64, .68, .72, .76, .80, .84},
		"jumpAttack":    {.60, .66, .72, .78, .84, .90, .96, 1.02, 1.08, 1.14, 1.20, 1.26},
		"skill":         {2.45, 2.70, 2.94, 3.19, 3.43, 3.68, 3.92, 4.17, 4.41, 4.66, 4.90, 5.15},
		"jointAttack":   {.40, .44, .48, .52, .56, .60, .64, .68, .72, .76, .80, .84},
		"ultimate":      {2.80, 3.08, 3.36, 3.64, 3.92, 4.20, 4.48, 4.76, 5.04, 5.32, 5.60, 5.88},
		"exit":          {.50, .55, .60, .65, .70, .75, .80, .85, .90, .95, 1., 1.05},
		"counter":       {.72, .79, .86, .94, 1.01, 1.08, 1.15, 1.22, 1.30, 1.37, 1.44, 1.51},
		"parry":         {.90, .99, 1.08, 1.17, 1.26, 1.35, 1.44, 1.53, 1.62, 1.71, 1.80, 1.89},
	},
	SkillGroups: map[string]string{
		"light": "light", "lightHitScale": "light", "heavy": "light", "dodgeAttack": "light", "jumpAttack": "light",
		"skill": "skill", "jointAttack": "skill", "ultimate": "ultimate",
		"exit": "exit", "counter": "exit", "parry": "exit",
	},
	Parameters: map[string]float64{
		"lightSteps": lightSteps, "skillCooldownMS": echoCooldownMS, "exitCooldownMS": exitCooldownMS,
		"skillWindowMS": echoWindowMS, "skillHits": echoHits, "ultimateEnergy": 100,
		"actionDurationMS": combat.Missing, "rushMS": rushMS, "rushRatio": rushRatio,
		"fieldMS": fieldMS, "fieldTickMS": fieldTickMS, "fieldLingerMS": fieldLingerMS,
		"fieldRatio": fieldRatio, "fieldStrength": fieldStrength, "partyBuff": partyBuff,
		"partyBuffMS": partyBuffMS, "talentRatio": talentRatio, "maxTalentStacks": maxTalentStacks,
		"energyPerSecond": .417, "benchEnergyPerSecond": .2084,
		"light1Energy": lightEnergy[0], "light2Energy": lightEnergy[1], "light3Energy": lightEnergy[2], "light4Energy": lightEnergy[3],
		"heavyEnergy": heavyEnergy, "skillFollowUpEnergy": echoEnergy, "exitEnergy": exitEnergy,
	},
}
