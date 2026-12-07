package combat

// Mark ownership and stack limits live in the timeline. Keeping these effects
// derived from the current stacks makes them immediately follow any consumer.
func (c frame) heldMarkBonus(stat string) float64 {
	switch stat {
	case "attackPct":
		return .005 * float64(c.Marks("fire"))
	case "critRate":
		return .002 * float64(c.Marks("thunder"))
	case "critDamage":
		return .004 * float64(c.Marks("thunder"))
	case "penetrationPct":
		return .003 * float64(c.Marks("ice"))
	case "allElementDamage":
		return .004 * float64(c.Marks("dark"))
	case "damage":
		return .004 * float64(c.Marks("water"))
	case "overloadCrit":
		return .002 * float64(c.Marks("wood"))
	case "breakEfficiency":
		return .006 * float64(c.Marks("earth"))
	}
	return 0
}

// The triggering skill supplies its immediate overload hit. Here each element
// applies only its additional effect, scaled by the number actually consumed.
func (c frame) applyConsumedMarks(element string, count int) {
	n := float64(count)
	const duration = 15000
	switch element {
	case "fire":
		for second := 1; second <= 6; second++ {
			c.After(second*1000, func(tick Context) {
				tick.Overload("火超限·灼烧", "fire", .10*n)
			})
		}
	case "thunder":
		target := c.owner
		if c.partner() != nil {
			target = KiboTarget(c.owner)
		}
		c.Buff(target, "雷超限", "penetrationPct", .003*n, duration)
	case "ice":
		c.Buff(Enemy, "冰超限", "frozen", 1, 2500+500*count)
	case "water":
		c.Buff(Enemy, "水超限", "defensePct", -.005*n, duration)
	case "dark":
		c.Buff(Enemy, "暗超限", "allElementVulnerability", .004*n, duration)
	case "earth":
		c.Buff(Enemy, "地超限", "breakVulnerability", .20*n, duration)
	case "wood":
		c.Buff(Team, "木超限", "strengthPct", .03*n, duration)
	case "light":
		if c.partner() == nil {
			c.Hit("光超限·真实伤害", "true", .30*n)
		}
	case "wind":
		a := c.team[c.owner]
		a.energy = min(100, a.energy+.3*n)
	}
}
