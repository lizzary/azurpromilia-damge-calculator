package surgingwaves

import (
	"azurpromilia/combat"
	"azurpromilia/spirits/public"
)

type chance struct {
	expires     int
	probability float64
}

type card struct {
	public.Passive
	hits []chance
}

func (s *card) OnEvent(c combat.Context, e combat.Event) {
	if e.Slot != c.Owner() {
		return
	}
	switch {
	case e.Kind == "damage" && e.Action != combat.Kibo && e.CritChance > 0 && e.Value > 0:
		s.hits = append(s.hits, chance{c.Now() + durationMS, e.CritChance})
	case e.Kind == "buffExpired" && e.Name == name:
	default:
		return
	}
	for len(s.hits) > 0 && s.hits[0].expires <= c.Now() {
		s.hits = s.hits[1:]
	}
	if len(s.hits) == 0 {
		return
	}
	// 每次普通伤害的暴击独立。逐次合并 0、1、2、3（含以上）层的概率，
	// 按期望层数增伤；在最早一次命中到期时重新计算剩余窗口。
	prob := [maxStacks + 1]float64{1}
	for _, hit := range s.hits {
		p := hit.probability
		prob[maxStacks] += prob[maxStacks-1] * p
		for i := maxStacks - 1; i > 0; i-- {
			prob[i] = prob[i]*(1-p) + prob[i-1]*p
		}
		prob[0] *= 1 - p
	}
	expected := 0.0
	for i, p := range prob {
		expected += float64(i) * p
	}
	c.Buff(c.Owner(), name, "damage", expected*damagePerStack, s.hits[0].expires-c.Now())
}
