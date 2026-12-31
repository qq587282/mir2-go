package main

import (
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/config"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/game/market"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

var sellEngine *market.SellEngine

func marketConfig() *config.MarketConfig {
	if cfg == nil {
		return nil
	}
	return &cfg.Market
}

func initMarketEngine() {
	mCfg := market.DefaultConfig()
	if cfgMarket := marketConfig(); cfgMarket != nil {
		if cfgMarket.TaxRate > 0 {
			mCfg.TaxRate = cfgMarket.TaxRate
		}
		if cfgMarket.MaxCount > 0 {
			mCfg.MaxCount = cfgMarket.MaxCount
		}
		if cfgMarket.DataDir != "" {
			mCfg.DataDir = cfgMarket.DataDir
		}
	}

	sellEngine = market.NewSellEngine(mCfg)
	if err := sellEngine.Load(); err != nil {
		logger.Warn("Failed to load sell-off data", zap.Error(err))
	}

	logger.Info("Sell-off engine initialized",
		zap.Int32("tax", mCfg.TaxRate),
		zap.Int("maxCount", mCfg.MaxCount),
		zap.Int("records", sellEngine.Count()),
	)
}

func saveMarketData() {
	if sellEngine == nil {
		return
	}
	if err := sellEngine.Save(); err != nil {
		logger.Warn("Failed to save sell-off data", zap.Error(err))
	}
}

func getSellEngine() *market.SellEngine {
	if sellEngine == nil {
		initMarketEngine()
	}
	return sellEngine
}

func makeLong(lo, hi uint16) int32 {
	return int32(uint32(lo) | uint32(hi)<<16)
}

func trimNul(s string) string {
	return strings.TrimRight(s, "\x00 ")
}

// handleSellOffGoodsList 处理集市寄售列表查询 (CM_SENDSELLOFFGOODSLIST)。
func handleSellOffGoodsList(sess *network.GateSession, sd *SessionData, listType int32, page uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	lt := int(listType)
	pg := int(page)
	itemName := strings.TrimSpace(decodeClientText(body))

	engine := getSellEngine()

	var (
		list  []*market.SellOffInfo
		pages int
	)

	switch lt {
	case market.ListTypeMine:
		list, pages = engine.ListByChar(sd.Player.Name, pg)
	case market.ListTypeSold:
		list, pages = engine.ListBySold(sd.Player.Name, pg)
	case market.ListTypeSearch:
		list, pages = engine.ListByItemName(itemName, pg)
	default:
		list, pages = engine.List(lt, pg)
	}

	data := encodeTextBody(string(buildSellItemList(list, sd.Player.Name)))
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SENDSELLOFFGOODSLIST,
		Recog: listType,
		Param: page,
		Tag:   uint16(pages),
	}
	packet := append(msg.Pack(), data...)
	sess.Send(network.EncodePacket(packet))

	logger.Debug("Sell-off goods list sent",
		zap.String("player", sd.Player.Name),
		zap.Int("type", lt),
		zap.Int("page", pg),
		zap.Int("pages", pages),
		zap.Int("count", len(list)),
	)
}

func buildSellItemList(list []*market.SellOffInfo, selfName string) []byte {
	var sb strings.Builder

	for _, info := range list {
		attr := item.GetItemByIndex(int(info.UserItem.Index))
		if attr == nil {
			continue
		}

		std := item.MakeStdItem(attr, info.UserItem)
		price := info.SellGold
		if info.CharName == selfName {
			price = -price
		}
		std.Price = price
		std.AddValue = info.UserItem.AddValue
		std.AddPoint = info.UserItem.AddPoint
		std.MaxDate = info.UserItem.MaxDate

		clientItem := protocol.NewClientItem(std, info.UserItem.MakeIndex, info.UserItem.Dura, info.UserItem.DuraMax)

		sellItem := &protocol.TClientSellItem{SellDateTime: protocol.DateTimeToDouble(info.SellDateTime)}
		sellItem.SetCharName(info.CharName)
		sellItem.SellItem = *clientItem

		sb.WriteString(protocol.EncodeBuffer(sellItem.Pack()))
		sb.WriteByte('/')
	}

	return []byte(sb.String())
}

// handleSellOffItem 处理物品上架 (CM_SENDSELLOFFITEM)。
func handleSellOffItem(sess *network.GateSession, sd *SessionData, recog int32, param, tag uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	makeIndex := makeLong(param, tag)
	text := strings.TrimSpace(decodeClientText(body))

	parts := strings.SplitN(text, "/", 2)
	sellGold := int32(0)
	itemName := ""
	if len(parts) == 2 {
		fmt.Sscanf(strings.TrimSpace(parts[0]), "%d", &sellGold)
		itemName = strings.TrimSpace(parts[1])
	} else {
		itemName = text
	}

	player := sd.Player

	var bagItem *actor.TItem
	bagIdx := -1
	for i, it := range player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			bagItem = it
			bagIdx = i
			break
		}
	}

	if bagItem == nil || bagIdx < 0 {
		sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_FAIL, market.AddFailSystem)
		return
	}

	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil {
		sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_FAIL, market.AddFailSystem)
		return
	}

	if itemName != "" && !strings.EqualFold(attr.Name, itemName) {
		sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_FAIL, market.AddFailForbidden)
		return
	}

	if !isSellOffItemAllowed(attr.Name) {
		sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_FAIL, market.AddFailForbidden)
		return
	}

	if sellGold <= 0 {
		sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_FAIL, market.AddFailDuration)
		return
	}

	userItem := actor.ToUserItem(bagItem)
	if userItem == nil {
		sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_FAIL, market.AddFailSystem)
		return
	}

	code := getSellEngine().Add(player.Name, userItem, sellGold)
	if code != market.AddOK {
		sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_FAIL, code)
		return
	}

	player.BagItems = append(player.BagItems[:bagIdx], player.BagItems[bagIdx+1:]...)

	sendSellOffResult(sess, protocol.SM_SENDUSERSELLOFFITEM_OK, market.AddOK)
	sendBagItems(sess, player)

	logger.Info("Item listed for sale",
		zap.String("player", player.Name),
		zap.String("item", attr.Name),
		zap.Int32("makeIndex", makeIndex),
		zap.Int32("price", sellGold),
	)
}

func sendSellOffResult(sess *network.GateSession, ident uint16, code int32) {
	sendMessage(sess, ident, 0, 0, 0, code)
}

// handleBuySellOffItem 处理购买寄售物品 (CM_SENDBUYSELLOFFITEM / CM_SENDQUERYSELLOFFITEM)。
func handleBuySellOffItem(sess *network.GateSession, sd *SessionData, ident uint16, recog int32, param, tag uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	makeIndex := makeLong(param, tag)
	itemName := strings.TrimSpace(decodeClientText(body))

	if ident == protocol.CM_SENDQUERYSELLOFFITEM {
		handleQuerySellOffDetail(sess, sd, itemName, uint16(recog), int(tag))
		return
	}

	engine := getSellEngine()
	info := engine.Find(makeIndex, itemName)
	if info == nil {
		sendBuySellOffResult(sess, 1)
		return
	}

	if len(player.BagItems) >= protocol.MAXBAGITEM {
		sendBuySellOffResult(sess, 2)
		return
	}

	if info.CharName == player.Name {
		if !engine.Delete(player.Name, makeIndex) {
			sendBuySellResult(sess, protocol.SM_SENDBUYSELLOFFITEM_FAIL, 1, 0)
			return
		}
		actorItem := actor.ToActorItem(info.UserItem)
		if actorItem != nil {
			player.AddItem(actorItem)
			sendItemUpdate(sess, actorItem)
		}
		sendBuySellResult(sess, protocol.SM_SENDBUYSELLOFFITEM_OK, 0, player.Gold)
		return
	}

	if info.SellGold <= 0 || player.Gold < info.SellGold {
		sendBuySellResult(sess, protocol.SM_SENDBUYSELLOFFITEM_FAIL, 3, 0)
		return
	}

	attr := item.GetItemByIndex(int(info.UserItem.Index))
	if attr == nil {
		sendBuySellResult(sess, protocol.SM_SENDBUYSELLOFFITEM_FAIL, 1, 0)
		return
	}

	price := info.SellGold
	seller := info.CharName

	actorItem := actor.ToActorItem(info.UserItem)

	if !engine.MoveToSold(info) {
		sendBuySellResult(sess, protocol.SM_SENDBUYSELLOFFITEM_FAIL, 1, 0)
		return
	}

	player.Gold -= price
	if actorItem != nil {
		player.AddItem(actorItem)
		sendItemUpdate(sess, actorItem)
	}
	sendGoldChanged(sess, player.Gold)

	if buyer := actor.FindPlayerByName(seller); buyer != nil {
		sendSystemMessageToPlayer(buyer, fmt.Sprintf("%s 购买了你的 %s", player.Name, attr.Name))
	}

	sendBuySellResult(sess, protocol.SM_SENDBUYSELLOFFITEM_OK, 0, player.Gold)

	logger.Info("Sell-off item bought",
		zap.String("buyer", player.Name),
		zap.String("seller", seller),
		zap.String("item", attr.Name),
		zap.Int32("price", price),
	)
}

func handleQuerySellOffDetail(sess *network.GateSession, sd *SessionData, itemName string, npcID uint16, page int) {
	player := sd.Player
	list, _ := getSellEngine().ListByItemName(itemName, page)

	var sb strings.Builder
	for _, info := range list {
		attr := item.GetItemByIndex(int(info.UserItem.Index))
		if attr == nil {
			continue
		}

		std := item.MakeStdItem(attr, info.UserItem)
		price := info.SellGold
		if info.CharName == player.Name {
			price = -price
		}
		std.Price = price
		std.AddValue = info.UserItem.AddValue
		std.AddPoint = info.UserItem.AddPoint
		std.MaxDate = info.UserItem.MaxDate

		clientItem := protocol.NewClientItem(std, info.UserItem.MakeIndex, info.UserItem.Dura, info.UserItem.DuraMax)
		sb.WriteString(protocol.EncodeBuffer(clientItem.Pack()))
		sb.WriteByte('/')
	}

	sendPacketWithSeries(sess, protocol.CM_SENDSELLOFFITEMLIST, 0, npcID, uint16(len(list)), []byte(sb.String()))
}

func sendBuySellOffResult(sess *network.GateSession, code int32) {
	sendBuySellResult(sess, protocol.SM_SENDBUYSELLOFFITEM_FAIL, code, 0)
}

func sendBuySellResult(sess *network.GateSession, ident uint16, code int32, gold int32) {
	sendMessage(sess, ident, 0, 0, 0, code)
}

// handleGetSellItemGold 取回已售出物品的金币 (CM_SENDGETSELLITEMGOLD)。
func handleGetSellItemGold(sess *network.GateSession, sd *SessionData, param, tag uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	makeIndex := makeLong(param, tag)
	player := sd.Player

	gold, tax, ok := getSellEngine().TakeGold(player.Name, makeIndex)
	if !ok {
		sendSystemMessage(sess, "没有可领取的金币")
		return
	}

	player.Gold += gold
	sendGoldChanged(sess, player.Gold)

	sendSystemMessage(sess, fmt.Sprintf("取回金币: %d (税金: %d)", gold, tax))

	logger.Info("Sell-off gold taken",
		zap.String("player", player.Name),
		zap.Int32("makeIndex", makeIndex),
		zap.Int32("gold", gold),
		zap.Int32("tax", tax),
	)
}

// handleChangeItem 处理 CM_SENDCHANGEITEM：检验物品并进入脚本 @ChangeItems 流程。
func handleChangeItem(sess *network.GateSession, sd *SessionData, recog int32, param, tag uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	player := sd.Player
	makeIndex := makeLong(param, tag)
	itemName := strings.TrimSpace(decodeClientText(body))

	var bagItem *actor.TItem
	for _, it := range player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			bagItem = it
			break
		}
	}
	if bagItem == nil {
		sendMessage(sess, protocol.SM_SENDCHANGEITEM_FAIL, 0, 0, 0, 0)
		return
	}
	attr := item.GetItemByIndex(int(bagItem.Index))
	if attr == nil || (itemName != "" && !strings.EqualFold(attr.Name, itemName)) {
		sendMessage(sess, protocol.SM_SENDCHANGEITEM_FAIL, 0, 0, 0, 0)
		return
	}

	np := NpcMgr.GetNPC(recog)
	if np == nil {
		sendMessage(sess, protocol.SM_SENDCHANGEITEM_FAIL, 0, 0, 0, 0)
		return
	}
	script := loadNPCScript(npcScriptPath(np))
	if script == nil {
		sendMessage(sess, protocol.SM_SENDCHANGEITEM_FAIL, 0, 0, 0, 0)
		return
	}
	if _, ok := script.Labels["ChangeItems"]; !ok {
		sendMessage(sess, protocol.SM_SENDCHANGEITEM_FAIL, 0, 0, 0, 0)
		return
	}

	sd.NPC = np
	runNPCScript(sess, sd, script, "@ChangeItems")
}

func sendPacketWithSeries(sess *network.GateSession, ident, param, tag, series uint16, body []byte) {
	msg := &protocol.TDefaultMessage{
		Ident:  ident,
		Param:  param,
		Tag:    tag,
		Series: series,
	}

	data := msg.Pack()
	if len(body) > 0 {
		data = append(data, body...)
	}
	sess.Send(network.EncodePacket(data))
}
