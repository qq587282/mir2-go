package item

import (
	"math/rand"

	"github.com/mir2go/mir2/pkg/protocol"
)

// AddValueBonus 保存物品随机属性（btValue/AddValue）叠加后的结果。
// AC/MAC/DC/MC/SC/CC 为客户端使用的打包值：低 16 位为最小值，高 16 位为最大值。
type AddValueBonus struct {
	Applied   bool
	AC        int32
	MAC       int32
	DC        int32
	MC        int32
	SC        int32
	CC        int32
	Need      int32
	NeedLevel int32
	Source    int32
}

func addPacked(base int32, minAdd, maxAdd int32) int32 {
	lo := int32(uint16(uint32(base))) + minAdd
	hi := int32(uint16(uint32(base)>>16)) + maxAdd
	return (lo & 0xFFFF) | ((hi & 0xFFFF) << 16)
}

func isArmorMode(stdMode byte) bool {
	return stdMode == 10 || stdMode == 11
}

func isAccessoryMode(stdMode byte) bool {
	switch stdMode {
	case 15, 19, 20, 21, 22, 23, 24, 26, 30, 51, 52, 53, 54, 62, 63, 64:
		return true
	}
	return false
}

// CalcAddValue 对应 TItemUnit.GetItemAddValue：把 btValue/AddValue 叠加到基础属性上。
func CalcAddValue(ui *TUserItem, attr *ItemAttr) AddValueBonus {
	if ui == nil || attr == nil {
		return AddValueBonus{}
	}

	bt := ui.Value
	av := ui.AddValue

	switch {
	case attr.StdMode == 5 || attr.StdMode == 6:
		return AddValueBonus{
			Applied: true,
			DC:      addPacked(attr.DC, int32(av[7]), int32(bt[0])),
			MC:      addPacked(attr.MC, int32(av[8]), int32(bt[1])),
			SC:      addPacked(attr.SC, int32(av[9]), int32(bt[2])),
			AC:      addPacked(attr.AC, int32(bt[3]), int32(bt[5])),
			MAC:     addPacked(attr.MAC, int32(bt[4]), int32(bt[6])),
			Source:  holySource(bt[7]),
		}

	case isArmorMode(attr.StdMode):
		return AddValueBonus{
			Applied: true,
			AC:      addPacked(attr.AC, int32(av[7]), int32(bt[0])),
			MAC:     addPacked(attr.MAC, int32(av[8]), int32(bt[1])),
			DC:      addPacked(attr.DC, int32(av[9]), int32(bt[2])),
			MC:      addPacked(attr.MC, int32(av[10]), int32(bt[3])),
			SC:      addPacked(attr.SC, int32(av[11]), int32(bt[4])),
			CC:      addPacked(attr.CC, int32(av[12]), int32(bt[5])),
		}

	case isAccessoryMode(attr.StdMode):
		bonus := AddValueBonus{
			Applied: true,
			AC:      addPacked(attr.AC, int32(av[7]), int32(bt[0])),
			MAC:     addPacked(attr.MAC, int32(av[8]), int32(bt[1])),
			DC:      addPacked(attr.DC, int32(av[9]), int32(bt[2])),
			MC:      addPacked(attr.MC, int32(av[10]), int32(bt[3])),
			SC:      addPacked(attr.SC, int32(av[11]), int32(bt[4])),
			CC:      addPacked(attr.CC, int32(av[12]), int32(bt[5])),
		}
		if bt[5] > 0 {
			bonus.Need = int32(bt[5])
		}
		if bt[6] > 0 {
			bonus.NeedLevel = int32(bt[6])
		}
		return bonus
	}

	return AddValueBonus{}
}

func holySource(v byte) int32 {
	if v >= 1 && v <= 10 {
		return int32(v - 1)
	}
	return 0
}

// MakeStdItem 构造发送给客户端的 TStdItem，并叠加物品随机属性。
func MakeStdItem(attr *ItemAttr, ui *TUserItem) protocol.TStdItem {
	var si protocol.TStdItem
	if attr == nil {
		return si
	}

	protocol.SetPascalString(si.Name[:], attr.Name)
	si.StdMode = attr.StdMode
	si.Shape = attr.Shape
	si.Weight = attr.Weight
	si.AniCount = byte(attr.AniCount)
	si.Looks = attr.Looks
	si.DuraMax = attr.DuraMax
	si.AC = attr.AC
	si.MAC = attr.MAC
	si.DC = attr.DC
	si.MC = attr.MC
	si.SC = attr.SC
	si.CC = attr.CC
	si.Need = attr.Need
	si.NeedLevel = attr.NeedLevel
	si.Price = attr.Price

	if attr.Desc != "" {
		protocol.SetPascalString(si.Descr[:], attr.Desc)
	}

	bonus := CalcAddValue(ui, attr)
	if bonus.Applied {
		si.AC = bonus.AC
		si.MAC = bonus.MAC
		si.DC = bonus.DC
		si.MC = bonus.MC
		si.SC = bonus.SC
		si.CC = bonus.CC
		if bonus.Need > 0 {
			si.Need = bonus.Need
		}
		if bonus.NeedLevel > 0 {
			si.NeedLevel = bonus.NeedLevel
		}
		if bonus.Source != 0 {
			si.Source = int8(bonus.Source)
		}
	}

	if ui != nil {
		si.AddValue = ui.AddValue
		si.AddPoint = ui.AddPoint
		si.MaxDate = ui.MaxDate
	}

	return si
}

// RandomUpgradeConfig 保存各装备部位的随机属性生成概率，默认值取自 ItmUnit.pas。
type RandomUpgradeConfig struct {
	WeaponDCAddValueMaxLimit int
	WeaponDCAddValueRate     int
	WeaponDCAddRate          int
	WeaponMCAddValueMaxLimit int
	WeaponMCAddValueRate     int
	WeaponMCAddRate          int
	WeaponSCAddValueMaxLimit int
	WeaponSCAddValueRate     int
	WeaponSCAddRate          int

	DressDCAddValueMaxLimit int
	DressDCAddValueRate     int
	DressDCAddRate          int
	DressMCAddValueMaxLimit int
	DressMCAddValueRate     int
	DressMCAddRate          int
	DressSCAddValueMaxLimit int
	DressSCAddValueRate     int
	DressSCAddRate          int

	NeckLace19DCAddValueMaxLimit int
	NeckLace19DCAddValueRate     int
	NeckLace19DCAddRate          int
	NeckLace19MCAddValueMaxLimit int
	NeckLace19MCAddValueRate     int
	NeckLace19MCAddRate          int
	NeckLace19SCAddValueMaxLimit int
	NeckLace19SCAddValueRate     int
	NeckLace19SCAddRate          int

	NeckLace202124DCAddValueMaxLimit int
	NeckLace202124DCAddValueRate     int
	NeckLace202124DCAddRate          int
	NeckLace202124MCAddValueMaxLimit int
	NeckLace202124MCAddValueRate     int
	NeckLace202124MCAddRate          int
	NeckLace202124SCAddValueMaxLimit int
	NeckLace202124SCAddValueRate     int
	NeckLace202124SCAddRate          int

	ArmRing26DCAddValueMaxLimit int
	ArmRing26DCAddValueRate     int
	ArmRing26DCAddRate          int
	ArmRing26MCAddValueMaxLimit int
	ArmRing26MCAddValueRate     int
	ArmRing26MCAddRate          int
	ArmRing26SCAddValueMaxLimit int
	ArmRing26SCAddValueRate     int
	ArmRing26SCAddRate          int

	Ring22DCAddValueMaxLimit int
	Ring22DCAddValueRate     int
	Ring22DCAddRate          int
	Ring22MCAddValueMaxLimit int
	Ring22MCAddValueRate     int
	Ring22MCAddRate          int
	Ring22SCAddValueMaxLimit int
	Ring22SCAddValueRate     int
	Ring22SCAddRate          int

	Ring23DCAddValueMaxLimit int
	Ring23DCAddValueRate     int
	Ring23DCAddRate          int
	Ring23MCAddValueMaxLimit int
	Ring23MCAddValueRate     int
	Ring23MCAddRate          int
	Ring23SCAddValueMaxLimit int
	Ring23SCAddValueRate     int
	Ring23SCAddRate          int
}

// DefaultRandomUpgradeConfig 返回 ItmUnit.pas 中的默认概率。
func DefaultRandomUpgradeConfig() RandomUpgradeConfig {
	return RandomUpgradeConfig{
		WeaponDCAddValueMaxLimit: 12, WeaponDCAddValueRate: 15, WeaponDCAddRate: 15,
		WeaponMCAddValueMaxLimit: 12, WeaponMCAddValueRate: 15, WeaponMCAddRate: 15,
		WeaponSCAddValueMaxLimit: 12, WeaponSCAddValueRate: 15, WeaponSCAddRate: 24,

		DressDCAddValueMaxLimit: 6, DressDCAddValueRate: 20, DressDCAddRate: 40,
		DressMCAddValueMaxLimit: 6, DressMCAddValueRate: 20, DressMCAddRate: 40,
		DressSCAddValueMaxLimit: 6, DressSCAddValueRate: 20, DressSCAddRate: 40,

		NeckLace19DCAddValueMaxLimit: 6, NeckLace19DCAddValueRate: 20, NeckLace19DCAddRate: 30,
		NeckLace19MCAddValueMaxLimit: 6, NeckLace19MCAddValueRate: 20, NeckLace19MCAddRate: 30,
		NeckLace19SCAddValueMaxLimit: 6, NeckLace19SCAddValueRate: 20, NeckLace19SCAddRate: 30,

		NeckLace202124DCAddValueMaxLimit: 6, NeckLace202124DCAddValueRate: 20, NeckLace202124DCAddRate: 30,
		NeckLace202124MCAddValueMaxLimit: 6, NeckLace202124MCAddValueRate: 20, NeckLace202124MCAddRate: 30,
		NeckLace202124SCAddValueMaxLimit: 6, NeckLace202124SCAddValueRate: 20, NeckLace202124SCAddRate: 30,

		ArmRing26DCAddValueMaxLimit: 6, ArmRing26DCAddValueRate: 20, ArmRing26DCAddRate: 30,
		ArmRing26MCAddValueMaxLimit: 6, ArmRing26MCAddValueRate: 20, ArmRing26MCAddRate: 30,
		ArmRing26SCAddValueMaxLimit: 6, ArmRing26SCAddValueRate: 20, ArmRing26SCAddRate: 30,

		Ring22DCAddValueMaxLimit: 6, Ring22DCAddValueRate: 20, Ring22DCAddRate: 30,
		Ring22MCAddValueMaxLimit: 6, Ring22MCAddValueRate: 20, Ring22MCAddRate: 30,
		Ring22SCAddValueMaxLimit: 6, Ring22SCAddValueRate: 20, Ring22SCAddRate: 30,

		Ring23DCAddValueMaxLimit: 6, Ring23DCAddValueRate: 20, Ring23DCAddRate: 30,
		Ring23MCAddValueMaxLimit: 6, Ring23MCAddValueRate: 20, Ring23MCAddRate: 30,
		Ring23SCAddValueMaxLimit: 6, Ring23SCAddValueRate: 20, Ring23SCAddRate: 30,
	}
}

var itemUpgradeConfig = DefaultRandomUpgradeConfig()

// SetRandomUpgradeConfig 覆盖随机属性生成概率。
func SetRandomUpgradeConfig(cfg RandomUpgradeConfig) {
	itemUpgradeConfig = cfg
}

func getRandomRange(count, rate int) int {
	if count <= 0 || rate <= 0 {
		return 0
	}
	result := 0
	for i := 0; i < count; i++ {
		if rand.Intn(rate) == 0 {
			result++
		}
	}
	return result
}

func addDurability(ui *TUserItem, count, rate int, base int) {
	if count <= 0 {
		return
	}
	n := (getRandomRange(count, rate) + 1) * base
	ui.DuraMax = uint16(minInt(65000, int(ui.DuraMax)+n))
	ui.Dura = uint16(minInt(65000, int(ui.Dura)+n))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// RandomUpgrade 对应 TUserEngine.RandomUpgradeItem：按 StdMode 生成随机属性。
func RandomUpgrade(ui *TUserItem, attr *ItemAttr) {
	if ui == nil || attr == nil {
		return
	}

	switch attr.StdMode {
	case 5, 6:
		randomUpgradeWeapon(ui)
	case 10, 11:
		randomUpgradeDress(ui)
	case 19:
		randomUpgradeNecklace19(ui)
	case 20, 21, 24:
		randomUpgradeNecklace202124(ui)
	case 26:
		randomUpgradeArmRing26(ui)
	case 22:
		randomUpgradeRing22(ui)
	case 23:
		randomUpgradeRing23(ui)
	case 15, 30:
		randomUpgradeHelmet(ui)
	}
}

func randomUpgradeWeapon(ui *TUserItem) {
	cfg := itemUpgradeConfig

	n := getRandomRange(cfg.WeaponDCAddValueMaxLimit, cfg.WeaponDCAddValueRate)
	if rand.Intn(cfg.WeaponDCAddRate) == 0 {
		ui.Value[0] = byte(n + 1)
	}

	n = getRandomRange(12, 15)
	if rand.Intn(20) == 0 {
		v := (n + 1) / 3
		if v > 0 {
			if rand.Intn(3) != 0 {
				ui.Value[6] = byte(v)
			} else {
				ui.Value[6] = byte(v + 10)
			}
		}
	}

	n = getRandomRange(12, 15)
	if rand.Intn(15) == 0 {
		ui.Value[1] = byte(n + 1)
	}

	n = getRandomRange(12, 15)
	if rand.Intn(15) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(12, 15)
	if rand.Intn(24) == 0 {
		ui.Value[5] = byte(n/2 + 1)
	}

	n = getRandomRange(12, 12)
	if rand.Intn(3) < 2 {
		addDurability(ui, n+1, 1, 2000)
	}

	n = getRandomRange(12, 15)
	if rand.Intn(10) == 0 {
		ui.Value[7] = byte(n/2 + 1)
	}
}

func randomUpgradeDress(ui *TUserItem) {
	cfg := itemUpgradeConfig

	n := getRandomRange(6, 15)
	if rand.Intn(30) == 0 {
		ui.Value[0] = byte(n + 1)
	}

	n = getRandomRange(6, 15)
	if rand.Intn(30) == 0 {
		ui.Value[1] = byte(n + 1)
	}

	n = getRandomRange(cfg.DressDCAddValueMaxLimit, cfg.DressDCAddValueRate)
	if rand.Intn(cfg.DressDCAddRate) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(cfg.DressMCAddValueMaxLimit, cfg.DressMCAddValueRate)
	if rand.Intn(cfg.DressMCAddRate) == 0 {
		ui.Value[3] = byte(n + 1)
	}

	n = getRandomRange(cfg.DressSCAddValueMaxLimit, cfg.DressSCAddValueRate)
	if rand.Intn(cfg.DressSCAddRate) == 0 {
		ui.Value[4] = byte(n + 1)
	}

	n = getRandomRange(6, 10)
	if rand.Intn(8) < 6 {
		addDurability(ui, n+1, 1, 2000)
	}
}

func randomUpgradeNecklace19(ui *TUserItem) {
	cfg := itemUpgradeConfig

	n := getRandomRange(6, 20)
	if rand.Intn(40) == 0 {
		ui.Value[0] = byte(n + 1)
	}

	n = getRandomRange(6, 20)
	if rand.Intn(40) == 0 {
		ui.Value[1] = byte(n + 1)
	}

	n = getRandomRange(cfg.NeckLace19DCAddValueMaxLimit, cfg.NeckLace19DCAddValueRate)
	if rand.Intn(cfg.NeckLace19DCAddRate) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(cfg.NeckLace19MCAddValueMaxLimit, cfg.NeckLace19MCAddValueRate)
	if rand.Intn(cfg.NeckLace19MCAddRate) == 0 {
		ui.Value[3] = byte(n + 1)
	}

	n = getRandomRange(cfg.NeckLace19SCAddValueMaxLimit, cfg.NeckLace19SCAddValueRate)
	if rand.Intn(cfg.NeckLace19SCAddRate) == 0 {
		ui.Value[4] = byte(n + 1)
	}

	n = getRandomRange(6, 10)
	if rand.Intn(4) < 3 {
		addDurability(ui, n+1, 1, 1000)
	}
}

func randomUpgradeNecklace202124(ui *TUserItem) {
	cfg := itemUpgradeConfig

	n := getRandomRange(6, 30)
	if rand.Intn(60) == 0 {
		ui.Value[0] = byte(n + 1)
	}

	n = getRandomRange(6, 30)
	if rand.Intn(60) == 0 {
		ui.Value[1] = byte(n + 1)
	}

	n = getRandomRange(cfg.NeckLace202124DCAddValueMaxLimit, cfg.NeckLace202124DCAddValueRate)
	if rand.Intn(cfg.NeckLace202124DCAddRate) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(cfg.NeckLace202124MCAddValueMaxLimit, cfg.NeckLace202124MCAddValueRate)
	if rand.Intn(cfg.NeckLace202124MCAddRate) == 0 {
		ui.Value[3] = byte(n + 1)
	}

	n = getRandomRange(cfg.NeckLace202124SCAddValueMaxLimit, cfg.NeckLace202124SCAddValueRate)
	if rand.Intn(cfg.NeckLace202124SCAddRate) == 0 {
		ui.Value[4] = byte(n + 1)
	}

	n = getRandomRange(6, 12)
	if rand.Intn(20) < 15 {
		addDurability(ui, n+1, 1, 1000)
	}
}

func randomUpgradeArmRing26(ui *TUserItem) {
	cfg := itemUpgradeConfig

	n := getRandomRange(6, 20)
	if rand.Intn(20) == 0 {
		ui.Value[0] = byte(n + 1)
	}

	n = getRandomRange(6, 20)
	if rand.Intn(20) == 0 {
		ui.Value[1] = byte(n + 1)
	}

	n = getRandomRange(cfg.ArmRing26DCAddValueMaxLimit, cfg.ArmRing26DCAddValueRate)
	if rand.Intn(cfg.ArmRing26DCAddRate) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(cfg.ArmRing26MCAddValueMaxLimit, cfg.ArmRing26MCAddValueRate)
	if rand.Intn(cfg.ArmRing26MCAddRate) == 0 {
		ui.Value[3] = byte(n + 1)
	}

	n = getRandomRange(cfg.ArmRing26SCAddValueMaxLimit, cfg.ArmRing26SCAddValueRate)
	if rand.Intn(cfg.ArmRing26SCAddRate) == 0 {
		ui.Value[4] = byte(n + 1)
	}

	n = getRandomRange(6, 12)
	if rand.Intn(20) < 15 {
		addDurability(ui, n+1, 1, 1000)
	}
}

func randomUpgradeRing22(ui *TUserItem) {
	cfg := itemUpgradeConfig

	n := getRandomRange(cfg.Ring22DCAddValueMaxLimit, cfg.Ring22DCAddValueRate)
	if rand.Intn(cfg.Ring22DCAddRate) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(cfg.Ring22MCAddValueMaxLimit, cfg.Ring22MCAddValueRate)
	if rand.Intn(cfg.Ring22MCAddRate) == 0 {
		ui.Value[3] = byte(n + 1)
	}

	n = getRandomRange(cfg.Ring22SCAddValueMaxLimit, cfg.Ring22SCAddValueRate)
	if rand.Intn(cfg.Ring22SCAddRate) == 0 {
		ui.Value[4] = byte(n + 1)
	}

	n = getRandomRange(6, 12)
	if rand.Intn(4) < 3 {
		addDurability(ui, n+1, 1, 1000)
	}
}

func randomUpgradeRing23(ui *TUserItem) {
	cfg := itemUpgradeConfig

	n := getRandomRange(6, 20)
	if rand.Intn(40) == 0 {
		ui.Value[0] = byte(n + 1)
	}

	n = getRandomRange(6, 20)
	if rand.Intn(40) == 0 {
		ui.Value[1] = byte(n + 1)
	}

	n = getRandomRange(cfg.Ring23DCAddValueMaxLimit, cfg.Ring23DCAddValueRate)
	if rand.Intn(cfg.Ring23DCAddRate) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(cfg.Ring23MCAddValueMaxLimit, cfg.Ring23MCAddValueRate)
	if rand.Intn(cfg.Ring23MCAddRate) == 0 {
		ui.Value[3] = byte(n + 1)
	}

	n = getRandomRange(cfg.Ring23SCAddValueMaxLimit, cfg.Ring23SCAddValueRate)
	if rand.Intn(cfg.Ring23SCAddRate) == 0 {
		ui.Value[4] = byte(n + 1)
	}

	n = getRandomRange(6, 12)
	if rand.Intn(4) < 3 {
		addDurability(ui, n+1, 1, 1000)
	}
}

func randomUpgradeHelmet(ui *TUserItem) {
	n := getRandomRange(6, 15)
	if rand.Intn(20) == 0 {
		ui.Value[0] = byte(n + 1)
	}

	n = getRandomRange(6, 15)
	if rand.Intn(20) == 0 {
		ui.Value[1] = byte(n + 1)
	}

	n = getRandomRange(6, 20)
	if rand.Intn(30) == 0 {
		ui.Value[2] = byte(n + 1)
	}

	n = getRandomRange(6, 20)
	if rand.Intn(30) == 0 {
		ui.Value[3] = byte(n + 1)
	}

	n = getRandomRange(6, 20)
	if rand.Intn(30) == 0 {
		ui.Value[4] = byte(n + 1)
	}

	n = getRandomRange(6, 10)
	if rand.Intn(8) < 6 {
		addDurability(ui, n+1, 1, 1000)
	}
}

// 升级/炼金石方法：与 ItmUnit.pas 的 btMethod 对应。
const (
	UpgradeAdd = 0
	UpgradeSub = 1
	UpgradeSet = 2
)

// GetNewValue 对应 TItemUnit.GetNewValue：0 增加、1 减少、2 设置。
func GetNewValue(old, value int32, method byte) byte {
	switch method {
	case UpgradeSub:
		if old-value < 0 {
			return 0
		}
		return byte(old - value)
	case UpgradeSet:
		if value < 0 {
			value = 0
		}
		if value > 255 {
			value = 255
		}
		return byte(value)
	}
	if old+value > 255 {
		return 255
	}
	return byte(old + value)
}

func hiWord(v int32) int32 {
	return int32(uint16(uint32(v) >> 16))
}

func loWord(v int32) int32 {
	return int32(uint16(uint32(v)))
}

// UpgradeItemValue 对应 TItemUnit.UpgradeItems_：按 StdMode 把 TStdItem 的高低字
// 写入 btValue（最大值）与 AddValue（最小值）。
func UpgradeItemValue(ui *TUserItem, std *protocol.TStdItem, method byte) {
	if ui == nil || std == nil {
		return
	}

	attr := GetItemByIndex(int(ui.Index))
	if attr == nil {
		return
	}

	switch {
	case attr.StdMode == 5 || attr.StdMode == 6:
		ui.Value[0] = GetNewValue(int32(ui.Value[0]), hiWord(std.DC), method)
		ui.Value[1] = GetNewValue(int32(ui.Value[1]), hiWord(std.MC), method)
		ui.Value[2] = GetNewValue(int32(ui.Value[2]), hiWord(std.SC), method)

		ui.AddValue[7] = GetNewValue(int32(ui.AddValue[7]), loWord(std.DC), method)
		ui.AddValue[8] = GetNewValue(int32(ui.AddValue[8]), loWord(std.MC), method)
		ui.AddValue[9] = GetNewValue(int32(ui.AddValue[9]), loWord(std.SC), method)
		ui.AddValue[10] = GetNewValue(int32(ui.AddValue[10]), loWord(std.CC), method)

	case attr.StdMode == 10 || attr.StdMode == 11:
		ui.Value[0] = GetNewValue(int32(ui.Value[0]), hiWord(std.AC), method)
		ui.Value[1] = GetNewValue(int32(ui.Value[1]), hiWord(std.MAC), method)
		ui.Value[2] = GetNewValue(int32(ui.Value[2]), hiWord(std.DC), method)
		ui.Value[3] = GetNewValue(int32(ui.Value[3]), hiWord(std.MC), method)
		ui.Value[4] = GetNewValue(int32(ui.Value[4]), hiWord(std.SC), method)
		ui.Value[5] = GetNewValue(int32(ui.Value[5]), hiWord(std.CC), method)

		ui.AddValue[7] = GetNewValue(int32(ui.AddValue[7]), loWord(std.AC), method)
		ui.AddValue[8] = GetNewValue(int32(ui.AddValue[8]), loWord(std.MAC), method)
		ui.AddValue[9] = GetNewValue(int32(ui.AddValue[9]), loWord(std.DC), method)
		ui.AddValue[10] = GetNewValue(int32(ui.AddValue[10]), loWord(std.MC), method)
		ui.AddValue[11] = GetNewValue(int32(ui.AddValue[11]), loWord(std.SC), method)
		ui.AddValue[12] = GetNewValue(int32(ui.AddValue[12]), loWord(std.CC), method)

	case isAccessoryMode(attr.StdMode):
		if attr.StdMode == 15 || attr.StdMode == 22 || attr.StdMode == 26 ||
			attr.StdMode == 51 || attr.StdMode == 52 || attr.StdMode == 53 ||
			attr.StdMode == 54 || attr.StdMode == 62 || attr.StdMode == 63 || attr.StdMode == 64 {
			ui.Value[0] = GetNewValue(int32(ui.Value[0]), hiWord(std.AC), method)
			ui.Value[1] = GetNewValue(int32(ui.Value[1]), hiWord(std.MAC), method)

			ui.AddValue[7] = GetNewValue(int32(ui.AddValue[7]), loWord(std.AC), method)
			ui.AddValue[8] = GetNewValue(int32(ui.AddValue[8]), loWord(std.MAC), method)
		}

		ui.Value[2] = GetNewValue(int32(ui.Value[2]), hiWord(std.DC), method)
		ui.Value[3] = GetNewValue(int32(ui.Value[3]), hiWord(std.MC), method)
		ui.Value[4] = GetNewValue(int32(ui.Value[4]), hiWord(std.SC), method)
		ui.Value[5] = GetNewValue(int32(ui.Value[5]), hiWord(std.CC), method)

		ui.AddValue[9] = GetNewValue(int32(ui.AddValue[9]), loWord(std.DC), method)
		ui.AddValue[10] = GetNewValue(int32(ui.AddValue[10]), loWord(std.MC), method)
		ui.AddValue[11] = GetNewValue(int32(ui.AddValue[11]), loWord(std.SC), method)
		ui.AddValue[12] = GetNewValue(int32(ui.AddValue[12]), loWord(std.CC), method)
	}
}

// UpgradeItemValueX 对应 TItemUnit.UpgradeItemsX_：按属性序号单独调整某项。
func UpgradeItemValueX(ui *TUserItem, statIndex byte, value byte, method byte) {
	if ui == nil {
		return
	}

	attr := GetItemByIndex(int(ui.Index))
	if attr == nil {
		return
	}

	where := -1
	switch attr.StdMode {
	case 5, 6:
		switch statIndex {
		case 0:
			where = 3
		case 1:
			where = 4
		case 2:
			where = 7
		case 3:
			where = 8
		case 4:
			where = 9
		case 5:
			where = 5
		case 6:
			where = 6
		case 7:
			where = 0
		case 8:
			where = 1
		case 9:
			where = 2
		}
	case 10, 11:
		where = int(statIndex)
	default:
		if isAccessoryMode(attr.StdMode) {
			where = int(statIndex)
		}
	}

	if where < 0 || where >= len(ui.Value) {
		return
	}

	if where <= 6 {
		ui.Value[where] = GetNewValue(int32(ui.Value[where]), int32(value), method)
		return
	}
	if where < len(ui.AddValue) {
		ui.AddValue[where] = GetNewValue(int32(ui.AddValue[where]), int32(value), method)
	}
}
