package tingyushou

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

const (
	skillName     = "雷霆闪击"
	vulnerability = .08
	durationMS    = 16000
	thunderMarks  = 1
)

var definition = combat.Definition{
	ID: "tingyushou", Name: "霆羽兽", Element: "thunder",
	Levels: public.Levels(),
	Skills: map[string][]float64{
		"dashRatio": {1.151, 1.381, 1.727, 2.072, 2.302},
		"boltRatio": {8.059, 9.669, 12.087, 14.503, 16.115},
	},
	SkillGroups: map[string]string{"dashRatio": "active", "boltRatio": "active"},
	Parameters: map[string]float64{
		"vulnerability": vulnerability, "durationMS": durationMS, "thunderMarks": thunderMarks, "dashes": 3,
	},
}
