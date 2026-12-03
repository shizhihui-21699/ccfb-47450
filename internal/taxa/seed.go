package taxa

// SeedData 构造内置示例属：拟金叶树属 Chrysophyllopsis（教学演示用虚构属）。
// 14 个种、10 个性状，其中：
//   - s1 aurea 与 s13 chrysantha 全部性状完全相同（演示"无法区分"提示）；
//   - s5 serrata 与 s12 nana 全部性状完全相同；
//   - s10 tomentosa 的托叶数据缺失；s14 incerta 两个性状缺失、两个性状多态；
//   - s6 lanceolata、s8 penduliflora 等也包含多态性状。
func SeedData() Data {
	chars := []Character{
		{ID: "c1", Name: "生活型", States: []string{"乔木", "灌木", "草本"}},
		{ID: "c2", Name: "叶序", States: []string{"互生", "对生", "轮生"}},
		{ID: "c3", Name: "叶形", States: []string{"卵形", "披针形", "椭圆形", "倒卵形"}},
		{ID: "c4", Name: "叶缘", States: []string{"全缘", "锯齿", "波状"}},
		{ID: "c5", Name: "叶背毛被", States: []string{"无毛", "短柔毛", "绒毛", "星状毛"}},
		{ID: "c6", Name: "花序类型", States: []string{"总状", "伞形", "聚伞", "单花", "穗状"}},
		{ID: "c7", Name: "花色", States: []string{"黄色", "白色", "红色", "紫色"}},
		{ID: "c8", Name: "果实类型", States: []string{"核果", "蒴果", "浆果", "翅果"}},
		{ID: "c9", Name: "花冠对称性", States: []string{"辐射对称", "两侧对称"}},
		{ID: "c10", Name: "托叶", States: []string{"存在", "缺如"}},
	}

	sp := func(id, epi, zh string, st map[string][]int) Species {
		if st == nil {
			st = map[string][]int{}
		}
		return Species{ID: id, Epithet: epi, ChineseName: zh, States: st}
	}

	species := []Species{
		sp("s1", "aurea", "金黄拟金叶树", map[string][]int{
			"c1": {0}, "c2": {0}, "c3": {0}, "c4": {0}, "c5": {1},
			"c6": {0}, "c7": {0}, "c8": {0}, "c9": {0}, "c10": {0},
		}),
		sp("s2", "arborea", "乔木拟金叶树", map[string][]int{
			"c1": {0}, "c2": {0}, "c3": {2}, "c4": {0}, "c5": {0},
			"c6": {2}, "c7": {1}, "c8": {2}, "c9": {0}, "c10": {0},
		}),
		sp("s3", "fruticosa", "灌木拟金叶树", map[string][]int{
			"c1": {1}, "c2": {1}, "c3": {0}, "c4": {1}, "c5": {2},
			"c6": {1}, "c7": {0}, "c8": {1}, "c9": {0}, "c10": {1},
		}),
		sp("s4", "humilis", "矮生拟金叶树", map[string][]int{
			"c1": {2}, "c2": {1}, "c3": {3}, "c4": {0}, "c5": {0},
			"c6": {3}, "c7": {1}, "c8": {1}, "c9": {1}, "c10": {1},
		}),
		sp("s5", "serrata", "锯齿拟金叶树", map[string][]int{
			"c1": {1}, "c2": {0}, "c3": {1}, "c4": {1}, "c5": {1},
			"c6": {0}, "c7": {2}, "c8": {1}, "c9": {0}, "c10": {0},
		}),
		sp("s6", "lanceolata", "披针叶拟金叶树", map[string][]int{
			"c1": {1}, "c2": {0}, "c3": {1}, "c4": {0}, "c5": {0},
			"c6": {2}, "c7": {1, 0}, "c8": {0}, "c9": {0}, "c10": {0},
		}),
		sp("s7", "rotundifolia", "圆叶拟金叶树", map[string][]int{
			"c1": {2}, "c2": {2}, "c3": {2}, "c4": {2}, "c5": {3},
			"c6": {4}, "c7": {3}, "c8": {3}, "c9": {1}, "c10": {1},
		}),
		sp("s8", "penduliflora", "垂花拟金叶树", map[string][]int{
			"c1": {0}, "c2": {0}, "c3": {1}, "c4": {0}, "c5": {0},
			"c6": {0}, "c7": {2, 3}, "c8": {0}, "c9": {1}, "c10": {0},
		}),
		sp("s9", "alba", "白花拟金叶树", map[string][]int{
			"c1": {1}, "c2": {1}, "c3": {2}, "c4": {0}, "c5": {1},
			"c6": {1}, "c7": {1}, "c8": {2}, "c9": {0}, "c10": {1},
		}),
		sp("s10", "tomentosa", "绒毛拟金叶树", map[string][]int{
			"c1": {1}, "c2": {0}, "c3": {0}, "c4": {2}, "c5": {2},
			"c6": {4}, "c7": {0}, "c8": {1}, "c9": {0}, // c10 托叶数据缺失
		}),
		sp("s11", "stelligera", "星毛拟金叶树", map[string][]int{
			"c1": {2}, "c2": {2}, "c3": {3}, "c4": {1}, "c5": {3},
			"c6": {3}, "c7": {3}, "c8": {1}, "c9": {1}, "c10": {1},
		}),
		sp("s12", "nana", "小拟金叶树", map[string][]int{
			// 与 s5 serrata 全部性状相同
			"c1": {1}, "c2": {0}, "c3": {1}, "c4": {1}, "c5": {1},
			"c6": {0}, "c7": {2}, "c8": {1}, "c9": {0}, "c10": {0},
		}),
		sp("s13", "chrysantha", "金花拟金叶树", map[string][]int{
			// 与 s1 aurea 全部性状相同
			"c1": {0}, "c2": {0}, "c3": {0}, "c4": {0}, "c5": {1},
			"c6": {0}, "c7": {0}, "c8": {0}, "c9": {0}, "c10": {0},
		}),
		sp("s14", "incerta", "存疑拟金叶树", map[string][]int{
			// c1 生活型、c8 果实缺失；c3 叶形、c5 毛被为多态
			"c2": {0, 1}, "c3": {0, 2}, "c4": {0}, "c5": {0, 1},
			"c6": {2}, "c7": {1}, "c9": {0}, "c10": {0},
		}),
	}

	return Data{
		Genus:      "Chrysophyllopsis",
		Characters: chars,
		Species:    species,
		Overrides:  map[string]Override{},
	}
}
