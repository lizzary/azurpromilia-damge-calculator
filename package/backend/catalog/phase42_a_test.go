package catalog_test

import (
	"azurpromilia/catalog"
	"azurpromilia/combat"
	"math"
	"testing"
)

func TestPhase42CathbelleHanyouyouPengpeng(t *testing.T) {
	const a, h, e, q, k = combat.Light, combat.Heavy, combat.Skill, combat.Ultimate, combat.Kibo
	// E awards thunder and dark. The second-form heavy spends thunder after hitting.
	// Q spends dark, replacing its 0.4% held damage with 0.4% vulnerability.
	cathUnit := (583. + 53) * 1.16 * (1 + 171./4000)
	cath := cathUnit * ((3.10*1.025+1.95*(1+.052*.504)*1.004)/2 +
		1.004/1.997*(2*.40*(1+171./100)+(10.60+2.90)*1.025))

	// Each heavy detonates five fireworks. The first grants 8% strength and
	// 10% fire damage; the second grants another 8% and one more fire mark.
	hanUnit := (565. + 57) * 1.025 / 2
	const strength = 226. / 4000
	han := hanUnit * (1.16*(1+strength)*1.05 +
		1.219*(1+strength)*1.35 +
		1.219*(1+1.08*strength)*1.10*1.65 +
		1.224*(1+1.16*strength)*1.10*3.90 +
		1.239*(1+1.40*strength)*1.10*.76)

	// One input lands both opening hits. Two flurry inputs deal 6% and 25%;
	// the derived heavy receives 6%, then enables the team buff from E.
	pengUnit := (651. + 57) * (1 + 233./4000) * 1.025 / 2
	peng := pengUnit * (1.034*(.16+.30+.30+.06+.25+1.70*1.06+1.65) +
		1.088*(7.50*1.10+.60*1.06*1.30))

	for _, tc := range []struct {
		id, kibo, spirit string
		moves            []combat.Action
		ms               int
		want             float64
	}{
		{"cathbelle", "yinbawa", "farmingtime", []combat.Action{k, e, h, q, h}, 4000, cath},
		{"hanyouyou", "yinbawa", "futurestar", []combat.Action{k, e, h, h, q, a}, 4500, han},
		{"pengpeng", "sencailingdie", "futurestar", []combat.Action{k, a, a, a, a, h, e, q, h}, 6500, peng},
	} {
		t.Run(tc.id, func(t *testing.T) {
			req := combat.Request{Team: []combat.Build{{ID: tc.id, Level: 90, Kibo: &combat.Attachment{ID: tc.kibo, Level: 1}, Spirit: &combat.Attachment{ID: tc.spirit, Level: 1}}}}
			for _, action := range tc.moves {
				req.Actions = append(req.Actions, combat.Input{Action: action})
			}
			result, err := registryWithTargetDefense(950).Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("手算 %.2f，模拟 %.2f，时长 %d ms", tc.want, result.TotalDamage, result.DurationMS)
			if math.Abs(result.TotalDamage-tc.want) > .02 || result.DurationMS != tc.ms {
				t.Fatal("装配轴与手算不符")
			}
			switch tc.id {
			case "cathbelle":
				if result.Available[e].RemainingMS != 7000 || result.Marks["dark"] != 0 || result.Marks["thunder"] != 0 {
					t.Fatal("重击未按派生消印及减冷却", result.Available[e], result.Marks)
				}
			case "hanyouyou":
				if result.Marks["fire"] != 5 {
					t.Fatal("焰火轴应叠满火印", result.Marks)
				}
			case "pengpeng":
				if result.Marks["earth"] != 5 {
					t.Fatal("派生星鸣与星决应获得五枚地印", result.Marks)
				}
			}
		})
	}
}

func TestPhase42HanyouyouSwitchKeepsOriginalFireBonusExpiry(t *testing.T) {
	slot := 1
	res, err := catalog.New().Simulate(combat.Request{
		Team:    []combat.Build{{ID: "hanyouyou"}, {ID: "pengpeng"}},
		Actions: []combat.Input{{Action: combat.Skill}, {Action: combat.Heavy}, {Action: combat.Light}, {Action: combat.Switch, Slot: &slot}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range res.Buffs {
		if b.ID == "来点好玩的！" && b.Target == slot && b.EndMS == 26000 {
			return
		}
	}
	t.Fatalf("2秒引爆的火伤应传给新主控并于26秒结束，当前增益 %v", res.Buffs)
}

func TestPhase42PengpengFullFlurry(t *testing.T) {
	req := combat.Request{Team: []combat.Build{{ID: "pengpeng", Level: 90}}}
	for range 8 {
		req.Actions = append(req.Actions, combat.Input{Action: combat.Light})
	}
	res, err := catalog.New().Simulate(req)
	if err != nil {
		t.Fatal(err)
	}
	want := 651 * 3.67 * (1 + 233./4000) * 1.025 * 950 / (950 + 1092)
	if math.Abs(res.TotalDamage-want) > .01 || res.DurationMS != 4500 {
		t.Fatalf("满连段 %.2f/%d ms，需要 %.2f/4500 ms", res.TotalDamage, res.DurationMS, want)
	}
}
