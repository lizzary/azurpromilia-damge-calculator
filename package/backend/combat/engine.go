package combat

import (
	"fmt"
	"math"
)

type Input struct {
	Action Action `json:"action"`
	Slot   *int   `json:"slot,omitempty"` // zero-based destination for switch
}
type Request struct {
	Team    []Build       `json:"team"`
	Actions []Input       `json:"actions"`
	Target  TargetOptions `json:"target,omitempty"`
}
type Availability struct {
	Ready       bool `json:"ready"`
	RemainingMS int  `json:"remainingMs,omitempty"`
}
type Member struct {
	ID     string  `json:"id"`
	Damage float64 `json:"damage"`
	Energy float64 `json:"energy"`
}
type Result struct {
	Target      TargetState             `json:"target"`
	DurationMS  int                     `json:"durationMs"`
	TotalDamage float64                 `json:"totalDamage"`
	DPS         float64                 `json:"dps"`
	Active      int                     `json:"activeSlot"`
	Members     []Member                `json:"members"`
	Events      []Event                 `json:"events"`
	Available   map[Action]Availability `json:"available"`
	Buffs       []BuffState             `json:"buffs"`
	Marks       map[string]int          `json:"marks"`
}
type simulation struct {
	now, active, serial int
	started             bool
	last                Action
	step                int
	target              TargetState
	team                []*actor
	pending             queue
	buffs               []*BuffState
	marks               map[string][]frame // preserve the source of each stack
	lightReadyAt        int
	result              Result
}

func (r Registry) Simulate(req Request) (Result, error) {
	if len(req.Team) < 1 || len(req.Team) > 3 {
		return Result{}, fmt.Errorf("team must contain 1 to 3 characters")
	}
	if len(req.Actions) > 2048 {
		return Result{}, fmt.Errorf("maximum 2048 actions")
	}
	target, err := r.Dummy.resolve(req.Target)
	if err != nil {
		return Result{}, err
	}
	s := &simulation{
		target: target, marks: make(map[string][]frame),
		result: Result{Events: []Event{}, Buffs: []BuffState{}, Marks: map[string]int{}, Available: map[Action]Availability{}},
	}
	seen := map[string]bool{}
	for _, b := range req.Team {
		if seen[b.ID] {
			return Result{}, fmt.Errorf("duplicate character %q", b.ID)
		}
		seen[b.ID] = true
		a, err := r.load(b)
		if err != nil {
			return Result{}, err
		}
		s.team = append(s.team, a)
		s.result.Members = append(s.result.Members, Member{ID: b.ID})
	}
	s.eachCard("", func(ctx frame, card Card) {
		if setup, ok := card.(Setup); ok {
			setup.Equip(ctx, s.team[ctx.owner].build)
		}
	})
	for i, in := range req.Actions {
		if err := s.input(in); err != nil {
			return Result{}, fmt.Errorf("actions[%d]: %w", i, err)
		}
	}
	s.result.Active, s.result.DurationMS = s.active, s.now
	if s.now > 0 {
		s.result.DPS = s.result.TotalDamage * 1000 / float64(s.now)
	}
	for i, a := range s.team {
		s.result.Members[i].Energy = a.energy
	}
	for _, b := range s.buffs {
		s.result.Buffs = append(s.result.Buffs, *b)
	}
	for el, owners := range s.marks {
		s.result.Marks[el] = len(owners)
	}
	for _, kind := range []Action{Light, Heavy, Skill, Ultimate, Kibo} {
		_, _, availability := s.plan(s.active, kind)
		s.result.Available[kind] = availability
	}
	s.result.Target = s.target
	return s.result, nil
}

func (s *simulation) eachCard(kind Action, fn func(frame, Card)) {
	for slot, a := range s.team {
		fn(frame{s, slot, -1, kind}, a.card)
		for i, gear := range a.equipment {
			if gear.category == Spirits && gear.def.Role != "" && gear.def.Role != a.def.Role {
				continue
			}
			fn(frame{s, slot, i, kind}, gear.card)
		}
	}
}
func (s *simulation) emit(ev Event) {
	ev.TimeMS = s.now
	s.result.Events = append(s.result.Events, ev)
	s.notify(ev)
}
func (s *simulation) notify(ev Event) {
	s.eachCard(ev.Action, func(ctx frame, card Card) {
		if l, ok := card.(Listener); ok {
			l.OnEvent(ctx, ev)
		}
	})
}
func (s *simulation) nextStep(kind Action) int {
	if kind == s.last && (kind == Light || kind == Heavy) {
		return s.step + 1
	}
	return 1
}
func (s *simulation) plan(slot int, kind Action) (frame, Move, Availability) {
	a := s.team[slot]
	ctx := frame{s, slot, -1, kind}
	if kind == Kibo {
		// An empty slot still accepts the independent input.
		m := Move{Name: "奇波技能", Apply: func(Context) {}}
		for i, gear := range a.equipment {
			if gear.category == Kibos {
				ctx.gear = i
				candidate := gear.card.Plan(ctx, kind, 1)
				if candidate.Apply != nil {
					m = candidate
				}
				break
			}
		}
		m.DurationMS, m.CooldownMS = 0, 0
		return ctx, m, Availability{Ready: true}
	}
	if left := a.ready[kind] - ctx.cooldownClock(); left > 0 {
		return ctx, Move{}, Availability{RemainingMS: left}
	}
	if kind == Ultimate {
		if deficit := a.def.Parameters["ultimateEnergy"] - a.energy; deficit > 1e-9 {
			if rate := s.energyRate(slot); rate > 0 {
				return ctx, Move{}, Availability{RemainingMS: int(math.Ceil(deficit * 1000 / rate))}
			}
			return ctx, Move{}, Availability{}
		}
	}
	m := a.card.Plan(ctx, kind, s.nextStep(kind))
	if m.Apply == nil {
		return ctx, m, Availability{RemainingMS: m.CooldownMS}
	}
	return ctx, m, Availability{Ready: true}
}
func (s *simulation) perform(ctx frame, m Move) {
	effect := ctx
	if m.DamageAction != "" {
		effect.action = m.DamageAction
	}
	ms := m.DurationMS
	switch {
	case ctx.action == Exit:
		ms = 0
	case ctx.action == Enter:
		ms = 1000
	case ms < 0 && effect.action == Light:
		ms = 500
	case ms < 0:
		ms = 1000
	}
	s.emit(Event{Kind: "start", Slot: ctx.owner, Action: ctx.action, Name: m.Name})
	s.advance(s.now + ms)
	if ctx.action == Ultimate {
		a := s.team[ctx.owner]
		a.energy = max(0, a.energy-a.def.Parameters["ultimateEnergy"])
	}
	s.team[ctx.owner].ready[ctx.action] = ctx.cooldownClock() + m.CooldownMS
	m.Apply(effect)
	s.emit(Event{Kind: "action", Slot: ctx.owner, Action: ctx.action, DamageAction: m.DamageAction, Name: m.Name, Healing: m.Healing})
}
func (s *simulation) automatic(slot int, kind Action) {
	ctx, m, status := s.plan(slot, kind)
	if status.Ready {
		s.perform(ctx, m)
	}
}
func (s *simulation) input(in Input) error {
	if in.Action == Switch {
		if in.Slot == nil || *in.Slot < 0 || *in.Slot >= len(s.team) {
			return fmt.Errorf("invalid switch slot")
		}
		if *in.Slot == s.active {
			return nil
		}
		outgoing := s.active
		s.active = *in.Slot
		s.last, s.step = "", 0
		s.emit(Event{Kind: "switch", Slot: s.active, Action: Switch})
		if s.started {
			// Both handoff skills start on the same tick with the new slot active.
			s.automatic(outgoing, Exit)
			s.automatic(s.active, Enter)
		}
		return nil
	}
	if in.Slot != nil {
		return fmt.Errorf("slot is only valid for switch")
	}
	switch in.Action {
	case Light, Heavy, Skill, Ultimate, Kibo:
	default:
		return fmt.Errorf("unknown action %q", in.Action)
	}
	ctx, m, status := s.plan(s.active, in.Action)
	if !status.Ready {
		return fmt.Errorf("%s unavailable (remaining %d ms)", in.Action, status.RemainingMS)
	}
	s.started = true
	if in.Action != Kibo && !m.PreserveCombo {
		s.step = s.nextStep(in.Action)
		s.last = in.Action
	}
	s.perform(ctx, m)
	return nil
}
