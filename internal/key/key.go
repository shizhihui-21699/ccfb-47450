// Package key 负责二歧式检索表的自动构造。
//
// 构造策略为贪心：在每个节点枚举所有性状的所有非空二分方式，选择使
// max(左支物种数, 右支物种数) 最小的分区，从而让检索表整体尽量浅
// （最优决策树是 NP-hard 问题，这里给出稳定的贪心近似）。
// 并列时依次以"重复出现物种更少、性状录入顺序更靠前"裁决。
//
// 缺失性状的物种以及多态且状态跨越分区两侧的物种，会同时进入两支，
// 并记录在节点的 Duplicated 中。
package key

import (
	"fmt"
	"sort"
	"strings"

	"keygen/internal/taxa"
)

type Kind string

const (
	KindCouplet  Kind = "couplet"     // 一对分岐
	KindTerminal Kind = "terminal"    // 检索终点：唯一物种
	KindBlock    Kind = "block"       // 死胡同：剩余物种无法继续区分
)

// Node 是检索表树的节点。
type Node struct {
	Path string `json:"path"`
	Kind Kind   `json:"kind"`

	// 节点包含的全部物种（重复出现的物种只列一次）
	SpeciesIDs []string `json:"speciesIds"`

	// couplet 字段
	CharacterID   string   `json:"characterId,omitempty"`
	CharacterName string   `json:"characterName,omitempty"`
	StatesA       []int    `json:"statesA,omitempty"`
	StatesB       []int    `json:"statesB,omitempty"`
	StateNamesA   []string `json:"stateNamesA,omitempty"`
	StateNamesB   []string `json:"stateNamesB,omitempty"`
	// Duplicated 为同时落入两支的物种（性状缺失或多态跨界）
	Duplicated []string `json:"duplicated,omitempty"`
	Manual     bool     `json:"manual,omitempty"`
	// OverrideInvalid 非空表示该节点的手工调整已失效（原因），系统已回退自动选择
	OverrideInvalid string `json:"overrideInvalid,omitempty"`
	A               *Node  `json:"a,omitempty"`
	B               *Node  `json:"b,omitempty"`

	// 经典定距检索表编号（preorder）
	CoupletNo int `json:"coupletNo,omitempty"`
	GotoA     int `json:"gotoA,omitempty"` // 0 表示 A 支直达终点
	GotoB     int `json:"gotoB,omitempty"`

	// block / terminal 字段
	Block *BlockInfo `json:"block,omitempty"`
}

// BlockInfo 描述无法继续区分的死胡同。
type BlockInfo struct {
	Reason     string   `json:"reason"` // single | indistinguishable
	SpeciesIDs []string `json:"speciesIds"`
}

type Stats struct {
	Height   int            `json:"height"`   // 最大分岐层数
	Couplets int            `json:"couplets"` // 分岐对总数
	Blocks   int            `json:"blocks"`
	BlockGroups []BlockGroup `json:"blocksDetail"`
}

type BlockGroup struct {
	Path       string   `json:"path"`
	SpeciesIDs []string `json:"speciesIds"`
	Reason     string   `json:"reason"`
}

type Result struct {
	Genus string  `json:"genus"`
	Root  *Node   `json:"root"`
	Stats Stats   `json:"stats"`
}

// Option 是某一节点可供手工选择的分区方案。
type Option struct {
	CharacterID   string   `json:"characterId"`
	CharacterName string   `json:"characterName"`
	StatesA       []int    `json:"statesA"`
	StatesB       []int    `json:"statesB"`
	StateNamesA   []string `json:"stateNamesA"`
	StateNamesB   []string `json:"stateNamesB"`
	SizeA         int      `json:"sizeA"`
	SizeB         int      `json:"sizeB"`
	DupCount      int      `json:"dupCount"`
	Score         int      `json:"score"` // max(SizeA, SizeB)
	Current       bool     `json:"current"`
	Manual        bool     `json:"manual"`
}

type builder struct {
	data      taxa.Data
	charIndex map[string]taxa.Character
	sigOf     map[string]string // speciesID -> 完整性状签名
}

// Build 依据当前数据与手工调整生成完整检索表。
func Build(data taxa.Data) *Result {
	b := &builder{
		data:      data,
		charIndex: map[string]taxa.Character{},
		sigOf:     map[string]string{},
	}
	for _, c := range data.Characters {
		b.charIndex[c.ID] = c
	}
	ids := make([]string, 0, len(data.Species))
	for _, sp := range data.Species {
		ids = append(ids, sp.ID)
		b.sigOf[sp.ID] = signature(sp, data.Characters)
	}

	root := b.build(ids, "")
	st := Stats{}
	collectStats(root, &st)
	assignNumbers(root, &numbering{next: 1})
	return &Result{Genus: data.Genus, Root: root, Stats: st}
}

// Options 枚举指定物种集合上全部有效分区，按贪心评分排序，
// 并标记当前生效的方案（手工或自动）。
func Options(data taxa.Data, members []string, current *Node) []Option {
	b := &builder{data: data, charIndex: map[string]taxa.Character{}}
	for _, c := range data.Characters {
		b.charIndex[c.ID] = c
	}
	var out []Option
	charOrder := map[string]int{}
	for idx, c := range data.Characters {
		charOrder[c.ID] = idx
	}
	for _, c := range data.Characters {
		for _, part := range enumeratePartitions(len(c.States)) {
			mem := b.assign(c, members, part.maskA)
			if len(mem.a) == 0 || len(mem.b) == 0 ||
				!isStrictSubset(mem.a, members) || !isStrictSubset(mem.b, members) {
				continue
			}
			opt := Option{
				CharacterID:   c.ID,
				CharacterName: c.Name,
				StatesA:       append([]int(nil), part.statesA...),
				StatesB:       append([]int(nil), part.statesB...),
				StateNamesA:   names(c, part.statesA),
				StateNamesB:   names(c, part.statesB),
				SizeA:         len(mem.a),
				SizeB:         len(mem.b),
				DupCount:      len(mem.dup),
				Score:         max(len(mem.a), len(mem.b)),
			}
			if current != nil && current.Kind == KindCouplet && current.CharacterID == c.ID {
				eq := equalIntSet(current.StatesA, opt.StatesA)
				opt.Current = eq
				opt.Manual = eq && current.Manual
			}
			out = append(out, opt)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score < out[j].Score
		}
		if out[i].DupCount != out[j].DupCount {
			return out[i].DupCount < out[j].DupCount
		}
		if ci, cj := charOrder[out[i].CharacterID], charOrder[out[j].CharacterID]; ci != cj {
			return ci < cj
		}
		return lessIntSet(out[i].StatesA, out[j].StatesA)
	})
	return out
}

// FindNode 按 path 查找节点。
func FindNode(n *Node, path string) *Node {
	if n == nil {
		return nil
	}
	if n.Path == path {
		return n
	}
	if got := FindNode(n.A, path); got != nil {
		return got
	}
	return FindNode(n.B, path)
}

// ---------- 构造 ----------

func (b *builder) build(members []string, path string) *Node {
	node := &Node{Path: path, SpeciesIDs: append([]string(nil), members...)}

	if len(members) == 1 {
		node.Kind = KindTerminal
		return node
	}

	// 按完整性状签名分组：同签名意味着任何性状都无法区分
	groups := map[string][]string{}
	for _, id := range members {
		groups[b.sigOf[id]] = append(groups[b.sigOf[id]], id)
	}
	if len(groups) == 1 {
		node.Kind = KindBlock
		node.Block = &BlockInfo{Reason: "indistinguishable", SpeciesIDs: append([]string(nil), members...)}
		return node
	}

	choice, invalid := b.choosePartition(members, path)
	if choice == nil {
		// 存在不同签名但没有任何能严格缩小集合的分区
		// （缺失/多态导致所有物种在每个性状的分区中都同时落入两支）。
		node.Kind = KindBlock
		node.Block = &BlockInfo{Reason: "no-effective-character", SpeciesIDs: append([]string(nil), members...)}
		return node
	}
	if invalid != "" {
		node.OverrideInvalid = invalid
	}

	c := b.charIndex[choice.charID]
	node.Kind = KindCouplet
	node.CharacterID = c.ID
	node.CharacterName = c.Name
	node.StatesA = append([]int(nil), choice.statesA...)
	node.StatesB = append([]int(nil), choice.statesB...)
	node.StateNamesA = names(c, choice.statesA)
	node.StateNamesB = names(c, choice.statesB)
	node.Duplicated = choice.dup
	node.Manual = choice.manual

	node.A = b.build(choice.a, joinPath(path, "a"))
	node.B = b.build(choice.b, joinPath(path, "b"))
	return node
}

type partition struct {
	maskA   uint32
	statesA []int
	statesB []int
}

type assignment struct {
	a, b, dup []string
}

type choice struct {
	charID  string
	maskA   uint32
	statesA []int
	statesB []int
	a, b    []string
	dup     []string
	manual  bool
}

// choosePartition 先尝试应用该节点的手工调整；失效则回退贪心自动选择。
func (b *builder) choosePartition(members []string, path string) (*choice, string) {
	if ov, ok := b.data.Overrides[path]; ok {
		if c, ok := b.charIndex[ov.CharacterID]; ok {
			var mask uint32
			for _, st := range ov.StatesA {
				mask |= 1 << st
			}
			as := b.assign(c, members, mask)
			if len(as.a) > 0 && len(as.b) > 0 &&
				isStrictSubset(as.a, members) && isStrictSubset(as.b, members) {
				stA, stB := maskToStates(mask, len(c.States))
				return &choice{
					charID: c.ID, maskA: mask, statesA: stA, statesB: stB,
					a: as.a, b: as.b, dup: as.dup, manual: true,
				}, ""
			}
			return b.greedy(members), fmt.Sprintf("手工调整（%s 的分区）在当前数据下会产生空支或无法缩小候选集合，已自动重选", c.Name)
		}
		return b.greedy(members), "手工调整引用的性状已被删除，已自动重选"
	}
	return b.greedy(members), ""
}

// greedy 枚举全部性状 × 全部分区，取最浅方案。
func (b *builder) greedy(members []string) *choice {
	var best *choice
	bestDup := 1 << 30
	bestCharIdx := 1 << 30
	for ci, c := range b.data.Characters {
		for _, part := range enumeratePartitions(len(c.States)) {
			as := b.assign(c, members, part.maskA)
			if len(as.a) == 0 || len(as.b) == 0 || !isStrictSubset(as.a, members) || !isStrictSubset(as.b, members) {
				continue
			}
			score := max(len(as.a), len(as.b))
			dup := len(as.dup)
			better := best == nil ||
				score < max(len(best.a), len(best.b)) ||
				(score == max(len(best.a), len(best.b)) && (dup < bestDup ||
					(dup == bestDup && ci < bestCharIdx)))
			if better {
				best = &choice{
					charID: c.ID, maskA: part.maskA,
					statesA: part.statesA, statesB: part.statesB,
					a: as.a, b: as.b, dup: as.dup,
				}
				bestDup = dup
				bestCharIdx = ci
			}
		}
	}
	return best
}

// assign 按分区把成员物种分到两支；缺失/跨界物种同时进两支。
func (b *builder) assign(c taxa.Character, members []string, maskA uint32) assignment {
	var as assignment
	obsOf := map[string][]int{}
	for _, sp := range b.data.Species {
		obsOf[sp.ID] = sp.States[c.ID]
	}
	for _, id := range members {
		obs := obsOf[id]
		if len(obs) == 0 {
			// 性状缺失：两支都出现
			as.a = append(as.a, id)
			as.b = append(as.b, id)
			as.dup = append(as.dup, id)
			continue
		}
		inA, inB := false, false
		for _, st := range obs {
			if maskA&(1<<st) != 0 {
				inA = true
			} else {
				inB = true
			}
		}
		if inA {
			as.a = append(as.a, id)
		}
		if inB {
			as.b = append(as.b, id)
		}
		if inA && inB {
			as.dup = append(as.dup, id)
		}
	}
	sort.Strings(as.a)
	sort.Strings(as.b)
	sort.Strings(as.dup)
	return as
}

// enumeratePartitions 枚举 n 个状态的全部非空二分（A 含第 0 位以去重）。
func enumeratePartitions(n int) []partition {
	var out []partition
	total := uint32(1) << n
	for mask := uint32(1); mask < total-1; mask++ {
		if mask&1 == 0 {
			continue // 约定状态 0 在 A 支，跳过互补重复
		}
		stA, stB := maskToStates(mask, n)
		out = append(out, partition{maskA: mask, statesA: stA, statesB: stB})
	}
	return out
}

func maskToStates(mask uint32, n int) (a, b []int) {
	for i := 0; i < n; i++ {
		if mask&(1<<i) != 0 {
			a = append(a, i)
		} else {
			b = append(b, i)
		}
	}
	return a, b
}

// ---------- 签名 / 统计 / 编号 ----------

// signature 生成物种对全部性状的稳定签名；签名相同即无法相互区分。
func signature(sp taxa.Species, chars []taxa.Character) string {
	var sb strings.Builder
	for _, c := range chars {
		obs := append([]int(nil), sp.States[c.ID]...)
		sort.Ints(obs)
		fmt.Fprintf(&sb, "%s=%v;", c.ID, obs)
	}
	return sb.String()
}

func collectStats(n *Node, st *Stats) {
	if n == nil {
		return
	}
	switch n.Kind {
	case KindCouplet:
		st.Couplets++
		collectStats(n.A, st)
		collectStats(n.B, st)
	case KindBlock:
		st.Blocks++
		st.BlockGroups = append(st.BlockGroups, BlockGroup{
			Path: n.Path, SpeciesIDs: append([]string(nil), n.Block.SpeciesIDs...), Reason: n.Block.Reason,
		})
	}
	st.Height = treeHeight(n)
}

// treeHeight 返回分岐层数（终点节点高度为 0）。
func treeHeight(n *Node) int {
	if n == nil || n.Kind != KindCouplet {
		return 0
	}
	return 1 + max(treeHeight(n.A), treeHeight(n.B))
}

type numbering struct{ next int }

// assignNumbers 按先序为分岐对编号：A 支接下一号，B 支接 A 子树之后。
func assignNumbers(n *Node, num *numbering) {
	if n == nil || n.Kind != KindCouplet {
		return
	}
	no := num.next
	num.next++
	n.CoupletNo = no
	assignNumbers(n.A, num)
	if n.A != nil && n.A.Kind == KindCouplet {
		n.GotoA = n.A.CoupletNo
	}
	assignNumbers(n.B, num)
	if n.B != nil && n.B.Kind == KindCouplet {
		n.GotoB = n.B.CoupletNo
	}
}

// ---------- 小工具 ----------

func names(c taxa.Character, idxs []int) []string {
	out := make([]string, len(idxs))
	for i, v := range idxs {
		out[i] = c.States[v]
	}
	return out
}

func joinPath(path, branch string) string {
	if path == "" {
		return branch
	}
	return path + "/" + branch
}

func equalIntSet(x, y []int) bool {
	if len(x) != len(y) {
		return false
	}
	seen := map[int]bool{}
	for _, v := range x {
		seen[v] = true
	}
	for _, v := range y {
		if !seen[v] {
			return false
		}
	}
	return true
}

// isStrictSubset 判断 sub 是否为 parent 的真子集（元素更少且全部包含于 parent）。
// 两支都为真子集才能保证递归严格收敛。
func isStrictSubset(sub, parent []string) bool {
	if len(sub) >= len(parent) {
		return false
	}
	set := make(map[string]bool, len(parent))
	for _, id := range parent {
		set[id] = true
	}
	for _, id := range sub {
		if !set[id] {
			return false
		}
	}
	return true
}

func lessIntSet(x, y []int) bool {
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}
