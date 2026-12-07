package combat

import (
	"math"
	"slices"
)

// A frame binds a callback to its originating card, even across a character switch.
type frame struct {
	*simulation
	owner, gear int
	action      Action
}

func (c frame) Now() int        { return c.now }
func (c frame) SkillClock() int { return c.now + c.team[c.owner].skillReductionMS }
func (c frame) ReduceSkillCooldown(slot, milliseconds int) {
	c.team[slot].skillReductionMS += max(0, milliseconds)
}
func (c frame) cooldownClock() int {
	if c.action == Skill {
		return c.SkillClock()
	}
	return c.now
}
func (c frame) Owner() int              { return c.owner }
func (c frame) Active() int             { return c.active }
func (c frame) TeamSize() int           { return len(c.team) }
func (c frame) HasKibo() bool           { return c.team[c.owner].build.Kibo != nil }
func (c frame) Element(slot int) string { return c.team[slot].def.Element }
func (c frame) HasElement(target int, element string) bool {
	matches := func(d Definition) bool {
		return element != "" && (element == d.Element || element == d.SecondaryElement)
	}
	if target >= 0 {
		return matches(c.team[target].def)
	}
	k := c.targetKibo(target)
	return k != nil && matches(k.def)
}

func (c frame) targetKibo(target int) *equipped {
	slot := KiboTarget(0) - target
	if slot >= 0 && slot < len(c.team) {
		for i := range c.team[slot].equipment {
			g := &c.team[slot].equipment[i]
			if g.category == Kibos {
				return g
			}
		}
	}
	return nil
}
func (c frame) partner() *equipped {
	a := c.team[c.owner]
	if c.gear >= 0 && a.equipment[c.gear].category == Kibos {
		return &a.equipment[c.gear]
	}
	return nil
}
func (c frame) Level() int {
	if k := c.partner(); k != nil {
		return k.level
	}
	return c.team[c.owner].build.Level
}
func (c frame) SourceStat(key string) float64 {
	if c.partner() != nil {
		return c.Stat(KiboTarget(c.owner), key)
	}
	return c.Stat(c.owner, key)
}
func (c frame) GainEnergy(amount float64) {
	c.GainEnergyFor(c.owner, amount)
}
func (c frame) GainEnergyFor(slot int, amount float64) {
	a := c.team[slot]
	gain := min(100-a.energy, max(0, amount)*c.energyMultiplier())
	if gain > 0 {
		a.energy += gain
		c.emit(Event{Kind: "energy", Name: "星决蓄能", Slot: slot, Action: c.action, Value: gain})
	}
}
func (c frame) SetCount(name string) int {
	n := 0
	for _, g := range c.team[c.owner].equipment {
		if g.category == Items && g.set == name && name != "" {
			n++
		}
	}
	return n
}
func (c frame) Ratio(key string) float64 {
	a := c.team[c.owner]
	d, skills := a.def, a.build.Skills
	if c.gear >= 0 {
		g := a.equipment[c.gear]
		d, skills = g.def, g.skills
	}
	level := max(1, skills[group(d, key)])
	table := d.Skills[key]
	if level > len(table) {
		return 0
	}
	return Value(table[level-1], 0)
}
func (c frame) After(delay int, apply func(Context)) {
	if delay <= 0 {
		apply(c)
		return
	}
	c.schedule(delay, 1, func() { apply(c) })
}
func (c frame) Record(kind, name string, value float64) {
	c.emit(Event{Kind: kind, Name: name, Slot: c.owner, Action: c.action, Value: value})
}

func (c frame) Heal(target int, name string, amount float64) {
	emit := func(slot int, value float64) {
		c.emit(Event{Kind: "heal", Name: name, Slot: c.owner, Target: &slot, Action: c.action, Value: value})
	}
	if target != Team {
		emit(target, amount*(1+c.bonus(target, "healingReceived")))
		return
	}
	// Keep a single team event when every member receives the same heal.
	// Snapshot before listeners react to any individual recipient.
	var values [3]float64
	for slot := range c.team {
		values[slot] = amount * (1 + c.bonus(slot, "healingReceived"))
	}
	recipients := values[:len(c.team)]
	if slices.Min(recipients) == slices.Max(recipients) {
		emit(Team, values[0])
		return
	}
	for slot, value := range recipients {
		emit(slot, value)
	}
}

type BuffState struct {
	Target int     `json:"target"`
	ID     string  `json:"id"`
	Stat   string  `json:"stat"`
	Amount float64 `json:"amount"`
	EndMS  int     `json:"endMs"`
}

// Permanent is an untimed buff duration and end time, distinct from Missing.
const Permanent = -2

// UntilStanceRestored is an enemy effect that expires on a real stance refill.
const UntilStanceRestored = -3

func (b BuffState) activeAt(ms int) bool {
	return b.EndMS == Permanent || b.EndMS == UntilStanceRestored || b.EndMS > ms
}

func (c frame) expireStanceBuffs() {
	var expired []*BuffState
	c.buffs = slices.DeleteFunc(c.buffs, func(b *BuffState) bool {
		if b.Target != Enemy || b.EndMS != UntilStanceRestored {
			return false
		}
		expired = append(expired, b)
		return true
	})
	for _, b := range expired {
		c.emit(Event{Kind: "buffExpired", Slot: c.owner, Name: b.ID, Target: &b.Target})
	}
}

// StackBuff adds a layer to a shared, refreshable effect and returns the new amount.
func (c frame) StackBuff(target int, id, stat string, perStack float64, maxStacks, durationMS int) float64 {
	amount := perStack
	for _, b := range c.buffs {
		if b.Target == target && b.ID == id && b.Stat == stat && b.activeAt(c.now) {
			cap := float64(maxStacks) * math.Abs(perStack)
			amount = math.Copysign(min(math.Abs(b.Amount+perStack), cap), perStack)
			break
		}
	}
	c.Buff(target, id, stat, amount, durationMS)
	return amount
}

func (c frame) Buff(target int, id, stat string, amount float64, duration int) {
	b := &BuffState{target, id, stat, amount, c.now + duration}
	if duration == Permanent || duration == UntilStanceRestored {
		b.EndMS = duration
	}
	c.buffs = slices.DeleteFunc(c.buffs, func(old *BuffState) bool { return old.Target == target && old.ID == id && old.Stat == stat })
	c.buffs = append(c.buffs, b)
	c.emit(Event{Kind: "buff", Slot: c.owner, Action: c.action, Name: id, Stat: stat, Value: amount, Target: &target, DurationMS: duration})
	if duration == Permanent || duration == UntilStanceRestored {
		return
	}
	c.schedule(duration, 0, func() {
		if i := slices.Index(c.buffs, b); i >= 0 {
			c.buffs = slices.Delete(c.buffs, i, i+1)
			c.emit(Event{Kind: "buffExpired", Slot: c.owner, Name: id, Target: &target})
		}
	})
}
func (c frame) RemoveBuff(target int, id string) {
	before := len(c.buffs)
	c.buffs = slices.DeleteFunc(c.buffs, func(b *BuffState) bool { return b.Target == target && b.ID == id })
	if len(c.buffs) < before {
		c.emit(Event{Kind: "buffExpired", Slot: c.owner, Name: id, Target: &target})
	}
}
func (c frame) HasBuff(target int, id string) bool {
	for _, b := range c.buffs {
		if b.Target == target && b.ID == id && b.activeAt(c.now) {
			return true
		}
	}
	return false
}
func (c frame) bonus(slot int, stat string) float64 {
	var sum float64
	if slot != Enemy {
		sum = c.heldMarkBonus(stat)
	}
	for _, b := range c.buffs {
		if (b.Target == slot || slot != Enemy && b.Target == Team) && b.Stat == stat && b.activeAt(c.now) {
			sum += b.Amount
		}
	}
	return sum
}
func (c frame) Stat(slot int, key string) float64 {
	if slot == Enemy {
		switch key {
		case "hp":
			return c.target.HP
		case "maxHP":
			return c.target.MaxHP
		case "toughness":
			return c.target.Toughness
		case "maxToughness":
			return c.target.MaxToughness
		case "broken":
			if c.target.Broken {
				return 1
			}
			return 0
		case "defense":
			return c.target.Defense*(1+c.bonus(Enemy, "defensePct")) + c.bonus(Enemy, "defense")
		}
		return c.bonus(Enemy, key)
	}
	return c.BaseStat(slot, key)*(1+c.BaseStat(slot, key+"Pct")+c.bonus(slot, key+"Pct")) + c.bonus(slot, key)
}
func (c frame) BaseStat(slot int, key string) float64 {
	if slot == Enemy {
		switch key {
		case "hp", "maxHP":
			return c.target.MaxHP
		case "toughness", "maxToughness":
			return c.target.MaxToughness
		case "defense":
			return c.target.Defense
		}
		return 0
	}
	if slot <= KiboTarget(0) {
		if k := c.targetKibo(slot); k != nil {
			return panel(k.def.Levels[k.level], key, true)
		}
		return 0
	}
	a := c.team[slot]
	n := panel(a.def.Levels[a.build.Level], key, true)
	for _, g := range a.equipment {
		if g.category != Kibos {
			n += panel(g.def.Levels[g.level], key, false)
		}
	}
	return n
}
func panel(base Stats, key string, character bool) float64 {
	var n float64
	switch key {
	case "attack":
		n = Value(base.Attack, 0)
	case "attackPct":
		n = Value(base.AttackPct, 0)
	case "breakPower":
		n = Value(base.BreakPower, 0)
	case "hp":
		n = Value(base.HP, 0)
	case "hpPct":
		n = Value(base.HPPct, 0)
	case "defense":
		n = Value(base.Defense, 0)
	case "defensePct":
		n = Value(base.DefensePct, 0)
	case "strength":
		n = Value(base.Strength, 0)
	case "critRate":
		fallback := 0.0
		if character {
			fallback = 0.05
		}
		n = Value(base.CritRate, fallback)
	case "critDamage":
		fallback := 0.0
		if character {
			fallback = 1.5
		}
		n = Value(base.CritDamage, fallback)
	}
	return n
}

func (c frame) Marks(element string) int { return len(c.marks[element]) }
func (c frame) TotalMarks() int {
	count := 0
	for _, stacks := range c.marks {
		count += len(stacks)
	}
	return count
}
func (c frame) AddMarks(element string, count int) {
	n := min(count, 5-c.Marks(element))
	if n <= 0 {
		return
	}
	first := c.Marks(element) == 0
	source := c
	if c.partner() != nil {
		// A Kibo grants marks to its partner. Subsequent mark procs use the partner's panel.
		source.gear = -1
	}
	for i := 0; i < n; i++ {
		c.marks[element] = append(c.marks[element], source)
	}
	if first && element == "light" {
		c.lightReadyAt = c.now + 5000
	}
	c.emit(Event{Kind: "markAdded", Slot: c.owner, Action: c.action, Element: element, Value: float64(n)})
}
func (c frame) triggerLightMarks() {
	if c.Marks("light") == 0 || c.now < c.lightReadyAt {
		return
	}
	c.lightReadyAt = c.now + 5000
	for _, source := range slices.Clone(c.marks["light"]) {
		source.action = ""
		source.Overload("光印记", "light", 0.01)
	}
}
func (c frame) ConsumeMarks(element string, count int) int {
	n := min(count, c.Marks(element))
	if n <= 0 {
		return 0
	}
	c.marks[element] = c.marks[element][n:]
	c.emit(Event{Kind: "markConsumed", Slot: c.owner, Action: c.action, Element: element, Value: float64(n)})
	c.applyConsumedMarks(element, n)
	return n
}
