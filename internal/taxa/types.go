package taxa

// Character 是一个形态性状。States 为该性状的全部离散状态，
// 物种通过状态在 States 中的下标引用状态。
type Character struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	States []string `json:"states"`
}

// Species 是一个物种。States 的键为性状 ID，值为观测到的状态下标列表：
//   - 空列表或键缺失：该性状数据缺失，检索表中此物种在该性状的两支都出现；
//   - 多个状态：多态物种，若状态跨越某次分区的两侧，同样在两支都出现。
type Species struct {
	ID          string           `json:"id"`
	Epithet     string           `json:"epithet"`
	ChineseName string           `json:"chineseName"`
	States      map[string][]int `json:"states"`
}

// Override 是学者对某一步（以节点 path 定位）手工指定的分区：
// StatesA 中的状态归 A 支，其余状态归 B 支。子树仍由算法自动生成。
type Override struct {
	CharacterID string `json:"characterId"`
	StatesA     []int  `json:"statesA"`
}

// Data 是持久化到 JSON 文件的全部数据。
type Data struct {
	Genus      string              `json:"genus"`
	Characters []Character         `json:"characters"`
	Species    []Species           `json:"species"`
	Overrides  map[string]Override `json:"overrides"`
}
