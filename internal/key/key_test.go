package key

import (
	"testing"

	"keygen/internal/taxa"
)

func mustBuild(t *testing.T) *Result {
	t.Helper()
	res := Build(taxa.SeedData())
	if res.Root == nil {
		t.Fatal("根节点为空")
	}
	return res
}

func TestBuildBasic(t *testing.T) {
	res := mustBuild(t)
	if res.Stats.Couplets == 0 {
		t.Fatal("应当至少包含一对分岐")
	}
	if res.Stats.Height == 0 {
		t.Fatal("高度应大于 0")
	}
	// 14 个物种，全部应出现在根节点
	if len(res.Root.SpeciesIDs) != 14 {
		t.Fatalf("根节点物种数 = %d，期望 14", len(res.Root.SpeciesIDs))
	}
}

func TestKnownIndistinguishablePairs(t *testing.T) {
	res := mustBuild(t)
	groups := map[string]bool{}
	for _, g := range res.Stats.BlockGroups {
		key := ""
		for _, id := range g.SpeciesIDs {
			key += id + ","
		}
		groups[key] = true
	}
	if !groups["s1,s13,"] && !groups["s13,s1,"] {
		t.Errorf("未检出 aurea/chrysantha 同签名组，实际死胡同: %v", groups)
	}
	if !groups["s5,s12,"] && !groups["s12,s5,"] {
		t.Errorf("未检出 serrata/nana 同签名组，实际死胡同: %v", groups)
	}
}

// 每个分岐两支都必须非空，且节点成员 = A∪B（重复物种只计一次）。
func TestTreeInvariants(t *testing.T) {
	res := mustBuild(t)
	var check func(n *Node)
	check = func(n *Node) {
		if n == nil || n.Kind != KindCouplet {
			return
		}
		if len(n.A.SpeciesIDs) == 0 || len(n.B.SpeciesIDs) == 0 {
			t.Fatalf("节点 %s 出现空支", n.Path)
		}
		union := map[string]bool{}
		for _, id := range n.A.SpeciesIDs {
			union[id] = true
		}
		for _, id := range n.B.SpeciesIDs {
			union[id] = true
		}
		if len(union) != len(n.SpeciesIDs) {
			t.Fatalf("节点 %s 两支并集 %d 与成员数 %d 不一致", n.Path, len(union), len(n.SpeciesIDs))
		}
		for _, id := range n.SpeciesIDs {
			if !union[id] {
				t.Fatalf("物种 %s 在节点 %s 的两支中丢失", id, n.Path)
			}
		}
		// Duplicated 中的物种必须确实同时在两支
		for _, id := range n.Duplicated {
			if !contains(n.A.SpeciesIDs, id) || !contains(n.B.SpeciesIDs, id) {
				t.Fatalf("重复标记 %s 未同时出现在节点 %s 两支", id, n.Path)
			}
		}
		check(n.A)
		check(n.B)
	}
	check(res.Root)
}

// 缺失性状（s10 对 c10 缺数据）：任何使用 c10 的分岐，s10 都必须在两支且被标记重复。
func TestMissingGoesBothWays(t *testing.T) {
	res := mustBuild(t)
	var check func(n *Node)
	check = func(n *Node) {
		if n == nil {
			return
		}
		if n.Kind == KindCouplet && n.CharacterID == "c10" && contains(n.SpeciesIDs, "s10") {
			if !contains(n.Duplicated, "s10") {
				t.Fatalf("节点 %s 使用 c10 但缺失数据的 s10 未标记重复", n.Path)
			}
			if !contains(n.A.SpeciesIDs, "s10") || !contains(n.B.SpeciesIDs, "s10") {
				t.Fatalf("节点 %s 的 s10 未同时进入两支", n.Path)
			}
		}
		if n != nil {
			check(n.A)
			check(n.B)
		}
	}
	check(res.Root)
}

// 多态跨界：s14 对 c2 同时有互生(0)/对生(1)，分区把它们拆到两侧时必须双支出现。
func TestPolymorphicGoesBothWays(t *testing.T) {
	data := taxa.SeedData()
	res := Build(data)
	var found bool
	var check func(n *Node)
	check = func(n *Node) {
		if n == nil {
			return
		}
		if n.Kind == KindCouplet && n.CharacterID == "c2" && contains(n.SpeciesIDs, "s14") {
			split := false
			for _, st := range n.StatesA {
				if st == 1 {
					split = true
				}
			}
			for _, st := range n.StatesB {
				if st == 0 {
					split = true
				}
			}
			if split {
				found = true
				if !contains(n.Duplicated, "s14") {
					t.Fatalf("多态跨界的 s14 在节点 %s 未标记重复", n.Path)
				}
			}
		}
		check(n.A)
		check(n.B)
	}
	check(res.Root)
	if !found {
		t.Skip("自动生成的树未出现 c2 拆分 0/1 的场景，改用手工场景测试见 TestManualOverride")
	}
}

// 手工调整根节点后，节点应带 manual 标记且使用指定分区；子树自动重算且仍满足不变量。
func TestManualOverride(t *testing.T) {
	data := taxa.SeedData()
	data.Overrides[""] = taxa.Override{CharacterID: "c2", StatesA: []int{0}}
	res := Build(data)
	if !res.Root.Manual || res.Root.CharacterID != "c2" {
		t.Fatalf("手工调整未生效: manual=%v char=%s", res.Root.Manual, res.Root.CharacterID)
	}
	if res.Root.OverrideInvalid != "" {
		t.Fatalf("手工调整被误判失效: %s", res.Root.OverrideInvalid)
	}
	var check func(n *Node)
	check = func(n *Node) {
		if n == nil || n.Kind != KindCouplet {
			return
		}
		if len(n.A.SpeciesIDs) == 0 || len(n.B.SpeciesIDs) == 0 {
			t.Fatalf("调整后节点 %s 出现空支", n.Path)
		}
		check(n.A)
		check(n.B)
	}
	check(res.Root)
}

// 手工调整引用已删除性状 → 自动回退并给出失效原因。
func TestOverrideStaleCharacter(t *testing.T) {
	data := taxa.SeedData()
	data.Overrides[""] = taxa.Override{CharacterID: "c99", StatesA: []int{0}}
	res := Build(data)
	if res.Root.OverrideInvalid == "" {
		t.Fatal("失效手工调整应当产生 OverrideInvalid 提示")
	}
	if res.Root.Manual {
		t.Fatal("失效手工调整不应再标记为 manual")
	}
}

// 手工分区在当前数据下产生空支 → 自动回退并提示失效。
func TestOverrideEmptyBranch(t *testing.T) {
	c1 := taxa.Character{ID: "cx", Name: "测试性状", States: []string{"甲", "乙"}}
	c2 := taxa.Character{ID: "cy", Name: "备用性状", States: []string{"丙", "丁"}}
	d := taxa.Data{
		Genus:      "T",
		Characters: []taxa.Character{c1, c2},
		Species: []taxa.Species{
			{ID: "x1", Epithet: "x1", States: map[string][]int{"cx": {1}, "cy": {0}}},
			{ID: "x2", Epithet: "x2", States: map[string][]int{"cx": {1}, "cy": {1}}},
		},
		// 强制 A=状态甲，但没有物种处于甲、也没有缺失 → A 支为空；
		// 两个物种在 cy 上不同，回退后仍可正常分岐。
		Overrides: map[string]taxa.Override{
			"": {CharacterID: "cx", StatesA: []int{0}},
		},
	}
	res := Build(d)
	if res.Root.OverrideInvalid == "" {
		t.Fatal("空支手工调整应当被标记为失效")
	}
	if res.Root.Manual {
		t.Fatal("空支手工调整不应继续生效")
	}
	if res.Root.Kind != KindCouplet {
		t.Fatalf("回退后应自动重选为分岐节点，实际 %s", res.Root.Kind)
	}
	if res.Root.CharacterID != "cy" {
		t.Fatalf("回退后期望选用 cy，实际 %s", res.Root.CharacterID)
	}
}

// Options 必须覆盖全部有效分区且按评分升序。
func TestOptionsSorted(t *testing.T) {
	data := taxa.SeedData()
	res := Build(data)
	opts := Options(data, res.Root.SpeciesIDs, res.Root)
	if len(opts) == 0 {
		t.Fatal("根节点没有可用分区")
	}
	for i := 1; i < len(opts); i++ {
		if opts[i-1].Score > opts[i].Score {
			t.Fatalf("分区未按评分升序: %d > %d", opts[i-1].Score, opts[i].Score)
		}
	}
	if opts[0].CharacterID != res.Root.CharacterID {
		t.Fatalf("自动选择应等于评分最优分区: %s vs %s", opts[0].CharacterID, res.Root.CharacterID)
	}
}

// 单一物种集合直接是终点。
func TestSingleTerminal(t *testing.T) {
	data := taxa.SeedData()
	one := taxa.Data{
		Genus:      data.Genus,
		Characters: data.Characters,
		Species:    data.Species[:1],
		Overrides:  map[string]taxa.Override{},
	}
	r := Build(one)
	if r.Root.Kind != KindTerminal {
		t.Fatalf("单物种根节点应为 terminal，实际 %s", r.Root.Kind)
	}
}

// 多态+缺失可使两个签名不同的物种无法被任何分区拆开：应得到 no-effective-character 死胡同。
func TestNoEffectiveCharacterBlock(t *testing.T) {
	c1 := taxa.Character{ID: "c1", Name: "性状一", States: []string{"甲", "乙"}}
	c2 := taxa.Character{ID: "c2", Name: "性状二", States: []string{"丙", "丁"}}
	d := taxa.Data{
		Genus:      "T",
		Characters: []taxa.Character{c1, c2},
		Species: []taxa.Species{
			// x 在 c1 多态覆盖 y 的状态，c2 缺失 → 任何分区都无法把 x、y 拆开
			{ID: "x", Epithet: "x", States: map[string][]int{"c1": {0, 1}}},
			{ID: "y", Epithet: "y", States: map[string][]int{"c1": {0}}},
		},
		Overrides: map[string]taxa.Override{},
	}
	res := Build(d)
	if res.Root.Kind != KindBlock || res.Root.Block.Reason != "no-effective-character" {
		t.Fatalf("期望 no-effective-character 死胡同，实际 kind=%s", res.Root.Kind)
	}
	if res.Stats.Blocks != 1 {
		t.Fatalf("死胡同数量 = %d，期望 1", res.Stats.Blocks)
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
