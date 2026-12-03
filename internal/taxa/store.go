package taxa

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Store 持久化 Data，所有读写均加锁，可安全并发访问。
type Store struct {
	mu   sync.RWMutex
	path string
	data Data
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

// Load 从磁盘读取数据；文件不存在时写入内置的拟金叶树属示例数据。
func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		s.data = SeedData()
		return s.persistLocked()
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		return fmt.Errorf("解析数据文件 %s 失败: %w", s.path, err)
	}
	if s.data.Overrides == nil {
		s.data.Overrides = map[string]Override{}
	}
	return s.validateLocked()
}

func (s *Store) Snapshot() Data {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneData(s.data)
}

func (s *Store) Genus() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Genus
}

// AddCharacter 新增性状（至少两个状态）。
func (s *Store) AddCharacter(c Character) (Character, error) {
	if strings.TrimSpace(c.Name) == "" {
		return Character{}, errors.New("性状名称不能为空")
	}
	if len(c.States) < 2 {
		return Character{}, errors.New("每个性状至少需要两个状态")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c.ID = s.uniqueIDLocked("c", existingCharIDs(s.data.Characters))
	s.data.Characters = append(s.data.Characters, c)
	return c, s.persistLocked()
}

// AddSpecies 新增物种并校验状态引用。
func (s *Store) AddSpecies(sp Species) (Species, error) {
	if strings.TrimSpace(sp.Epithet) == "" {
		return Species{}, errors.New("学名（种加词）不能为空")
	}
	if sp.States == nil {
		sp.States = map[string][]int{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := validateSpeciesLocked(s.data.Characters, sp); err != nil {
		return Species{}, err
	}
	sp.ID = s.uniqueIDLocked("s", existingSpeciesIDs(s.data.Species))
	s.data.Species = append(s.data.Species, sp)
	return sp, s.persistLocked()
}

// UpdateSpecies 整体替换一个物种。
func (s *Store) UpdateSpecies(id string, sp Species) error {
	if strings.TrimSpace(sp.Epithet) == "" {
		return errors.New("学名（种加词）不能为空")
	}
	if sp.States == nil {
		sp.States = map[string][]int{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := validateSpeciesLocked(s.data.Characters, sp); err != nil {
		return err
	}
	for i := range s.data.Species {
		if s.data.Species[i].ID == id {
			sp.ID = id
			s.data.Species[i] = sp
			return s.persistLocked()
		}
	}
	return fmt.Errorf("物种 %s 不存在", id)
}

func (s *Store) DeleteSpecies(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, sp := range s.data.Species {
		if sp.ID == id {
			s.data.Species = append(s.data.Species[:i], s.data.Species[i+1:]...)
			return s.persistLocked()
		}
	}
	return fmt.Errorf("物种 %s 不存在", id)
}

// SetOverride 在 path 节点强制使用指定分区；path 为空表示根节点。
func (s *Store) SetOverride(path string, o Override) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var found bool
	for _, c := range s.data.Characters {
		if c.ID == o.CharacterID {
			found = true
			seen := map[int]bool{}
			for _, st := range o.StatesA {
				if st < 0 || st >= len(c.States) {
					return fmt.Errorf("性状 %s 不存在状态下标 %d", c.Name, st)
				}
				if seen[st] {
					return errors.New("StatesA 中存在重复状态")
				}
				seen[st] = true
			}
			if len(o.StatesA) == 0 || len(o.StatesA) == len(c.States) {
				return errors.New("分区必须把状态划分为非空的两支")
			}
			break
		}
	}
	if !found {
		return fmt.Errorf("性状 %s 不存在", o.CharacterID)
	}
	s.data.Overrides[path] = o
	return s.persistLocked()
}

func (s *Store) DeleteOverride(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data.Overrides[path]; !ok {
		return fmt.Errorf("该节点没有手工调整")
	}
	delete(s.data.Overrides, path)
	return s.persistLocked()
}

// ---------- 内部工具 ----------

func (s *Store) persistLocked() error {
	if err := s.validateLocked(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(s.path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) validateLocked() error {
	chars := map[string]int{}
	for _, c := range s.data.Characters {
		if c.ID == "" || strings.TrimSpace(c.Name) == "" {
			return errors.New("存在无 ID 或无名称的性状")
		}
		if len(c.States) < 2 {
			return fmt.Errorf("性状 %s 至少需要两个状态", c.Name)
		}
		chars[c.ID] = len(c.States)
	}
	for _, sp := range s.data.Species {
		if err := validateSpeciesLocked(s.data.Characters, sp); err != nil {
			return err
		}
	}
	for path, o := range s.data.Overrides {
		n, ok := chars[o.CharacterID]
		if !ok {
			return fmt.Errorf("手工调整节点 %s 引用了已删除的性状", path)
		}
		if len(o.StatesA) == 0 || len(o.StatesA) >= n {
			return fmt.Errorf("手工调整节点 %s 的分区不是非空二分", path)
		}
	}
	return nil
}

func validateSpeciesLocked(chars []Character, sp Species) error {
	for _, c := range chars {
		obs, ok := sp.States[c.ID]
		if !ok {
			continue
		}
		seen := map[int]bool{}
		for _, st := range obs {
			if st < 0 || st >= len(c.States) {
				return fmt.Errorf("物种 %s 的性状 %s 引用了不存在的状态下标 %d", sp.Epithet, c.Name, st)
			}
			if seen[st] {
				return fmt.Errorf("物种 %s 的性状 %s 有重复状态", sp.Epithet, c.Name)
			}
			seen[st] = true
		}
	}
	for cid := range sp.States {
		if !charExists(chars, cid) {
			return fmt.Errorf("物种 %s 引用了已删除的性状 %s", sp.Epithet, cid)
		}
	}
	return nil
}

func charExists(chars []Character, id string) bool {
	for _, c := range chars {
		if c.ID == id {
			return true
		}
	}
	return false
}

func (s *Store) uniqueIDLocked(prefix string, taken map[string]bool) string {
	for i := 1; ; i++ {
		id := fmt.Sprintf("%s%d", prefix, i)
		if !taken[id] {
			return id
		}
	}
}

func existingCharIDs(cs []Character) map[string]bool {
	m := map[string]bool{}
	for _, c := range cs {
		m[c.ID] = true
	}
	return m
}

func existingSpeciesIDs(ss []Species) map[string]bool {
	m := map[string]bool{}
	for _, sp := range ss {
		m[sp.ID] = true
	}
	return m
}

func cloneData(d Data) Data {
	out := Data{Genus: d.Genus}
	out.Characters = make([]Character, len(d.Characters))
	for i, c := range d.Characters {
		out.Characters[i] = Character{ID: c.ID, Name: c.Name, States: append([]string(nil), c.States...)}
	}
	out.Species = make([]Species, len(d.Species))
	for i, sp := range d.Species {
		cp := Species{ID: sp.ID, Epithet: sp.Epithet, ChineseName: sp.ChineseName, States: map[string][]int{}}
		for k, v := range sp.States {
			cp.States[k] = append([]int(nil), v...)
		}
		out.Species[i] = cp
	}
	if len(d.Overrides) > 0 {
		out.Overrides = make(map[string]Override, len(d.Overrides))
		for k, v := range d.Overrides {
			out.Overrides[k] = Override{CharacterID: v.CharacterID, StatesA: append([]int(nil), v.StatesA...)}
		}
	}
	return out
}

// SortedCharacterIDs 返回性状 ID 的稳定顺序（数据录入顺序）。
func SortedCharacterIDs(chars []Character) []string {
	ids := make([]string, len(chars))
	for i, c := range chars {
		ids[i] = c.ID
	}
	sort.Strings(ids)
	return ids
}
