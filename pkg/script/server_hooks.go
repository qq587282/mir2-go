package script

import "github.com/mir2go/mir2/pkg/game/actor"

// 以下回调由服务端注入，脚本层只负责解析命令与修改状态。
var (
	ResolveDuelMapFunc       func(player *actor.Player) (string, bool)
	ClearDuelMapFunc         func(player *actor.Player, mapName string)
	ClaimDuelItemsFunc       func(player *actor.Player) bool
	SendUpdateChangeItemFunc func(player *actor.Player, bagItem *actor.TItem)
	SendChangeItemFailFunc   func(player *actor.Player)
	SendPlayDiceFunc         func(player *actor.Player, npcID int32, count int, dice [10]byte, label string)
	SendUseItemsFunc         func(player *actor.Player)
	SendDelItemFunc          func(player *actor.Player, bagItem *actor.TItem)
	ExecuteGMCommandFunc     func(player *actor.Player, cmd string) bool
)
