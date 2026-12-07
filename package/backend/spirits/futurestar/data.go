package futurestar

import "azurpromilia/combat"

const (
	buffName          = "未来之星"
	attackPctPerStack = 0.054
	buffDurationMS    = 15000
	maxStacks         = 2
)

// 国服灵子等级表 10200，生命百分比以小数表示。
var definition = combat.Definition{
	ID: "futurestar", Name: buffName, Role: "增幅",
	Levels: map[int]combat.Stats{
		1:   {HP: 335, Attack: 57, Defense: 13, HPPct: .0338},
		10:  {HP: 560, Attack: 95, Defense: 22, HPPct: .0529},
		20:  {HP: 810, Attack: 138, Defense: 31, HPPct: .0720},
		30:  {HP: 1060, Attack: 180, Defense: 41, HPPct: .0911},
		40:  {HP: 1309, Attack: 222, Defense: 50, HPPct: .1103},
		50:  {HP: 1559, Attack: 265, Defense: 60, HPPct: .1294},
		60:  {HP: 1809, Attack: 307, Defense: 70, HPPct: .1485},
		70:  {HP: 2059, Attack: 350, Defense: 79, HPPct: .1676},
		80:  {HP: 2308, Attack: 392, Defense: 89, HPPct: .1868},
		90:  {HP: 2558, Attack: 435, Defense: 98, HPPct: .2059},
		100: {HP: 2808, Attack: 477, Defense: 108, HPPct: .2250},
	},
	Parameters: map[string]float64{
		"attackPctPerStack": attackPctPerStack,
		"buffDurationMS":    buffDurationMS,
		"maxStacks":         maxStacks,
	},
}
