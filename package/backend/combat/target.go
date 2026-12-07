package combat

import "fmt"

// Target is the read-only catalog entry. Defense is the default level's panel
// and is also used by single-level targets supplied by other registries.
type Target struct {
	Name    string              `json:"name"`
	Level   int                 `json:"level"`
	Defense float64             `json:"defense"`
	Levels  map[int]TargetPanel `json:"levels,omitempty"`
}

type TargetPanel struct {
	HP        float64 `json:"hp"`
	Defense   float64 `json:"defense"`
	Toughness float64 `json:"toughness"`
}

type TargetOptions struct {
	Level         int    `json:"level,omitempty"`
	HPMode        string `json:"hpMode,omitempty"`
	ToughnessMode string `json:"toughnessMode,omitempty"`
}

type TargetState struct {
	TargetOptions
	Name         string  `json:"name"`
	Defense      float64 `json:"defense"`
	HP           float64 `json:"hp"`
	MaxHP        float64 `json:"maxHP"`
	Toughness    float64 `json:"toughness"`
	MaxToughness float64 `json:"maxToughness"`
	Broken       bool    `json:"broken"`
}

const infinitePool = 999999999

func (t Target) resolve(options TargetOptions) (TargetState, error) {
	if options.Level == 0 {
		options.Level = t.Level
	}
	panel, ok := t.Levels[options.Level]
	if !ok {
		if len(t.Levels) != 0 || options.Level != t.Level {
			return TargetState{}, fmt.Errorf("unsupported target level %d", options.Level)
		}
		panel = TargetPanel{HP: infinitePool, Defense: t.Defense, Toughness: infinitePool}
	}
	if options.HPMode == "" {
		options.HPMode = "finite"
	}
	switch options.HPMode {
	case "finite":
	case "infinite":
		panel.HP = infinitePool
	default:
		return TargetState{}, fmt.Errorf("invalid target hpMode %q", options.HPMode)
	}
	if options.ToughnessMode == "" {
		options.ToughnessMode = "finite"
	}
	switch options.ToughnessMode {
	case "finite", "broken":
	case "infinite":
		panel.Toughness = infinitePool
	default:
		return TargetState{}, fmt.Errorf("invalid target toughnessMode %q", options.ToughnessMode)
	}
	state := TargetState{TargetOptions: options, Name: t.Name, Defense: panel.Defense,
		HP: panel.HP, MaxHP: panel.HP, Toughness: panel.Toughness, MaxToughness: panel.Toughness,
		Broken: options.ToughnessMode == "broken"}
	if state.Broken {
		state.Toughness = 0
	}
	return state, nil
}

// An individual hit can empty each bar once. Excess damage still counts
// towards DPS. The next hit, even at the same time, sees the refilled bar.
func deplete(current *float64, maximum, amount float64) (lost float64, emptied bool) {
	lost = min(*current, max(0, amount))
	*current -= lost
	if lost > 0 && *current == 0 {
		*current = maximum
		return lost, true
	}
	return lost, false
}

func (c frame) settleHit(hit Event, stance float64) {
	hpLoss, defeated := deplete(&c.target.HP, c.target.MaxHP, hit.Value)
	stanceLoss, broken := deplete(&c.target.Toughness, c.target.MaxToughness, stance)
	c.result.TotalDamage += hit.Value
	c.result.Members[c.owner].Damage += hit.Value
	hit.HPLoss, hit.ToughnessLoss = hpLoss, stanceLoss
	// Log the hit first. Resolve its bar transitions before a hit listener can
	// apply a new pursuit stack or deal follow-up damage to the refilled target.
	c.result.Events = append(c.result.Events, hit)
	if broken {
		c.expireStanceBuffs()
		c.emit(Event{Kind: "stanceBroken", Name: hit.Name, Slot: c.owner, Action: c.action, Value: stanceLoss})
	}
	if defeated {
		c.emit(Event{Kind: "defeated", Name: hit.Name, Slot: c.owner, Action: c.action, Value: hpLoss})
	}
	c.notify(hit)
}
