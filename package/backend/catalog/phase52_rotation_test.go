package catalog_test

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"

	"azurpromilia/catalog"
	"azurpromilia/combat"
)

func TestPhase52PurpleSpiritRotations(t *testing.T) {
	registry := catalog.New()
	available := make(map[string]combat.Accessory)
	for _, spirit := range registry.Accessories[combat.Spirits] {
		if spirit.Rarity == "紫色" {
			available[spirit.Definition.Name] = spirit
		}
	}
	if len(available) != 33 {
		t.Fatalf("紫色灵子目录有 %d 张，国服表有 33 张", len(available))
	}
	draw := rand.New(rand.NewSource(520))
	// Per-member and team estimates were independently derived in docs/阶段5.2轮换.md.
	for round, tc := range []struct {
		names  [3]string
		damage [3]float64
		total  float64
	}{
		{[3]string{"星晚的追忆", "加大火力", "今日风平浪静"}, [3]float64{8143.00, 3000.74, 28034.18}, 39177.92},
		{[3]string{"安睡吧，宝贝", "拉锯！战！", "陪伴"}, [3]float64{8108.90, 3292.40, 28255.10}, 39656.40},
		{[3]string{"风语之愿", "星之种", "耕种之时"}, [3]float64{8019.03, 3028.63, 26391.12}, 37438.78},
		{[3]string{"恶作剧前奏", "一点都不痛", "嘟噜的自我修养"}, [3]float64{8110.34, 3048.90, 28130.56}, 39289.79},
		{[3]string{"编织温暖", "暗中观察", "美味稍等片刻"}, [3]float64{8008.45, 3190.06, 28218.65}, 39417.17},
	} {
		req := phase51Rotation()
		for slot, member := range req.Team {
			role := registry.Characters[member.ID].Definition.Role
			var candidates []string
			for name, spirit := range available {
				if spirit.Definition.Role == "" || spirit.Definition.Role == role {
					candidates = append(candidates, name)
				}
			}
			if len(candidates) == 0 {
				t.Fatalf("第 %d 轮：%s 的候选灵子耗尽", round+1, member.ID)
			}
			slices.Sort(candidates)
			name := candidates[draw.Intn(len(candidates))]
			if name != tc.names[slot] {
				t.Fatalf("第 %d 轮：%s 抽到 %s，手算使用 %s", round+1, member.ID, name, tc.names[slot])
			}
			req.Team[slot].Spirit = &combat.Attachment{ID: available[name].Definition.ID, Level: 1}
			delete(available, name)
		}
		t.Run(fmt.Sprintf("round_%d", round+1), func(t *testing.T) {
			got, err := registry.Simulate(req)
			if err != nil {
				t.Fatal(err)
			}
			if got.DurationMS != 14500 || got.Active != 0 {
				t.Fatalf("轮换时长 %d ms，结束槽位 %d", got.DurationMS, got.Active)
			}
			for i, want := range tc.damage {
				if diff := math.Abs(got.Members[i].Damage - want); !(diff <= .02) {
					t.Errorf("%s + %s：手算 %.2f，模拟 %.2f", req.Team[i].ID, tc.names[i], want, got.Members[i].Damage)
				}
			}
			t.Logf("%v：手算总伤 %.2f，模拟 %.2f，偏差 %+.5f%%", tc.names, tc.total, got.TotalDamage, (got.TotalDamage/tc.total-1)*100)
			if diff := math.Abs(got.TotalDamage - tc.total); !(diff <= .02) {
				t.Errorf("总伤害差值 %.4f，允许 0.02 点舍入误差", diff)
			}
		})
	}
}
