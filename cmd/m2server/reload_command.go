package main

import (
	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/skill"
)

func init() {
	game.DefaultCommandManager.Register(&game.GameCommand{
		Name:        "RELOADNPC",
		Permission:  game.PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Reload NPC scripts (clear cache)",
		Handler:     cmdReloadNPC,
	})

	game.DefaultCommandManager.Register(&game.GameCommand{
		Name:        "RELOADMONGEN",
		Permission:  game.PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Reload monster spawn points from envir/MonGen.txt",
		Handler:     cmdReloadMonGen,
	})

	game.DefaultCommandManager.Register(&game.GameCommand{
		Name:        "RELOADITEM",
		Permission:  game.PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Reload item and magic tables",
		Handler:     cmdReloadItem,
	})
}

func cmdReloadNPC(player *actor.Player, params []string) bool {
	count := reloadNPCScripts()
	qCount := reloadQFunction()
	reloadUnbindList()
	player.SendMessage("NPC 脚本缓存已清空（" + itoa(count) + " 个），QFunction 缓存 " + itoa(qCount) + " 个，下次点击时重新加载")
	return true
}

func cmdReloadMonGen(player *actor.Player, params []string) bool {
	mgr := actor.GetMonsterGenManager()
	before := len(mgr.GetGenList())

	if err := mgr.LoadFromFile("envir/MonGen.txt"); err != nil {
		player.SendMessage("重新加载 MonGen.txt 失败: " + err.Error())
		return false
	}

	player.SendMessage("怪物刷新点已重新加载: " + itoa(before) + " -> " + itoa(len(mgr.GetGenList())))
	return true
}

func cmdReloadItem(player *actor.Player, params []string) bool {
	loaded := loadDataFromDatabase()
	if !loaded {
		if err := item.LoadStdItemsFromText("envir/StdItem.txt"); err != nil {
			player.SendMessage("物品表重载失败: " + err.Error())
			return false
		}
		if err := skill.DefaultMagicManager.LoadMagicsFromText("envir/Magic.txt"); err != nil {
			player.SendMessage("魔法表重载失败: " + err.Error())
			return false
		}
		skill.DefaultMagicManager.LoadExtendedMagics()
	}

	player.SendMessage("物品/魔法表已重新加载，当前物品 " + itoa(item.GetStdItemCount()) + " 条")
	return true
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	var buf [20]byte
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if negative {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
