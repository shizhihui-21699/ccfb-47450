package taxa

import "testing"

func TestSeedAndReload(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/data.json"
	s := NewStore(path)
	if err := s.Load(); err != nil {
		t.Fatal(err)
	}
	d := s.Snapshot()
	if len(d.Species) != 14 || len(d.Characters) != 10 {
		t.Fatalf("示例数据规模不符: %d 种 %d 性状", len(d.Species), len(d.Characters))
	}

	// 重新加载应得到相同数据
	s2 := NewStore(path)
	if err := s2.Load(); err != nil {
		t.Fatal(err)
	}
	if len(s2.Snapshot().Species) != 14 {
		t.Fatal("重新加载后物种数不符")
	}
}

func TestAddSpeciesValidation(t *testing.T) {
	s := NewStore(t.TempDir() + "/d.json")
	if err := s.Load(); err != nil {
		t.Fatal(err)
	}
	// 越界状态下标
	_, err := s.AddSpecies(Species{Epithet: "bad", States: map[string][]int{"c1": {99}}})
	if err == nil {
		t.Fatal("越界状态下标应被拒绝")
	}
	// 引用不存在的性状
	_, err = s.AddSpecies(Species{Epithet: "bad2", States: map[string][]int{"nope": {0}}})
	if err == nil {
		t.Fatal("不存在的性状应被拒绝")
	}
	// 合法：全缺失物种
	sp, err := s.AddSpecies(Species{Epithet: "mysteria", States: map[string][]int{}})
	if err != nil {
		t.Fatalf("全缺失物种应被接受: %v", err)
	}
	if sp.ID == "" {
		t.Fatal("新物种应获得 ID")
	}
}

func TestCharacterRequiresTwoStates(t *testing.T) {
	s := NewStore(t.TempDir() + "/d.json")
	_ = s.Load()
	if _, err := s.AddCharacter(Character{Name: "单态", States: []string{"只有一个"}}); err == nil {
		t.Fatal("单状态性状应被拒绝")
	}
	c, err := s.AddCharacter(Character{Name: "新性状", States: []string{"x", "y"}})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == "" {
		t.Fatal("新性状应获得 ID")
	}
}

func TestOverrideLifecycle(t *testing.T) {
	s := NewStore(t.TempDir() + "/d.json")
	_ = s.Load()
	if err := s.SetOverride("", Override{CharacterID: "c1", StatesA: []int{0}}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteOverride(""); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteOverride(""); err == nil {
		t.Fatal("重复删除应报错")
	}
	// 非法分区：A 为空 / A 包含全部状态
	if err := s.SetOverride("a", Override{CharacterID: "c1", StatesA: nil}); err == nil {
		t.Fatal("空 A 支应被拒绝")
	}
	if err := s.SetOverride("a", Override{CharacterID: "c10", StatesA: []int{0, 1}}); err == nil {
		t.Fatal("A 支包含全部状态应被拒绝")
	}
}

func TestDeleteSpecies(t *testing.T) {
	s := NewStore(t.TempDir() + "/d.json")
	_ = s.Load()
	if err := s.DeleteSpecies("s1"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSpecies("s1"); err == nil {
		t.Fatal("重复删除应报错")
	}
	if len(s.Snapshot().Species) != 13 {
		t.Fatal("删除后物种数应为 13")
	}
}
