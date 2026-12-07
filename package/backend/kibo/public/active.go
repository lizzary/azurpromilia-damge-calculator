package public

import "azurpromilia/combat"

type activeSkill struct {
	move combat.Move
}

func (s activeSkill) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action == combat.Kibo {
		return s.move
	}
	return combat.Move{}
}

// Active builds a Kibo whose only simulation behavior is its active skill.
// A damage-only skill still completes its named action in the support-only model.
func Active(def combat.Definition, name string, cast func(combat.Context)) combat.Accessory {
	if cast == nil {
		cast = func(combat.Context) {}
	}
	return ActiveMove(def, combat.Move{Name: name, Apply: cast})
}

// ActiveMove also carries move metadata such as a healing skill's action flag.
func ActiveMove(def combat.Definition, move combat.Move) combat.Accessory {
	skill := activeSkill{move}
	return combat.Accessory{
		Definition: def, SourceStages: SourceStages(),
		New: func(combat.Attachment) combat.Card { return skill },
	}
}
