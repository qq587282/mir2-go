package item

// 屠宰产物（与原服务端 ConsumeItem 表中的肉/皮对应）。
const (
	ButcherLeatherName = "兽皮"
	ButcherMeatName    = "生肉"
)

// EnsureButcherItems 确保屠宰产物存在于物品表中（幂等）。
func EnsureButcherItems() {
	if FindItem(ButcherLeatherName) == nil {
		AddItem(ItemAttr{
			Name:     ButcherLeatherName,
			StdMode:  0,
			Shape:    0,
			Weight:   1,
			DuraMax:  1,
			Price:    30,
			ItemType: ItemTypeConsumable,
			Desc:     "屠宰动物获得的皮革",
		})
	}

	if FindItem(ButcherMeatName) == nil {
		AddItem(ItemAttr{
			Name:     ButcherMeatName,
			StdMode:  2,
			Shape:    30,
			Weight:   2,
			DuraMax:  1,
			HP:       20,
			Price:    20,
			ItemType: ItemTypePotion,
			Desc:     "屠宰动物获得的生肉",
		})
	}
}
