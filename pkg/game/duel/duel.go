package duel

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
)

const MaxDuelItems = 5

type Side struct {
	CharName string `json:"char_name"`
	Gold     int32  `json:"gold"`
	Victory  bool   `json:"victory"`
}

type Info struct {
	Owner     Side              `json:"owner"`
	Duel      Side              `json:"duel"`
	Items     []*item.TUserItem `json:"items"`
	Finish    bool              `json:"finish"`
	StartTime time.Time         `json:"start_time"`
}

func (i *Info) Has(charName string) bool {
	return i.Owner.CharName == charName || i.Duel.CharName == charName
}

type Engine struct {
	mu    sync.RWMutex
	infos []*Info
	dir   string
	now   func() time.Time
}

var DefaultEngine *Engine

func init() {
	DefaultEngine = NewEngine("Duel_DuelOff")
}

func NewEngine(dir string) *Engine {
	if dir == "" {
		dir = "Duel_DuelOff"
	}
	return &Engine{dir: dir, now: time.Now}
}

func (e *Engine) Find(name1, name2 string) *Info {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, info := range e.infos {
		if info.Finish {
			continue
		}
		if info.Owner.CharName == name1 && info.Duel.CharName == name2 {
			return info
		}
		if info.Owner.CharName == name2 && info.Duel.CharName == name1 {
			return info
		}
	}
	return nil
}

// FindAny 返回两名角色之间的决斗记录，包含已结束的记录。
func (e *Engine) FindAny(name1, name2 string) *Info {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, info := range e.infos {
		if info.Owner.CharName == name1 && info.Duel.CharName == name2 {
			return info
		}
		if info.Owner.CharName == name2 && info.Duel.CharName == name1 {
			return info
		}
	}
	return nil
}

func (e *Engine) Add(owner, rival string, ownerGold, rivalGold int32) bool {
	if owner == "" || rival == "" || owner == rival {
		return false
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	for _, info := range e.infos {
		if info.Finish {
			continue
		}
		if (info.Owner.CharName == owner && info.Duel.CharName == rival) ||
			(info.Owner.CharName == rival && info.Duel.CharName == owner) {
			return false
		}
	}

	e.infos = append(e.infos, &Info{
		Owner:     Side{CharName: owner, Gold: ownerGold, Victory: true},
		Duel:      Side{CharName: rival, Gold: rivalGold, Victory: true},
		Items:     make([]*item.TUserItem, 0, MaxDuelItems*2),
		StartTime: e.now(),
	})
	return true
}

func (e *Engine) AddItem(owner, rival string, userItem *item.TUserItem) bool {
	if userItem == nil {
		return false
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	for _, info := range e.infos {
		if info.Finish {
			continue
		}
		if info.Owner.CharName == owner && info.Duel.CharName == rival {
			info.Items = append(info.Items, userItem)
			return true
		}
	}
	return false
}

// Defeat 标记一场决斗结束，并记录胜者。
func (e *Engine) Defeat(loser, winner string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, info := range e.infos {
		if info.Finish {
			continue
		}
		if info.Owner.CharName == loser && info.Duel.CharName == winner {
			info.Finish = true
			info.Owner.Victory = false
			info.Duel.Victory = true
			return true
		}
		if info.Owner.CharName == winner && info.Duel.CharName == loser {
			info.Finish = true
			info.Owner.Victory = true
			info.Duel.Victory = false
			return true
		}
	}
	return false
}

// Settle 由胜者领取全部押金与物品。
func (e *Engine) Settle(winner string) ([]*item.TUserItem, int32, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	for i, info := range e.infos {
		if !info.Finish {
			continue
		}

		win := false
		switch {
		case info.Owner.CharName == winner && info.Owner.Victory && !info.Duel.Victory:
			win = true
		case info.Duel.CharName == winner && info.Duel.Victory && !info.Owner.Victory:
			win = true
		}
		if !win {
			continue
		}

		gold := info.Owner.Gold + info.Duel.Gold
		items := make([]*item.TUserItem, len(info.Items))
		copy(items, info.Items)

		e.infos = append(e.infos[:i], e.infos[i+1:]...)
		return items, gold, true
	}

	return nil, 0, false
}

func (e *Engine) Count() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.infos)
}

type persistData struct {
	Infos []*Info `json:"infos"`
}

func (e *Engine) filePath() string {
	return filepath.Join(e.dir, "Duel.json")
}

func (e *Engine) Save() error {
	e.mu.RLock()
	data := persistData{Infos: append([]*Info(nil), e.infos...)}
	path := e.filePath()
	e.mu.RUnlock()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("duel: create dir: %w", err)
	}

	buf, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("duel: marshal: %w", err)
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return fmt.Errorf("duel: write: %w", err)
	}
	return nil
}

func (e *Engine) Load() error {
	path := e.filePath()
	buf, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("duel: read: %w", err)
	}

	var data persistData
	if err := json.Unmarshal(buf, &data); err != nil {
		return fmt.Errorf("duel: unmarshal: %w", err)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	e.infos = data.Infos
	if e.infos == nil {
		e.infos = make([]*Info, 0)
	}
	return nil
}
