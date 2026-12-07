package public

import (
	"maps"

	"azurpromilia/combat"
)

const (
	starBullets = 6
	chargeMS    = 20000
	maxCharges  = 2
)

// StarVolley builds the two star cats' shared 星光 trait. Only the ordinary
// star projectiles benefit from charges; the finishing projectile is separate.
func StarVolley(def combat.Definition, name string, onHit func(combat.Context, int)) combat.Accessory {
	params := maps.Clone(def.Parameters)
	if params == nil {
		params = make(map[string]float64)
	}
	params["baseBullets"] = starBullets
	params["extraBulletsPerCharge"] = starBullets
	params["chargeMS"] = chargeMS
	params["maxCharges"] = maxCharges
	def.Parameters = params
	return combat.Accessory{
		Definition: def, SourceStages: SourceStages(),
		New: func(combat.Attachment) combat.Card { return &starVolley{name: name, onHit: onHit} },
	}
}

type starVolley struct {
	name    string
	onHit   func(combat.Context, int)
	charges int
}

func (s *starVolley) Equip(c combat.Context, _ combat.Build) {
	c.After(chargeMS, s.charge)
}

func (s *starVolley) charge(c combat.Context) {
	if s.charges < maxCharges {
		s.charges++
		c.Buff(combat.KiboTarget(c.Owner()), "星光", "starlightStacks", float64(s.charges), combat.Permanent)
	}
	c.After(chargeMS, s.charge)
}

func (s *starVolley) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: s.name, Apply: func(c combat.Context) {
		bullets := starBullets * (1 + s.charges)
		s.onHit(c, bullets)
		s.charges = 0
		c.RemoveBuff(combat.KiboTarget(c.Owner()), "星光")
	}}
}
