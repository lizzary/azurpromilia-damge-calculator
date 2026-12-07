package combat

import "math"

func (c frame) Hit(name, element string, ratio float64) {
	c.HitWithStat(name, element, "attack", ratio)
}
func (c frame) HitGroup(name, element string, ratioPerHit float64, count int) {
	c.hit(name, element, "attack", ratioPerHit, count)
}
func (c frame) HitAs(action Action, name, element string, ratio float64) {
	c.action = action
	c.Hit(name, element, ratio)
}
func (c frame) HitWithStat(name, element, stat string, ratio float64) {
	c.hit(name, element, stat, ratio, 1)
}
func (c frame) hit(name, element, stat string, ratio float64, count int) {
	if count <= 0 {
		return
	}
	stance := c.hitBreakRatio(name, element, .20)
	c.damage(name, element, stat, ratio*float64(count), stance*float64(count), false)
	if element != "true" && ratio > 0 {
		c.triggerLightMarks()
	}
}
func (c frame) Overload(name, element string, ratio float64) {
	c.OverloadWithBreak(name, element, ratio, c.hitBreakRatio(name, element, 0))
}

func (c frame) OverloadWithBreak(name, element string, damageRatio, breakRatio float64) {
	c.damage(name, element, "attack", damageRatio, breakRatio, true)
}

// An element suffix distinguishes separately modeled portions of a mixed hit.
func (c frame) hitBreakRatio(name, element string, fallback float64) float64 {
	def := c.team[c.owner].def
	if c.gear >= 0 {
		def = c.team[c.owner].equipment[c.gear].def
	}
	if ratio, ok := def.BreakRatios[name+"/"+element]; ok {
		return Value(ratio, fallback)
	}
	if ratio, ok := def.BreakRatios[name]; ok {
		return Value(ratio, fallback)
	}
	return fallback
}

func (c frame) stanceDamage(element string, ratio float64, source int, levelFactor float64) float64 {
	if c.target.Broken || element == "true" {
		return 0
	}
	efficiency := c.bonus(source, "breakEfficiency")
	switch c.action {
	case Light:
		efficiency += c.bonus(source, "normalBreakEfficiency")
	case Heavy:
		efficiency += c.bonus(source, "heavyBreakEfficiency")
	}
	return ratio * c.SourceStat("breakPower") * max(0, 1+efficiency) *
		max(0, 1+c.bonus(Enemy, "breakVulnerability")) *
		max(0, 1+c.bonus(Enemy, element+"BreakVulnerability")) * levelFactor
}

func (c frame) damage(name, element, stat string, ratio, breakRatio float64, overload bool) {
	targetOfBuffs := c.owner
	if c.partner() != nil {
		targetOfBuffs = KiboTarget(c.owner)
	}
	base := c.SourceStat(stat)
	if c.partner() != nil && c.target.Broken && stat == "attack" {
		base += c.BaseStat(targetOfBuffs, "attack") * c.bonus(targetOfBuffs, "brokenAttackPct")
	}
	amount := max(0, ratio) * base
	kind := "damage"
	critChance := 0.0
	level := math.Pow(0.96, float64(max(0, c.target.Level-c.Level())))
	if element != "true" {
		g := float64(500 + 5*c.Level())
		defense := max(0, (c.Stat(Enemy, "defense")-c.bonus(targetOfBuffs, "penetration"))*(1-c.bonus(targetOfBuffs, "penetrationPct")))
		strength := c.SourceStat("strength")
		amount *= g / (g + defense) * level * (1 + strength/4000)
		elementBonus := c.bonus(targetOfBuffs, element+"Damage") + c.bonus(targetOfBuffs, "allElementDamage")
		bonus := c.bonus(targetOfBuffs, "damage") + c.bonus(Enemy, "vulnerability")
		if c.partner() != nil {
			bonus += c.bonus(c.owner, "kiboDamage")
			if element == "fire" {
				elementBonus += c.bonus(c.owner, "kiboFireDamage")
			}
		}
		amount *= 1 + elementBonus + c.bonus(Enemy, element+"Vulnerability") + c.bonus(Enemy, "allElementVulnerability")
		if overload {
			kind = "overload"
			bonus += c.bonus(targetOfBuffs, "overloadDamage") + c.bonus(targetOfBuffs, element+"OverloadDamage")
			amount *= 1 + c.bonus(targetOfBuffs, "finalOverloadDamage")
			amount *= (1 + strength/100) * (1 + min(1, max(0, c.SourceStat("overloadCrit"))))
		} else {
			actionKey := string(c.action)
			if c.action == Light {
				actionKey = "normal" // lightDamage is the 光 element.
			} else if c.action == Kibo {
				actionKey = "kiboSkill" // kiboDamage already applies to all partner attacks above.
			}
			bonus += c.bonus(targetOfBuffs, actionKey+"Damage")
			critChance = min(1, max(0, c.SourceStat("critRate")+c.bonus(targetOfBuffs, actionKey+"CritRate")))
			critDamage := c.SourceStat("critDamage") + c.bonus(targetOfBuffs, actionKey+"CritDamage")
			if c.partner() != nil && c.target.Broken {
				critDamage += c.bonus(targetOfBuffs, "brokenCritDamage")
			}
			amount *= 1 + critChance*(critDamage-1)
		}
		amount *= 1 + bonus
	}
	if c.target.Broken {
		multiplier := 1.5
		if !overload {
			multiplier += c.bonus(Enemy, "brokenNormalVulnerability")
		}
		amount *= multiplier
	}
	var stance float64
	if ratio > 0 {
		stance = c.stanceDamage(element, breakRatio, targetOfBuffs, level)
	}
	c.settleHit(Event{TimeMS: c.now, Kind: kind, Name: name, Slot: c.owner, Action: c.action,
		Element: element, Value: amount, CritChance: critChance}, stance)
}
