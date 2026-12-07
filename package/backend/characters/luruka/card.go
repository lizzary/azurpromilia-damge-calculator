package luruka

import (
	"fmt"
	"math"

	"azurpromilia/characters/public"
	"azurpromilia/combat"
)

var Character = combat.Character{Definition: definition, New: func(combat.Build) combat.Card { return &card{} }}

type card struct {
	charges        public.Charges
	fastHeavy      bool
	courageSummons int
}

func (l *card) Plan(ctx combat.Context, action combat.Action, step int) combat.Move {
	switch action {
	case combat.Light:
		stage := (step - 1) % lightSteps
		name := fmt.Sprintf("涟漪之舞·第%d段", stage+1)
		return combat.Move{Name: name, DurationMS: combat.Missing, Apply: func(c combat.Context) {
			c.Hit(name, "water", c.Ratio("light")*lightWeights[stage]/142)
			c.GainEnergy(lightEnergy[stage])
			l.fastHeavy = stage == 2
		}}
	case combat.Heavy:
		duration := int(combat.Missing)
		if l.fastHeavy {
			duration = fastHeavyMS
		}
		return combat.Move{Name: "涟漪之舞·三阶蓄力", DurationMS: duration, Apply: l.heavy}
	case combat.Skill:
		if left := l.charges.ReadyIn(ctx.SkillClock()); left > 0 {
			return combat.Move{CooldownMS: left}
		}
		return combat.Move{Name: "洑流之源", DurationMS: combat.Missing, Apply: l.wisdom}
	case combat.Ultimate:
		return combat.Move{Name: "万灵的誓约", DurationMS: combat.Missing, Apply: l.courage}
	case combat.Exit:
		return combat.Move{Name: "幽浪之声", Healing: true, CooldownMS: exitCooldownMS, Apply: func(c combat.Context) {
			for tick := 1; tick <= vigorTicks; tick++ {
				c.After(tick*vigorTickMS, func(t combat.Context) {
					t.Heal(combat.Team, "活力之灵", vigorHealRatio*t.Stat(t.Owner(), "hp"))
					bonus := min(prayerCritDamageCap, prayerCritDamage+bonusPerHPStep*math.Floor(t.BaseStat(t.Owner(), "hp")/prayerHPStep))
					t.Buff(combat.Team, "萨满的祈愿", "critDamage", bonus, buffMS)
				})
			}
		}}
	}
	return combat.Move{}
}

func (l *card) heavy(c combat.Context) {
	// 只有一个重击键，默认蓄满。公测九击分组为 25%×4、80%、15%×4，第五击后取得水印及减防。
	l.fastHeavy = false
	ratio := c.Ratio("heavy") / 240
	for i := 0; i < 4; i++ {
		c.Hit("涟漪之舞·三阶蓄力", "water", 25*ratio)
	}
	c.Hit("涟漪之舞·三阶蓄力", "water", 80*ratio)
	c.AddMarks("water", 1)
	c.Buff(combat.Enemy, "流水之灵", "defensePct", -c.Ratio("defenseDown"), buffMS)
	for i := 0; i < 4; i++ {
		c.Hit("涟漪之舞·三阶蓄力", "water", 15*ratio)
	}
	c.GainEnergy(heavyEnergy)
}

func (l *card) wisdom(c combat.Context) {
	l.charges.Spend(c.SkillClock(), skillCooldownMS)
	l.fastHeavy = true
	bonus := min(wisdomCritCap, wisdomCrit+bonusPerHPStep*math.Floor(c.BaseStat(c.Owner(), "hp")/wisdomHPStep))
	c.Buff(combat.Team, "智慧之灵", "critRate", bonus, buffMS)
	c.Buff(c.Owner(), fmt.Sprintf("智慧之灵·%d", c.Now()), "", 0, wisdomMS)
	// 每只独立存续十秒；国服八次撞击合计为公示倍率，采用每秒一次的旧版攻击间隔。
	for tick := 1; tick <= wisdomHits; tick++ {
		c.After(tick*wisdomTickMS, func(t combat.Context) {
			t.Hit("智慧之灵", "water", t.Ratio("skill")/wisdomHits)
		})
	}
}

func (l *card) courage(c combat.Context) {
	l.fastHeavy = false
	c.Hit("万灵的誓约", "water", c.Ratio("ultimate"))
	for _, el := range []string{"water", "ice"} {
		if c.ConsumeMarks(el, 1) > 0 {
			c.Overload("万灵的誓约·超限", el, overloadPerMark)
			c.Buff(combat.Team, "万灵的誓约", "critRate", c.Ratio("crit"), buffMS)
			break
		}
	}
	c.Hit("勇气之灵·降临", "ice", c.Ratio("arrival"))
	c.AddMarks("ice", 1)
	c.Buff(c.Owner(), "勇气之灵", "", 0, courageMS)
	l.courageSummons++
	generation := l.courageSummons
	// 未找到召唤物 AI 的起手及招式选择，近似每两秒循环啃咬、撕裂、冰锥。
	// 后台命中保留璐璐卡归属；重召取消上一只尚未结算的攻击。
	attacks := [...]struct{ name, key string }{{"啃咬", "bite"}, {"撕裂", "tear"}, {"冰锥", "icicle"}}
	for delay := courageTickMS; delay < courageMS; delay += courageTickMS {
		attack := attacks[(delay/courageTickMS-1)%len(attacks)]
		c.After(delay, func(t combat.Context) {
			if generation == l.courageSummons {
				t.Hit("勇气之灵·"+attack.name, "ice", t.Ratio(attack.key))
			}
		})
	}
}

func (l *card) OnEvent(_ combat.Context, e combat.Event) {
	if e.Kind == "switch" {
		l.fastHeavy = false
	}
}
