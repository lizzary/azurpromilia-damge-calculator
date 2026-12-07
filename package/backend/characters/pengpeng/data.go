package pengpeng

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	skillCooldown          = 20000
	handoffCooldown        = 24000
	buffMS                 = 24000
	heavyCooldownReduction = 1000
	lightDuration          = 500
	lightTotal             = 367
	flurryEnergyPerHit     = .2199
	flurryHeavyBonus       = .06
	maxFlurryStacks        = 3
	enhancedSkillBonus     = .10
	ultimateBonus          = .20
	heavyTeamEnergy        = 2
	derivedHeavyEnergy     = 5 * .5699
	heavyEnergy            = 4 * .36
	skillEnergy            = 9 * .7599
	exitEnergy             = 4 * .31
)

var openingWeights = [...]float64{16, 30, 30}
var openingEnergy = [...]float64{.73, 3 * .36, 1.07}

// 第四段开场至收尾的六段轨道，共 291%，与前三段合计 367%。
var flurryWeights = [...]float64{6, 25, 25, 25, 50, 160}
var flurryHits = [...]float64{2, 5, 5, 5, 5, 8}

var definition = combat.Definition{
	ID: "pengpeng", Name: "芃芃", Role: "增幅", Element: "fire", SecondaryElement: "earth",
	// 101007，连拳按实际输入分别结算；派生重击按 4 × 30% + 50% 还原五击。
	BreakRatios: map[string]float64{
		"芃式截拳·第一段": .1833, "芃式截拳·第二段": 3 * .0888, "芃式截拳·第三段": .2666,
		"芃式截拳·第四段连拳1": 2 * .0541, "芃式截拳·第四段连拳2": 5 * .0541,
		"芃式截拳·第四段连拳3": 5 * .0541, "芃式截拳·第四段连拳4": 5 * .0541,
		"芃式截拳·第四段连拳5": 5 * .0541, "芃式截拳·第四段连拳6": 8 * .0541,
		"芃式截拳·重击": 4 * .0895, "芃式截拳·派生重击": 5 * .1433,
		"蛟龙戏珠": 9 * .1888, "猛虎扑食": 9 * .2981, "来打我啊！": 4 * .077,
	},
	Levels: public.WithBreakPower(375, map[int]combat.Stats{
		1:   public.Stats(50, 243, 3, 8),
		10:  public.Stats(86, 417, 12, 20),
		20:  public.Stats(126, 614, 22, 34),
		30:  public.Stats(177, 862, 32, 48),
		40:  public.Stats(227, 1111, 42, 68),
		50:  public.Stats(308, 1505, 60, 96),
		60:  public.Stats(389, 1898, 81, 123),
		70:  public.Stats(469, 2295, 101, 150),
		80:  public.Stats(560, 2739, 121, 192),
		90:  public.Stats(651, 3187, 142, 233),
		100: public.Stats(731, 3585, 162, 274),
	}),
	Skills: map[string][]float64{
		"light":        {3.67, 4.04, 4.4, 4.77, 5.14, 5.51, 5.87, 6.24, 6.61, 6.97, 7.34, 7.71},
		"heavy":        {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
		"derivedHeavy": {1.7, 1.87, 2.04, 2.21, 2.38, 2.55, 2.72, 2.89, 3.06, 3.23, 3.4, 3.57},
		"dodgeAttack":  {0.3, 0.33, 0.36, 0.39, 0.42, 0.45, 0.48, 0.51, 0.54, 0.57, 0.6, 0.63},
		"jumpAttack":   {0.5, 0.55, 0.6, 0.65, 0.7, 0.75, 0.8, 0.85, 0.9, 0.95, 1, 1.05},
		"skill":        {1.65, 1.82, 1.98, 2.15, 2.31, 2.48, 2.64, 2.81, 2.97, 3.14, 3.3, 3.47},
		"jointAttack":  {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"ultimate":     {7.5, 8.25, 9, 9.75, 10.5, 11.25, 12, 12.75, 13.5, 14.25, 15, 15.75},
		"exit":         {1.2, 1.32, 1.44, 1.56, 1.68, 1.8, 1.92, 2.04, 2.16, 2.28, 2.4, 2.52},
		"counter":      {0.75, 0.83, 0.9, 0.98, 1.05, 1.13, 1.2, 1.28, 1.35, 1.43, 1.5, 1.58},
		"parry":        {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
	},
	SkillGroups: map[string]string{
		"light":        "light",
		"heavy":        "light",
		"derivedHeavy": "light",
		"dodgeAttack":  "light",
		"jumpAttack":   "light",
		"skill":        "skill",
		"jointAttack":  "skill",
		"ultimate":     "ultimate",
		"exit":         "exit",
		"counter":      "exit",
		"parry":        "exit",
	},
	Parameters: map[string]float64{
		"lightSteps":               4,
		"skillCooldownMS":          skillCooldown,
		"exitCooldownMS":           handoffCooldown,
		"heavyCooldownReductionMS": heavyCooldownReduction,
		"buffDurationMS":           buffMS,
		"maxFlurryStacks":          maxFlurryStacks,
		"heavyDamagePerStack":      flurryHeavyBonus,
		"enhancedSkillBonus":       enhancedSkillBonus,
		"ultimateBonus":            ultimateBonus,
		"energyPerSecond":          0.417,
		"benchEnergyPerSecond":     0.2084,
		"ultimateEnergy":           100,
		"actionDurationMS":         combat.Missing,
	},
}
