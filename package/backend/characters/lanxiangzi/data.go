package lanxiangzi

import (
	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

const (
	lightTotalPercent = 209
	heavyEnergy       = 7 * .2899
	skillEnergy       = 4 * .5
	summonEnergy      = 4 * 2.3199
	exitEnergy        = 3.97
	firstTickEnergy   = 3 * .5099
	secondTickEnergy  = 6 * .17
	thirdTickEnergy   = 2 * .14
	freezeMS          = 1000
	skillCD           = 24000
	exitCD            = 24000
	coffinMS          = 18000
	tickMS            = 3000
	buffMS            = 24000
	courageBase       = .05
	strengthStep      = 240
	courageStep       = .01
	courageCap        = .10
	maxStacks         = 3
)

var lightPercent = [...]float64{15, 35, 54, 105}
var lightEnergy = [...]float64{.5699, 3 * .4199, 9 * .15, 4 * .5299}

var definition = combat.Definition{
	ID: "lanxiangzi", Name: "兰香子", Role: "增幅", Element: "ice", SecondaryElement: "dark",
	// 101014，第三型每轮三道魂影，各有 15% + 3 × 4% 伤害，冰冲击另计两击。
	BreakRatios: map[string]float64{
		"湮魂·第1段": .1416, "湮魂·第2段": 3 * .1055,
		"湮魂·第3段": 9 * .037, "湮魂·第4段": 4 * .1333, "湮魂·重击": 7 * .0714,
		"幽寒柩": 4 * .125, "幽寒柩·初始型": 3 * .1287, "幽寒柩·第二型": 6 * .0429,
		"幽寒柩·第三型": 12 * .0361, "幽寒柩·冲击": 2 * .0361,
		"深窟幽兰": 13 * .1654, "深窟幽兰·召棺": 4 * .5791, "护影箓": .9916,
	},
	Levels: public.WithBreakPower(375, map[int]combat.Stats{
		1:   public.Stats(56, 254, 3, 8),
		10:  public.Stats(97, 436, 12, 21),
		20:  public.Stats(142, 643, 22, 36),
		30:  public.Stats(198, 902, 33, 50),
		40:  public.Stats(255, 1163, 43, 72),
		50:  public.Stats(345, 1574, 62, 100),
		60:  public.Stats(436, 1986, 82, 129),
		70:  public.Stats(526, 2401, 103, 158),
		80:  public.Stats(628, 2866, 124, 201),
		90:  public.Stats(730, 3335, 144, 245),
		100: public.Stats(820, 3752, 165, 288),
	}),
	Skills: map[string][]float64{
		"light":       {2.09, 2.3, 2.51, 2.72, 2.93, 3.14, 3.34, 3.55, 3.76, 3.97, 4.18, 4.39},
		"heavy":       {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
		"dodgeAttack": {0.33, 0.36, 0.4, 0.43, 0.46, 0.5, 0.53, 0.56, 0.59, 0.63, 0.66, 0.69},
		"jumpAttack":  {0.5, 0.55, 0.6, 0.65, 0.7, 0.75, 0.8, 0.85, 0.9, 0.95, 1, 1.05},
		"skill":       {1.35, 1.49, 1.62, 1.76, 1.89, 2.03, 2.16, 2.3, 2.43, 2.57, 2.7, 2.84},
		"coffin1":     {0.18, 0.2, 0.22, 0.23, 0.25, 0.27, 0.29, 0.31, 0.32, 0.34, 0.36, 0.38},
		"coffin2":     {0.36, 0.4, 0.43, 0.47, 0.5, 0.54, 0.58, 0.61, 0.65, 0.68, 0.72, 0.76},
		"coffin3":     {0.81, 0.89, 0.97, 1.05, 1.13, 1.22, 1.3, 1.38, 1.46, 1.54, 1.62, 1.7},
		"shock":       {0.2, 0.22, 0.24, 0.26, 0.28, 0.3, 0.32, 0.34, 0.36, 0.38, 0.4, 0.42},
		"jointAttack": {0.4, 0.44, 0.48, 0.52, 0.56, 0.6, 0.64, 0.68, 0.72, 0.76, 0.8, 0.84},
		"ultimate":    {1.64, 1.8, 1.97, 2.13, 2.3, 2.46, 2.62, 2.79, 2.95, 3.12, 3.28, 3.44},
		"summon":      {1.5, 1.65, 1.8, 1.95, 2.1, 2.25, 2.4, 2.55, 2.7, 2.85, 3, 3.15},
		"partyDamage": {0.15, 0.17, 0.18, 0.2, 0.21, 0.23, 0.24, 0.26, 0.27, 0.29, 0.3, 0.32},
		"exit":        {0.81, 0.89, 0.97, 1.05, 1.13, 1.22, 1.3, 1.38, 1.46, 1.54, 1.62, 1.7},
		"counter":     {0.42, 0.46, 0.5, 0.55, 0.59, 0.63, 0.67, 0.71, 0.76, 0.8, 0.84, 0.88},
		"parry":       {0.6, 0.66, 0.72, 0.78, 0.84, 0.9, 0.96, 1.02, 1.08, 1.14, 1.2, 1.26},
	},
	SkillGroups: map[string]string{
		"light":       "light",
		"heavy":       "light",
		"dodgeAttack": "light",
		"jumpAttack":  "light",
		"skill":       "skill",
		"coffin1":     "skill",
		"coffin2":     "skill",
		"coffin3":     "skill",
		"shock":       "skill",
		"jointAttack": "skill",
		"ultimate":    "ultimate",
		"summon":      "ultimate",
		"partyDamage": "ultimate",
		"exit":        "exit",
		"counter":     "exit",
		"parry":       "exit",
	},
	Parameters: map[string]float64{
		"lightSteps":           4,
		"skillCooldownMS":      skillCD,
		"exitCooldownMS":       exitCD,
		"coffinDurationMS":     coffinMS,
		"tickMS":               tickMS,
		"buffDurationMS":       buffMS,
		"courageBase":          courageBase,
		"strengthStep":         strengthStep,
		"courageStep":          courageStep,
		"courageCap":           courageCap,
		"courageMaxStacks":     maxStacks,
		"energyPerSecond":      .417,
		"benchEnergyPerSecond": .2084,
		"actionDurationMS":     combat.Missing,
		"ultimateEnergy":       100,
	},
}
