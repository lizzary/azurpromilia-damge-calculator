package maple

import (
	"fmt"

	"azurpromilia/combat"
)

const rush = "喵喵连击"
const field = "肉垫冲击·法阵"

var Character = combat.Character{
	Definition: definition,
	New:        func(combat.Build) combat.Card { return &card{} },
}

type card struct {
	echoReady, followUntil    int
	fieldUntil, fieldOccupant int
	talentStacks, talentUntil int
}

func (m *card) Plan(ctx combat.Context, action combat.Action, step int) combat.Move {
	switch action {
	case combat.Light:
		stage := (step - 1) % lightSteps
		name := fmt.Sprintf("星喵舞步·第%d段", stage+1)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			scale := c.Ratio("lightHitScale")
			for _, group := range lightSequence[stage] {
				for range group.count {
					hit(c, name, group.ratio*scale)
				}
			}
			c.GainEnergy(lightEnergy[stage])
		}}
	case combat.Heavy:
		return combat.Move{Name: "星喵舞步·重击", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Buff(c.Owner(), rush, "", 0, rushMS)
			multiHit(c, "星喵舞步·重击", c.Ratio("heavy"), heavyHits)
			c.GainEnergy(heavyEnergy)
		}}
	case combat.Skill:
		return m.echo(ctx)
	case combat.Ultimate:
		return combat.Move{Name: "肉垫冲击", DurationMS: combat.Missing, Apply: m.ultimate}
	case combat.Exit:
		return combat.Move{Name: "元气鼓舞", CooldownMS: exitCooldownMS, Apply: func(c combat.Context) {
			multiHit(c, "元气鼓舞", c.Ratio("exit"), exitHits)
			c.GainEnergy(exitEnergy)
			c.AddMarks("light", 1)
		}}
	}
	return combat.Move{}
}

func hit(c combat.Context, name string, ratio float64) {
	c.Hit(name, "light", ratio)
	if c.HasBuff(c.Owner(), rush) {
		c.Hit(rush, "true", rushRatio)
	}
}

func multiHit(c combat.Context, name string, totalRatio float64, hits int) {
	for range hits {
		hit(c, name, totalRatio/float64(hits))
	}
}

func (m *card) echo(ctx combat.Context) combat.Move {
	if ctx.Now() < m.followUntil {
		return combat.Move{Name: "闪亮旋风·二段", DurationMS: combat.Missing, Apply: func(c combat.Context) {
			m.followUntil = 0
			multiHit(c, "闪亮旋风·二段", c.Ratio("skill"), echoHits)
			c.GainEnergy(echoEnergy)
			c.AddMarks("light", 1)
			c.Buff(combat.Team, "闪亮旋风·伤害", "damage", partyBuff, partyBuffMS)
			m.talent(c)
		}}
	}
	if left := m.echoReady - ctx.SkillClock(); left > 0 {
		return combat.Move{CooldownMS: left}
	}
	return combat.Move{Name: "闪亮旋风·一段", DurationMS: combat.Missing, Apply: func(c combat.Context) {
		m.echoReady = c.SkillClock() + echoCooldownMS
		if c.HasBuff(c.Owner(), rush) {
			m.followUntil = c.Now() + echoWindowMS
		}
		c.Buff(combat.Team, "闪亮旋风·攻击", "attackPct", partyBuff, partyBuffMS)
		c.AddMarks("light", 1)
		m.talent(c)
	}}
}

// 同一状态的再次触发刷新全层持续时间。每次符合条件的施放增加一层。
func (m *card) talent(c combat.Context) {
	if !c.HasBuff(c.Owner(), rush) {
		return
	}
	if c.Now() >= m.talentUntil {
		m.talentStacks = 0
	}
	m.talentStacks = min(m.talentStacks+1, maxTalentStacks)
	m.talentUntil = c.Now() + partyBuffMS
	value := float64(m.talentStacks) * talentRatio
	c.Buff(combat.Team, "喵呜斗志·光", "lightDamage", value, partyBuffMS)
	c.Buff(combat.Team, "喵呜斗志·木", "woodDamage", value, partyBuffMS)
}

func (m *card) ultimate(c combat.Context) {
	hit(c, "肉垫冲击", c.Ratio("ultimate"))
	c.AddMarks("light", 2)
	c.AddMarks("wood", 1)
	m.talent(c)
	c.Buff(c.Owner(), rush, "", 0, rushMS)
	m.fieldUntil, m.fieldOccupant = c.Now()+fieldMS, c.Active()
	c.Buff(m.fieldOccupant, field, "strengthPct", fieldStrength, fieldMS+fieldLingerMS)
	for delay := fieldTickMS; delay <= fieldMS; delay += fieldTickMS {
		c.After(delay, func(t combat.Context) { hit(t, field, fieldRatio) })
	}
}

func (m *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Kind != "switch" || c.Now() >= m.fieldUntil {
		return
	}
	// 简化为主控始终在法阵内；切走后原主控保留余效，新主控即时入阵。
	c.Buff(m.fieldOccupant, field, "strengthPct", fieldStrength, fieldLingerMS)
	m.fieldOccupant = c.Active()
	c.Buff(m.fieldOccupant, field, "strengthPct", fieldStrength, m.fieldUntil-c.Now()+fieldLingerMS)
}
