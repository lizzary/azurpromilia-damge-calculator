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
	return ActiveMove(def, supportMove(name, cast))
}

func supportMove(name string, cast func(combat.Context)) combat.Move {
	if cast == nil {
		cast = func(combat.Context) {}
	}
	return combat.Move{Name: name, Apply: cast}
}

// ActiveMove also carries move metadata such as a healing skill's action flag.
func ActiveMove(def combat.Definition, move combat.Move) combat.Accessory {
	return statelessSkill(def, activeSkill{move})
}

func statelessSkill(def combat.Definition, skill combat.Card) combat.Accessory {
	return combat.Accessory{
		Definition: def, SourceStages: SourceStages(),
		New: func(combat.Attachment) combat.Card { return skill },
	}
}

type brokenTargetSkill struct {
	activeSkill
	trait, stat string
	amount      float64
}

func (s brokenTargetSkill) Equip(c combat.Context, _ combat.Build) {
	c.Buff(combat.KiboTarget(c.Owner()), s.trait, s.stat, s.amount, combat.Permanent)
}

// AgainstBrokenTarget adds the Kibo's own conditional attack or crit damage.
func AgainstBrokenTarget(def combat.Definition, name string, cast func(combat.Context), trait, stat string, bonus float64) combat.Accessory {
	return statelessSkill(def, brokenTargetSkill{activeSkill{supportMove(name, cast)}, trait, stat, bonus})
}
