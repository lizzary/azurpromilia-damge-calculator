package combat

import (
	"fmt"
	"slices"
)

// Attachment selects only progression values. All stats and rules are owned by Go cards.
type Attachment struct {
	ID          string         `json:"id"`
	Level       int            `json:"level,omitempty"`
	Tuning      int            `json:"tuning,omitempty"`
	Stars       int            `json:"stars,omitempty"`
	SourceStage int            `json:"sourceStage,omitempty"`
	Skills      map[string]int `json:"skills,omitempty"`
}

type Category string

const (
	Kibos   Category = "kibo"
	Items   Category = "items"
	Spirits Category = "spirits"
)

type Accessory struct {
	Definition                   Definition
	Rarity                       string
	Set                          string
	Tunings, Stars, SourceStages []int
	New                          func(Attachment) Card
}

// Setup is optional. Set bonuses may examine the complete equipped build here.
type Setup interface{ Equip(Context, Build) }

// Registry is assembled once at startup and is read-only when serving requests.
type Registry struct {
	Characters  map[string]Character
	Accessories map[Category]map[string]Accessory
	Dummy       Target
}
type Target struct {
	Name    string  `json:"name"`
	Level   int     `json:"level"`
	Defense float64 `json:"defense"`
}

func group(d Definition, key string) string {
	if g := d.SkillGroups[key]; g != "" {
		return g
	}
	return key
}

func validateSelection(d Definition, level int, skills map[string]int) error {
	if _, ok := d.Levels[level]; !ok {
		return fmt.Errorf("%s: unsupported level %d", d.ID, level)
	}
	for key, lvl := range skills {
		found := false
		for name, table := range d.Skills {
			if group(d, name) == key {
				found = true
				if lvl < 1 || lvl > len(table) {
					return fmt.Errorf("%s: invalid %s level %d", d.ID, key, lvl)
				}
			}
		}
		if !found {
			return fmt.Errorf("%s: unknown skill group %q", d.ID, key)
		}
	}
	return nil
}

type equipped struct {
	card     Card
	def      Definition
	skills   map[string]int
	category Category
	set      string
	level    int
}
type actor struct {
	build            Build
	def              Definition
	card             Card
	equipment        []equipped
	ready            map[Action]int
	skillReductionMS int
	energy           float64
}

func allowed(options []int, n int) bool {
	return len(options) == 0 && n == 0 || slices.Contains(options, n)
}

func (r Registry) load(b Build) (*actor, error) {
	ch, ok := r.Characters[b.ID]
	if !ok {
		return nil, fmt.Errorf("unknown character %q", b.ID)
	}
	if b.Level == 0 {
		b.Level = 90
	}
	if b.Tuning != 0 {
		return nil, fmt.Errorf("%s: only tuning 0 is supported", b.ID)
	}
	if err := validateSelection(ch.Definition, b.Level, b.Skills); err != nil {
		return nil, err
	}
	a := &actor{build: b, def: ch.Definition, card: ch.New(b), ready: map[Action]int{}, energy: 100}
	add := func(cat Category, selection Attachment) error {
		entry, ok := r.Accessories[cat][selection.ID]
		if !ok {
			return fmt.Errorf("unknown %s %q", cat, selection.ID)
		}
		if cat == Items && selection.Level == 0 {
			selection.Level = 15
		}
		if (cat == Spirits || cat == Kibos) && selection.Level == 0 {
			selection.Level = 1
		}
		// Stages II through V each raise the active skill once. A supplied
		// skill level is an explicit selection for this simulation.
		if cat == Kibos && selection.SourceStage > 1 && len(selection.Skills) == 0 {
			selection.Skills = map[string]int{"active": selection.SourceStage}
		}
		if cat == Items && selection.Level != 15 {
			return fmt.Errorf("equipment must be enhanced to +15")
		}
		if err := validateSelection(entry.Definition, selection.Level, selection.Skills); err != nil {
			return err
		}
		if !allowed(entry.Tunings, selection.Tuning) || !allowed(entry.Stars, selection.Stars) || !allowed(entry.SourceStages, selection.SourceStage) {
			return fmt.Errorf("%s: unsupported progression", selection.ID)
		}
		a.equipment = append(a.equipment, equipped{entry.New(selection), entry.Definition, selection.Skills, cat, entry.Set, selection.Level})
		return nil
	}
	if b.Kibo != nil {
		if err := add(Kibos, *b.Kibo); err != nil {
			return nil, err
		}
	}
	for _, it := range b.Items {
		if err := add(Items, it); err != nil {
			return nil, err
		}
	}
	if b.Spirit != nil {
		if err := add(Spirits, *b.Spirit); err != nil {
			return nil, err
		}
	}
	return a, nil
}
