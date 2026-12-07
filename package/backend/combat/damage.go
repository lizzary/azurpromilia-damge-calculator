package combat

import "math"

func (c frame) Hit(name, element string, ratio float64) {
	c.HitWithStat(name, element, "attack", ratio)
}
func (c frame) HitAs(action Action, name, element string, ratio float64) {
	c.action = action
	c.Hit(name, element, ratio)
}
func (c frame) HitWithStat(name, element, stat string, ratio float64) {
	c.damage(name, element, stat, ratio, false)
	if element != "true" && ratio > 0 {
		c.triggerLightMarks()
	}
}
func (c frame) Overload(name, element string, ratio float64) {
	c.damage(name, element, "attack", ratio, true)
}
func (c frame) damage(name, element, stat string, ratio float64, overload bool) {
	targetOfBuffs := c.owner
	if c.partner() != nil {
		targetOfBuffs = KiboTarget(c.owner)
	}
	amount := max(0, ratio) * c.SourceStat(stat)
	kind := "damage"
	critChance := 0.0
	if element != "true" {
		g := float64(500 + 5*c.Level())
		defense := max(0, (c.Stat(Enemy, "defense")-c.bonus(targetOfBuffs, "penetration"))*(1-c.bonus(targetOfBuffs, "penetrationPct")))
		level := math.Pow(0.96, float64(max(0, c.target.Level-c.Level())))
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
			amount *= 1 + critChance*(critDamage-1)
		}
		amount *= 1 + bonus
	}
	c.result.TotalDamage += amount
	c.result.Members[c.owner].Damage += amount
	c.emit(Event{Kind: kind, Name: name, Slot: c.owner, Action: c.action, Element: element, Value: amount, CritChance: critChance})
}
