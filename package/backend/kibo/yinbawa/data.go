package yinbawa

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	songName     = "风暴音域"
	traitName    = "演奏家"
	tickMS       = 1000
	ticks        = 5
	windMarks    = 1
	attackBonus  = .16
	attackBuffMS = 15000
)

// 风暴音域各等级取自 BWIKI。回复系数以小数保存，与其他技能倍率一致。
var definition = combat.Definition{
	ID: "yinbawa", Name: "音霸蛙", Element: "wind", SecondaryElement: "thunder",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"windEnergyRatio": {.008, .010, .012, .014, .016},
		"tickHealRatio":   {.016, .020, .024, .029, .033},
		"finalHealRatio":  {.035, .042, .052, .063, .070},
	},
	SkillGroups: map[string]string{
		"windEnergyRatio": "active",
		"tickHealRatio":   "active",
		"finalHealRatio":  "active",
	},
	Parameters: map[string]float64{
		"tickIntervalMS": tickMS,
		"tickCount":      ticks,
		"windMarks":      windMarks,
		"attackPct":      attackBonus,
		"buffDurationMS": attackBuffMS,
	},
}
