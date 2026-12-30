package main

import (
	"fmt"

	"github.com/mir2go/mir2/pkg/game/actor"
)

// 本文件集中定义 QFunction-0.txt 触发标签的调用点。

// triggerTakeOn 装备触发：@TakeOn<位置>。
func triggerTakeOn(player *actor.Player, slot int) {
	if player == nil || slot < 0 {
		return
	}
	runTrigger(player, fmt.Sprintf("@TakeOn%d", slot))
}

// triggerTakeOff 卸载触发：@TakeOff<位置>。
func triggerTakeOff(player *actor.Player, slot int) {
	if player == nil || slot < 0 {
		return
	}
	runTrigger(player, fmt.Sprintf("@TakeOff%d", slot))
}

// triggerKillMon 击杀触发：@KillMon 与 @OnKillMob(<怪物名>)。
func triggerKillMon(player *actor.Player, monster *actor.TMonster) {
	if player == nil || monster == nil {
		return
	}
	runTrigger(player, "@KillMon")
	runTrigger(player, fmt.Sprintf("@OnKillMob(%s)", monster.Name))
	processMapQuest(player, monster.Name)
}

// triggerOpenBox 开箱触发：@OpenBox。
func triggerOpenBox(player *actor.Player) {
	runTrigger(player, "@OpenBox")
}

// triggerButchItem 屠宰触发：@ButchItem。
func triggerButchItem(player *actor.Player) {
	runTrigger(player, "@ButchItem")
}

// triggerDropUseItems 丢弃物品触发：@DropUseItems。
func triggerDropUseItems(player *actor.Player) {
	runTrigger(player, "@DropUseItems")
}

// triggerMagic 施法触发：@Magic。
func triggerMagic(player *actor.Player) {
	runTrigger(player, "@Magic")
}

// triggerSayMsgFilter 聊天过滤触发：@SayMsgFilter。
func triggerSayMsgFilter(player *actor.Player) {
	runTrigger(player, "@SayMsgFilter")
}

// triggerOnHorse 骑马触发：@OnHorse。
func triggerOnHorse(player *actor.Player) {
	runTrigger(player, "@OnHorse")
}

// triggerDuelDefeat 决斗失败触发：@Defeat。
func triggerDuelDefeat(player *actor.Player) {
	runTrigger(player, "@Defeat")
}

// triggerDuelVictory 决斗胜利触发：@Victory。
func triggerDuelVictory(player *actor.Player) {
	runTrigger(player, "@Victory")
}

// triggerGroupCreate 组队触发：@GroupCreate。
func triggerGroupCreate(player *actor.Player) {
	runTrigger(player, "@GroupCreate")
}

// triggerGroupAddMember 入队触发：@GroupAddMember。
func triggerGroupAddMember(player *actor.Player) {
	runTrigger(player, "@GroupAddMember")
}

// triggerGroupDelMember 离队触发：@GroupDelMember。
func triggerGroupDelMember(player *actor.Player) {
	runTrigger(player, "@GroupDelMember")
}

// triggerLogin 登录触发：@PlayReconnection。
func triggerLogin(player *actor.Player) {
	runTrigger(player, "@PlayReconnection")
}

// triggerLogout 下线触发：@PlayOffLine。
func triggerLogout(player *actor.Player) {
	runTrigger(player, "@PlayOffLine")
}
