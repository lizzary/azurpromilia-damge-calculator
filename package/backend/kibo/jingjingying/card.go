package jingjingying

import (
	"azurpromilia/combat"
	"azurpromilia/kibo/public"
)

var Kibo = combat.Accessory{
	Definition: definition, SourceStages: public.SourceStages(),
	New: func(combat.Attachment) combat.Card { return &card{} },
}

type card struct{ dance int }

func (k *card) Plan(_ combat.Context, action combat.Action, _ int) combat.Move {
	if action != combat.Kibo {
		return combat.Move{}
	}
	return combat.Move{Name: skillName, Apply: k.cast, Healing: true}
}

func (k *card) cast(c combat.Context) {
	c.Buff(combat.Team, skillName, "shield", c.SourceStat("hp")*shieldRatio, shieldMS)
	c.AddMarks("light", 1)
	c.Heal(combat.Team, "治愈微光", c.SourceStat("attack")*traitHeal)
	// 同一只晶晶萤重新起舞会覆盖旧舞的剩余治疗；换人不会中断。
	k.dance++
	current := k.dance
	for tick := 1; tick <= ticks; tick++ {
		c.After(tick*tickMS, func(c combat.Context) {
			if current != k.dance {
				return
			}
			hp := c.SourceStat("hp")
			c.Heal(combat.Team, skillName, hp*c.Ratio("tickHealRatio"))
			if tick == ticks {
				c.Heal(combat.Team, skillName, hp*c.Ratio("finalHealRatio"))
			}
		})
	}
}
