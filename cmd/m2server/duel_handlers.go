package main

import (
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/duel"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

const (
	duelTryInterval = 3 * time.Second
	duelOKInterval  = 3 * time.Second
)

var duelEngine *duel.Engine

func initDuelEngine() {
	duelEngine = duel.NewEngine("Duel_DuelOff")
	if err := duelEngine.Load(); err != nil {
		logger.Warn("Failed to load duel data", zap.Error(err))
	}
}

func saveDuelData() {
	if duelEngine == nil {
		return
	}
	if err := duelEngine.Save(); err != nil {
		logger.Warn("Failed to save duel data", zap.Error(err))
	}
}

func getDuelEngine() *duel.Engine {
	if duelEngine == nil {
		initDuelEngine()
	}
	return duelEngine
}

func canDuel(player *actor.Player) bool {
	if player == nil || !player.Alive || player.Dueling || player.StartDuel || player.TradeInfo != nil {
		return false
	}
	return time.Since(player.DuelLastTick) >= duelTryInterval
}

func openDuelDlg(player, partner *actor.Player) {
	player.Dueling = true
	player.DuelCreat = partner
	player.DuelGold = 0
	player.DuelOK = false
	player.DuelItemList = make([]*actor.TItem, 0, duel.MaxDuelItems)
	player.DuelLastTick = time.Now()

	sendDuelMenuMessage(player, partner.Name)
}

func sendDuelMenuMessage(player *actor.Player, partnerName string) {
	if player == nil {
		return
	}
	if sess := findSession(player); sess != nil {
		sendPacket(sess, protocol.SM_DUELMENU, []byte(partnerName))
	}
}

func handleDuelTry(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	targetName := strings.TrimSpace(trimNul(string(body)))

	if targetName == "" || targetName == player.Name {
		sendMessage(sess, protocol.SM_DUELTRY_FAIL, 0, 0, 0, 0)
		return
	}

	if !canDuel(player) {
		sendMessage(sess, protocol.SM_DUELTRY_FAIL, 0, 0, 0, 0)
		return
	}

	target := actor.FindPlayerByName(targetName)
	if target == nil || !target.Alive || target.MapName != player.MapName {
		sendMessage(sess, protocol.SM_DUELTRY_FAIL, 0, 0, 0, 0)
		return
	}

	if m := getMap(player.MapName); m != nil && m.Flag.SAFE {
		sendSystemMessage(sess, "安全区不能决斗")
		return
	}

	if target.DuelCreat != player {
		if !canDuel(target) {
			sendSystemMessage(sess, "对方当前无法决斗")
			return
		}
		if getDuelEngine().Find(player.Name, target.Name) != nil {
			startDuel(player, target)
			return
		}

		player.StartDuelCreat = player
		target.StartDuelCreat = player
		player.DuelLastTick = time.Now()
		target.DuelLastTick = time.Now()

		openDuelDlg(player, target)
		openDuelDlg(target, player)

		sendSystemMessage(sess, target.Name+" 接受了决斗请求")
		sendSystemMessageToPlayer(target, player.Name+" 向你发出了决斗请求")

		logger.Info("Duel requested",
			zap.String("from", player.Name),
			zap.String("to", target.Name),
		)
		return
	}

	startDuel(player, target)
}

// startDuel 在双方已确认后开启决斗，实际传送由脚本 @GotoDuelMap 处理。
func startDuel(player, target *actor.Player) {
	player.DuelCreat = target
	target.DuelCreat = player
	player.StartDuel = true
	target.StartDuel = true
	player.Dueling = true
	target.Dueling = true
	player.DuelLastTick = time.Now()
	target.DuelLastTick = time.Now()
}

func handleDuelAddItem(sess *network.GateSession, sd *SessionData, param uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	makeIndex := int32(param)
	itemName := strings.TrimSpace(trimNul(string(body)))

	if player.DuelCreat == nil || !player.Dueling || player.DuelOK {
		sendMessage(sess, protocol.SM_DUELADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	if len(player.DuelItemList) >= duel.MaxDuelItems {
		sendMessage(sess, protocol.SM_DUELADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	bagIdx := -1
	var bagItem *actor.TItem
	for i, it := range player.BagItems {
		if it == nil || it.MakeIndex != makeIndex {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		if itemName != "" && !strings.EqualFold(attr.Name, itemName) {
			continue
		}
		bagIdx = i
		bagItem = it
		break
	}

	if bagIdx < 0 || bagItem == nil {
		sendMessage(sess, protocol.SM_DUELADDITEM_FAIL, 0, 0, 0, 0)
		return
	}

	player.BagItems = append(player.BagItems[:bagIdx], player.BagItems[bagIdx+1:]...)
	player.DuelItemList = append(player.DuelItemList, bagItem)

	sendMessage(sess, protocol.SM_DUELADDITEM_OK, 0, 0, 0, 0)
	sendDuelItemToPartner(player, protocol.SM_DUELREMOTEADDITEM, bagItem)
}

func sendDuelItemToPartner(player *actor.Player, ident uint16, bagItem *actor.TItem) {
	if player.DuelCreat == nil || bagItem == nil {
		return
	}

	sess := findSession(player.DuelCreat)
	if sess == nil {
		return
	}

	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil {
		return
	}

	std := itemAttrToStdItemWith(attr, bagItem)

	clientItem := protocol.NewClientItem(std, bagItem.MakeIndex, bagItem.Dura, bagItem.DuraMax)

	msg := &protocol.TDefaultMessage{
		Ident:  ident,
		Recog:  player.ID,
		Series: 1,
	}
	data := msg.Pack()
	data = append(data, []byte(protocol.EncodeBuffer(clientItem.Pack()))...)
	sess.Send(network.EncodePacket(data))
}

func handleDuelDelItem(sess *network.GateSession, sd *SessionData, param uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	makeIndex := int32(param)
	itemName := strings.TrimSpace(trimNul(string(body)))

	if player.DuelCreat == nil || !player.Dueling || player.DuelCreat.DuelOK {
		sendMessage(sess, protocol.SM_DUELDELITEM_FAIL, 0, 0, 0, 0)
		return
	}

	idx := -1
	for i, it := range player.DuelItemList {
		if it == nil || it.MakeIndex != makeIndex {
			continue
		}
		if itemName != "" {
			attr := item.GetItemByIndex(int(it.Index))
			if attr == nil || !strings.EqualFold(attr.Name, itemName) {
				continue
			}
		}
		idx = i
		break
	}

	if idx < 0 {
		sendMessage(sess, protocol.SM_DUELDELITEM_FAIL, 0, 0, 0, 0)
		return
	}

	duelItem := player.DuelItemList[idx]
	player.DuelItemList = append(player.DuelItemList[:idx], player.DuelItemList[idx+1:]...)
	player.AddItem(duelItem)

	sendMessage(sess, protocol.SM_DUELDELITEM_OK, 0, 0, 0, 0)
	sendDuelItemToPartner(player, protocol.SM_DUELREMOTEDELITEM, duelItem)
}

func handleDuelChgGold(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	gold := int32(param)

	if player.DuelCreat == nil || !player.Dueling {
		return
	}

	if gold < 0 {
		sendMessage(sess, protocol.SM_DUELCHGGOLD_FAIL, uint16(player.DuelGold), uint16(player.Gold&0xFFFF), uint16((player.Gold>>16)&0xFFFF), 0)
		return
	}

	if player.DuelCreat.DuelOK || player.Gold+player.DuelGold < gold {
		sendMessage(sess, protocol.SM_DUELCHGGOLD_FAIL, uint16(player.DuelGold), uint16(player.Gold&0xFFFF), uint16((player.Gold>>16)&0xFFFF), 0)
		return
	}

	player.Gold = player.Gold + player.DuelGold - gold
	player.DuelGold = gold

	sendMessage(sess, protocol.SM_DUELCHGGOLD_OK, uint16(player.DuelGold), uint16(player.Gold&0xFFFF), uint16((player.Gold>>16)&0xFFFF), 0)

	if partnerSess := findSession(player.DuelCreat); partnerSess != nil {
		sendMessage(partnerSess, protocol.SM_DUELREMOTECHGGOLD, uint16(player.DuelGold), 0, 0, 0)
	}
}

func handleDuelEnd(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	player.DuelOK = true

	partner := player.DuelCreat
	if partner == nil {
		return
	}

	if !partner.DuelOK {
		sendSystemMessage(sess, "你已经确认决斗，等待对方确认")
		sendSystemMessageToPlayer(partner, player.Name+" 已经确认决斗")
		return
	}

	if time.Since(player.DuelLastTick) < duelOKInterval || time.Since(partner.DuelLastTick) < duelOKInterval {
		sendSystemMessage(sess, "确认决斗过快，请稍后重试")
		cancelDuel(player)
		return
	}

	owner, rival := player, partner
	if player.StartDuelCreat == partner {
		owner, rival = partner, player
	}

	engine := getDuelEngine()
	if !engine.Add(owner.Name, rival.Name, owner.DuelGold, rival.DuelGold) {
		cancelDuel(player)
		return
	}

	for _, it := range owner.DuelItemList {
		engine.AddItem(owner.Name, rival.Name, actor.ToUserItem(it))
	}
	for _, it := range rival.DuelItemList {
		engine.AddItem(owner.Name, rival.Name, actor.ToUserItem(it))
	}

	resetDuelState(player)
	resetDuelState(partner)

	player.DuelCreat = partner
	partner.DuelCreat = player
	player.StartDuel = true
	partner.StartDuel = true
	player.DuelLastTick = time.Now()
	partner.DuelLastTick = time.Now()

	sendMessage(sess, protocol.SM_DUELSUCCESS, 0, 0, 0, 0)
	if partnerSess := findSession(partner); partnerSess != nil {
		sendMessage(partnerSess, protocol.SM_DUELSUCCESS, 0, 0, 0, 0)
	}

	sendSystemMessage(sess, "决斗开始")
	sendSystemMessageToPlayer(partner, "决斗开始")

	logger.Info("Duel started",
		zap.String("owner", owner.Name),
		zap.String("rival", rival.Name),
	)
}

func handleDuelCancel(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}
	cancelDuel(sd.Player)
}

func cancelDuel(player *actor.Player) {
	if player == nil {
		return
	}

	returnDuelItems(player)

	partner := player.DuelCreat
	if player.Dueling && partner != nil {
		if partnerSess := findSession(partner); partnerSess != nil {
			sendMessage(partnerSess, protocol.SM_DUELCANCEL, 0, 0, 0, 0)
		}
		returnDuelItems(partner)
	}

	resetDuelState(player)
	resetDuelState(partner)

	if sess := findSession(player); sess != nil {
		sendMessage(sess, protocol.SM_DUELCANCEL, 0, 0, 0, 0)
	}
}

func returnDuelItems(player *actor.Player) {
	if player == nil {
		return
	}

	for _, it := range player.DuelItemList {
		if it != nil {
			player.AddItem(it)
		}
	}
	player.DuelItemList = nil

	player.Gold += player.DuelGold
	player.DuelGold = 0
	player.DuelOK = false
}

func resetDuelState(player *actor.Player) {
	if player == nil {
		return
	}
	player.Dueling = false
	player.StartDuel = false
	player.DuelCreat = nil
	player.StartDuelCreat = nil
	player.DuelItemList = nil
	player.DuelGold = 0
	player.DuelOK = false
	player.DuelLastTick = time.Now()
}

// duelDefeat 在玩家死亡时结算决斗：胜者获得双方押金与全部赌注物品。
func duelDefeat(loser, winner *actor.Player) bool {
	if loser == nil || winner == nil || loser == winner {
		return false
	}

	if loser.DuelCreat != winner && winner.DuelCreat != loser {
		return false
	}

	triggerDuelDefeat(loser)
	triggerDuelVictory(winner)

	if !getDuelEngine().Defeat(loser.Name, winner.Name) {
		resetDuelState(loser)
		resetDuelState(winner)
		return false
	}

	items, gold, ok := getDuelEngine().Settle(winner.Name)
	if ok {
		winner.Gold += gold
		for _, it := range items {
			if actorItem := actor.ToActorItem(it); actorItem != nil {
				winner.AddItem(actorItem)
			}
		}
		if sess := findSession(winner); sess != nil {
			sendGoldChanged(sess, winner.Gold)
			sendBagItems(sess, winner)
			sendSystemMessage(sess, "决斗胜利，获得押金与赌注物品")
		}
		if sess := findSession(loser); sess != nil {
			sendSystemMessage(sess, "决斗失败")
		}
	}

	resetDuelState(loser)
	resetDuelState(winner)
	return true
}
