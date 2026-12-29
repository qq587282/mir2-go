package market

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/protocol"
)

const (
	PageSize = 10

	ListTypeAll    = 0
	ListTypeDress  = 1
	ListTypeWeapon = 2
	ListTypeJewel  = 3
	ListTypeCharm  = 4
	ListTypeOther  = 5
	ListTypeMine   = 6
	ListTypeSold   = 7
	ListTypeSearch = 8
)

const (
	AddOK             = 0
	AddFailSystem     = -1
	AddFailDuration   = -2
	AddFailCountLimit = -3
	AddFailForbidden  = -4
)

type Config struct {
	TaxRate  int32
	MaxCount int
	DataDir  string
}

func DefaultConfig() Config {
	return Config{
		TaxRate:  10,
		MaxCount: 10,
		DataDir:  "Market_SellOff",
	}
}

type SellOffInfo struct {
	CharName     string          `json:"char_name"`
	SellDateTime time.Time       `json:"sell_date_time"`
	SellGold     int32           `json:"sell_gold"`
	UserItem     *item.TUserItem `json:"user_item"`
}

func (s *SellOffInfo) ItemName() string {
	if s == nil || s.UserItem == nil {
		return ""
	}
	if attr := item.GetItemByIndex(int(s.UserItem.Index)); attr != nil {
		return attr.Name
	}
	return s.UserItem.Name
}

func (s *SellOffInfo) IsExpired(now time.Time) bool {
	if s == nil || s.UserItem == nil {
		return true
	}
	if s.UserItem.AddValue[0] != 1 {
		return false
	}
	return protocol.GetDayCount(s.UserItem.MaxDate, protocol.DateTimeToDouble(now)) <= 0
}

type SellEngine struct {
	mu     sync.RWMutex
	all    []*SellOffInfo
	byChar map[string][]*SellOffInfo
	byItem map[string][]*SellOffInfo
	byType [6][]*SellOffInfo
	sold   map[string][]*SellOffInfo
	cfg    Config
	now    func() time.Time
}

var DefaultSellEngine *SellEngine

func init() {
	DefaultSellEngine = NewSellEngine(DefaultConfig())
}

// GetDefaultEngine 返回进程级的寄售引擎。
func GetDefaultEngine() *SellEngine {
	return DefaultSellEngine
}

func NewSellEngine(cfg Config) *SellEngine {
	if cfg.MaxCount <= 0 {
		cfg.MaxCount = 10
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "Market_SellOff"
	}
	return &SellEngine{
		byChar: make(map[string][]*SellOffInfo),
		byItem: make(map[string][]*SellOffInfo),
		sold:   make(map[string][]*SellOffInfo),
		cfg:    cfg,
		now:    time.Now,
	}
}

func (e *SellEngine) Config() Config {
	return e.cfg
}

func (e *SellEngine) SetTaxRate(rate int32) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg.TaxRate = rate
}

func (e *SellEngine) Count() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.all)
}

func (e *SellEngine) CharCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.byChar)
}

// Add 上架物品，返回 AddOK 或对应的失败码。
func (e *SellEngine) Add(charName string, userItem *item.TUserItem, sellGold int32) int32 {
	if charName == "" || userItem == nil || sellGold <= 0 {
		return AddFailSystem
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if len(e.byChar[charName]) >= e.cfg.MaxCount {
		return AddFailCountLimit
	}

	info := &SellOffInfo{
		CharName:     charName,
		SellDateTime: e.now(),
		SellGold:     sellGold,
		UserItem:     userItem,
	}

	e.all = append(e.all, info)
	e.byChar[charName] = append(e.byChar[charName], info)

	name := info.ItemName()
	e.byItem[name] = append(e.byItem[name], info)

	if cat := itemCategory(userItem); cat >= 1 && cat <= 5 {
		e.byType[cat] = append(e.byType[cat], info)
	}

	return AddOK
}

// Delete 下架物品，成功返回 true。
func (e *SellEngine) Delete(charName string, makeIndex int32) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	info := findByKey(e.byChar[charName], makeIndex)
	if info == nil {
		return false
	}

	e.removeLocked(info)
	return true
}

// Find 按序号与物品名查找寄售记录。
func (e *SellEngine) Find(makeIndex int32, itemName string) *SellOffInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, info := range e.all {
		if info.UserItem == nil || info.UserItem.MakeIndex != makeIndex {
			continue
		}
		if itemName == "" || equalFold(info.ItemName(), itemName) {
			return info
		}
	}
	return nil
}

// List 返回分页后的寄售记录，page 从 0 开始。
func (e *SellEngine) List(listType, page int) ([]*SellOffInfo, int) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var src []*SellOffInfo
	switch listType {
	case ListTypeAll:
		src = e.all
	case ListTypeDress, ListTypeWeapon, ListTypeJewel, ListTypeCharm, ListTypeOther:
		src = e.byType[listType]
	case ListTypeMine, ListTypeSold:
		src = nil
	default:
		src = nil
	}

	return pageOf(e.visibleLocked(src), page)
}

// ListByChar 返回指定角色的寄售记录。
func (e *SellEngine) ListByChar(charName string, page int) ([]*SellOffInfo, int) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	return pageOf(e.visibleLocked(e.byChar[charName]), page)
}

// ListBySold 返回指定角色已售出的记录（待取金币）。
func (e *SellEngine) ListBySold(charName string, page int) ([]*SellOffInfo, int) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	return pageOf(e.visibleLocked(e.sold[charName]), page)
}

// ListByItemName 返回指定物品名的寄售记录。
func (e *SellEngine) ListByItemName(itemName string, page int) ([]*SellOffInfo, int) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	return pageOf(e.visibleLocked(e.byItem[itemName]), page)
}

// MoveToSold 将寄售记录转移到已售列表，等待卖家取回金币。
func (e *SellEngine) MoveToSold(info *SellOffInfo) bool {
	if info == nil {
		return false
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	idx := -1
	for i, it := range e.byChar[info.CharName] {
		if it == info {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}

	e.removeLocked(info)
	e.sold[info.CharName] = append(e.sold[info.CharName], info)
	return true
}

// TakeGold 取回已售金币，返回扣除税金后的金额与税金。
func (e *SellEngine) TakeGold(charName string, makeIndex int32) (gold int32, tax int32, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	list := e.sold[charName]
	info := findByKey(list, makeIndex)
	if info == nil {
		return 0, 0, false
	}

	if e.cfg.TaxRate > 0 {
		tax = info.SellGold * e.cfg.TaxRate / 100
	}
	gold = info.SellGold - tax

	for i, it := range list {
		if it == info {
			e.sold[charName] = append(list[:i], list[i+1:]...)
			break
		}
	}
	if len(e.sold[charName]) == 0 {
		delete(e.sold, charName)
	}

	return gold, tax, true
}

// RemoveExpired 清理过期记录，返回清理条数。
func (e *SellEngine) RemoveExpired(now time.Time) int {
	e.mu.Lock()
	defer e.mu.Unlock()

	removed := 0
	for _, info := range e.all {
		if info.IsExpired(now) {
			e.removeLocked(info)
			removed++
		}
	}
	return removed
}

func (e *SellEngine) removeLocked(info *SellOffInfo) {
	e.all = removeInfo(e.all, info)
	e.byChar[info.CharName] = removeInfo(e.byChar[info.CharName], info)
	if len(e.byChar[info.CharName]) == 0 {
		delete(e.byChar, info.CharName)
	}

	name := info.ItemName()
	e.byItem[name] = removeInfo(e.byItem[name], info)
	if len(e.byItem[name]) == 0 {
		delete(e.byItem, name)
	}

	if cat := itemCategory(info.UserItem); cat >= 1 && cat <= 5 {
		e.byType[cat] = removeInfo(e.byType[cat], info)
	}
}

func (e *SellEngine) visibleLocked(src []*SellOffInfo) []*SellOffInfo {
	if len(src) == 0 {
		return nil
	}

	now := e.now()
	result := make([]*SellOffInfo, 0, len(src))
	for _, info := range src {
		if info.IsExpired(now) {
			continue
		}
		result = append(result, info)
	}
	return result
}

func itemCategory(userItem *item.TUserItem) int {
	if userItem == nil {
		return 0
	}

	attr := item.GetItemByIndex(int(userItem.Index))
	if attr == nil {
		return ListTypeOther
	}

	switch attr.ItemType {
	case item.ItemTypeWeapon:
		return ListTypeWeapon
	case item.ItemTypeArmor:
		return ListTypeDress
	case item.ItemTypeHelmet, item.ItemTypeNecklace, item.ItemTypeRing,
		item.ItemTypeBracelet, item.ItemTypeBelt:
		return ListTypeJewel
	case item.ItemTypeConsumable:
		return ListTypeOther
	}

	if attr.StdMode == 25 || attr.StdMode == 30 {
		return ListTypeOther
	}
	return ListTypeOther
}

func PageCount(total int) int {
	if total <= 0 {
		return 0
	}
	return (total + PageSize - 1) / PageSize
}

func pageOf(src []*SellOffInfo, page int) ([]*SellOffInfo, int) {
	count := PageCount(len(src))
	if page < 0 || count == 0 || page >= count {
		return nil, count
	}

	start := page * PageSize
	if start >= len(src) {
		return nil, count
	}

	end := start + PageSize
	if end > len(src) {
		end = len(src)
	}

	result := make([]*SellOffInfo, end-start)
	copy(result, src[start:end])
	return result, count
}

func findByKey(list []*SellOffInfo, makeIndex int32) *SellOffInfo {
	for _, info := range list {
		if info.UserItem != nil && info.UserItem.MakeIndex == makeIndex {
			return info
		}
	}
	return nil
}

func removeInfo(list []*SellOffInfo, target *SellOffInfo) []*SellOffInfo {
	for i, info := range list {
		if info == target {
			return append(list[:i], list[i+1:]...)
		}
	}
	return list
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

type persistData struct {
	SellOff []*SellOffInfo `json:"sell_off"`
	Sold    []*SellOffInfo `json:"sold"`
}

func (e *SellEngine) filePath() string {
	return filepath.Join(e.cfg.DataDir, "UserSellOff.json")
}

// Save 将寄售数据写入磁盘。
func (e *SellEngine) Save() error {
	e.mu.RLock()
	data := persistData{
		SellOff: append([]*SellOffInfo(nil), e.all...),
	}
	for _, list := range e.sold {
		data.Sold = append(data.Sold, list...)
	}
	path := e.filePath()
	e.mu.RUnlock()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("market: create dir: %w", err)
	}

	buf, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("market: marshal: %w", err)
	}

	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return fmt.Errorf("market: write: %w", err)
	}
	return nil
}

// Load 从磁盘读取寄售数据。
func (e *SellEngine) Load() error {
	path := e.filePath()
	buf, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("market: read: %w", err)
	}

	var data persistData
	if err := json.Unmarshal(buf, &data); err != nil {
		return fmt.Errorf("market: unmarshal: %w", err)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	e.all = nil
	e.byChar = make(map[string][]*SellOffInfo)
	e.byItem = make(map[string][]*SellOffInfo)
	e.byType = [6][]*SellOffInfo{}
	e.sold = make(map[string][]*SellOffInfo)

	for _, info := range data.SellOff {
		if info == nil || info.UserItem == nil || info.UserItem.Index == 0 || info.CharName == "" {
			continue
		}
		e.all = append(e.all, info)
		e.byChar[info.CharName] = append(e.byChar[info.CharName], info)
		name := info.ItemName()
		e.byItem[name] = append(e.byItem[name], info)
		if cat := itemCategory(info.UserItem); cat >= 1 && cat <= 5 {
			e.byType[cat] = append(e.byType[cat], info)
		}
	}

	for _, info := range data.Sold {
		if info == nil || info.UserItem == nil || info.CharName == "" {
			continue
		}
		e.sold[info.CharName] = append(e.sold[info.CharName], info)
	}

	return nil
}
