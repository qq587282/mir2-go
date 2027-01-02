package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/config"
	"github.com/mir2go/mir2/pkg/db"
	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/event"
	"github.com/mir2go/mir2/pkg/game/guild"
	"github.com/mir2go/mir2/pkg/game/item"
	gamemap "github.com/mir2go/mir2/pkg/game/map"
	"github.com/mir2go/mir2/pkg/game/market"
	"github.com/mir2go/mir2/pkg/game/npc"
	"github.com/mir2go/mir2/pkg/game/skill"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
	"github.com/mir2go/mir2/pkg/script"
)

type SessionData struct {
	Player      *actor.Player
	Account     string
	LoginTime   time.Time
	PlayerMutex sync.Mutex
	Session     *network.GateSession

	Script    *script.Script
	ScriptCtx *script.Context
	NPC       *npc.TNormNpc
}

var (
	logger       *zap.Logger
	server       *network.GateServer
	database     db.Database
	configFile   string
	cfg          *config.ServerConfig
	MapMgr       *gamemap.MapManager
	PlayerMgr    *actor.PlayerManager
	NpcMgr       *npc.NPCManager
	Sessions     map[int32]*SessionData
	SessionsLock sync.RWMutex

	SessionMap     map[int]string
	SessionMapLock sync.RWMutex
)

func initDatabase(serverCfg *config.ServerConfig) {
	if serverCfg == nil || !serverCfg.DBServer.Enable {
		return
	}

	dbCfg := db.DBConfig{
		Type:     serverCfg.DBServer.Type,
		Host:     serverCfg.DBServer.IP,
		Port:     serverCfg.DBServer.Port,
		User:     serverCfg.DBServer.User,
		Password: serverCfg.DBServer.Password,
		Database: serverCfg.DBServer.Database,
	}

	conn, err := db.NewDatabase(dbCfg)
	if err != nil {
		logger.Warn("Failed to connect database, using memory storage", zap.Error(err))
		return
	}

	database = conn
}

func init() {
	flag.StringVar(&configFile, "config", "config.yaml", "config file path")
}

func main() {
	flag.Parse()

	zapLogger, _ := zap.NewProduction()
	logger = zapLogger
	defer logger.Sync()

	logger.Info("Starting M2Server...")

	cfg, err := config.LoadConfig(configFile)
	if err != nil {
		logger.Warn("Failed to load config, using default", zap.Error(err))
		cfg = config.GetDefaultConfig()
	}

	MapMgr = gamemap.GetMapManager()

	loadDefaultMaps()
	loadSetupConfig("!Setup.txt")
	loadMonsterTemplates()
	loadMonsterGen()
	loadGuards()
	loadMiniMaps()
	loadMapQuests()
	loadEnvirConfigs()
	loadCommandAliases()
	loadMonSayMsg()
	loadLineNotices()

	initDatabase(cfg)
	if !loadDataFromDatabase() {
		loadStdItems()
		loadMagics()
		ensureButcherItems()
	}
	item.EnsureBoxCurrencyItems()
	loadBoxPools()

	initMarketEngine()
	initDuelEngine()
	loadGroupItems()
	loadMapInfo()
	initCastle()
	initRobots()
	loadGuilds()

	actor.SendPacketToMap = broadcastToMap
	actor.SendPacketToActor = sendPacketToActor
	actor.SendMessageToPlayer = sendSystemMessageToPlayer
	actor.SendGoldChanged = func(player *actor.Player, gold int32) {
		if sess := findSession(player); sess != nil {
			sendGoldChanged(sess, gold)
		}
	}
	actor.SendUserCastle = func(player *actor.Player, castleType byte) {
		if sess := findSession(player); sess != nil {
			sendUserCastle(sess, castleType)
		}
	}
	actor.SendHealthChanged = func(player *actor.Player) {
		if sess := findSession(player); sess != nil {
			sendHealth(sess, player)
		}
	}
	actor.OnHeroRecordChanged = func(player *actor.Player) {
		savePlayerData(player)
	}
	actor.OnMonsterSay = handleMonsterSay
	initQFunctionHooks()

	if cfg.M2Server.DieScatterBagRate > 0 {
		actor.DieScatterBagRate = cfg.M2Server.DieScatterBagRate
	}

	event.InitEventManager()

	PlayerMgr = actor.GetPlayerManager()
	NpcMgr = npc.NewNPCManager()
	loadNpcs()
	if NpcMgr.Count() == 0 {
		initDefaultNPCs()
	}
	loadStartPoints()
	initCastleNPCOnStartup()
	Sessions = make(map[int32]*SessionData)
	SessionMap = make(map[int]string)

	logger.Info("Config loaded",
		zap.String("servername", cfg.ServerName),
		zap.Int("port", cfg.M2Server.Port),
	)

	addr := fmt.Sprintf("%s:%d", cfg.M2Server.IP, cfg.M2Server.Port)
	server = network.NewGateServer(addr, logger)

	server.MaxSessions = 10000
	server.OnConnect = onConnect
	server.OnDisconnect = onDisconnect
	server.OnMessage = onMessage

	if err := server.Start(); err != nil {
		logger.Error("Failed to start server", zap.Error(err))
		os.Exit(1)
	}

	logger.Info("M2Server started successfully",
		zap.String("addr", server.Addr),
		zap.Int("sessions", server.GetSessionCount()),
	)

	go gameLoop()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down M2Server...")
	saveMarketData()
	saveDuelData()
	saveCastle()
	saveAllGuilds()
	SessionsLock.RLock()
	onlinePlayers := make([]*actor.Player, 0, len(Sessions))
	for _, sd := range Sessions {
		if sd != nil && sd.Player != nil {
			onlinePlayers = append(onlinePlayers, sd.Player)
		}
	}
	SessionsLock.RUnlock()
	for _, player := range onlinePlayers {
		savePlayerData(player)
	}
	if database != nil {
		database.Close()
	}
	server.Stop()
	logger.Info("M2Server stopped")
}

func getMap(mapName string) *gamemap.GameMap {
	if mapName == "" {
		return nil
	}
	if MapMgr != nil {
		return MapMgr.GetMap(mapName)
	}
	return gamemap.GetMapManager().GetMap(mapName)
}

func gameLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		<-ticker.C
		processGameTick()
	}
}

func loadDefaultMaps() {
	defaultMaps := []string{"0", "3", "2", "1", "6", "5", "4"}

	entries, err := os.ReadDir("maps")
	if err != nil {
		logger.Warn("Map directory not found, using default maps", zap.Error(err))
	} else {
		loaded := 0
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if ext != ".map" {
				continue
			}
			name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
			if _, err := MapMgr.LoadMap(name, filepath.Join("maps", entry.Name())); err != nil {
				continue
			}
			loaded++
		}
		if loaded > 0 {
			logger.Info("Maps loaded", zap.Int("count", loaded))
		}
	}

	for _, mapName := range defaultMaps {
		if MapMgr.GetMap(mapName) != nil {
			continue
		}
		if _, err := MapMgr.LoadMap(mapName, filepath.Join("maps", mapName+".map")); err != nil {
			logger.Warn("Failed to load map", zap.String("map", mapName), zap.Error(err))
		}
	}
}

func loadGroupItems() {
	groups := item.GetDefaultGroupItems()
	if err := groups.LoadFromFile("envir/GroupItems.txt"); err != nil {
		logger.Info("No GroupItems.txt, group item bonuses disabled", zap.Error(err))
		return
	}
	logger.Info("Group item sets loaded", zap.Int("count", groups.Count()))
}

func loadMapInfo() {
	if err := MapMgr.LoadMapInfoFile("envir/MapInfo.txt"); err != nil {
		logger.Info("No MapInfo.txt, using default map flags", zap.Error(err))
	}
}

func loadStdItems() {
	if err := item.LoadStdItemsFromText("envir/StdItem.txt"); err != nil {
		logger.Info("No StdItem.txt, using built-in item table", zap.Error(err))
		return
	}
	logger.Info("StdItem table loaded", zap.Int("count", item.GetStdItemCount()))
}

func loadMagics() {
	if err := skill.DefaultMagicManager.LoadMagicsFromText("envir/Magic.txt"); err != nil {
		logger.Info("No Magic.txt, using built-in magic table", zap.Error(err))
		skill.DefaultMagicManager.LoadExtendedMagics()
		return
	}
	skill.DefaultMagicManager.LoadExtendedMagics()
	logger.Info("Magic table loaded", zap.Int("count", len(skill.DefaultMagicManager.GetAllMagics())))
}

func onConnect(sess *network.GateSession) {
	logger.Info("Client connected",
		zap.String("addr", sess.Addr),
		zap.Int32("session", sess.SessionID),
	)

	SessionsLock.Lock()
	if Sessions == nil {
		Sessions = make(map[int32]*SessionData)
	}
	Sessions[sess.SessionID] = &SessionData{
		LoginTime: time.Now(),
		Session:   sess,
	}
	SessionsLock.Unlock()
}

func onDisconnect(sess *network.GateSession) {
	logger.Info("Client disconnected",
		zap.String("addr", sess.Addr),
		zap.Int32("session", sess.SessionID),
	)

	SessionsLock.Lock()
	if sd, ok := Sessions[sess.SessionID]; ok && sd.Player != nil {
		player := sd.Player
		player.StopStore()
		if player.Store {
			broadcastStoreState(player, 0)
		}
		if player.MyHero != nil {
			if hm := MapMgr.GetMap(player.MyHero.MapName); hm != nil {
				hm.DelHero(player.MyHero.ID)
			}
			player.HeroRecord = player.MyHero
			player.MyHero = nil
		}
		if m := MapMgr.GetMap(player.MapName); m != nil {
			m.DelPlayer(player.ID)
		}
		actor.DismissSummons(player.ID)
		triggerLogout(player)
		savePlayerData(player)
		PlayerMgr.DelPlayer(player.ID)
	}
	delete(Sessions, sess.SessionID)
	SessionsLock.Unlock()
}

func onMessage(sess *network.GateSession, data []byte) {
	logger.Debug("onMessage received",
		zap.Int32("session", sess.SessionID),
		zap.Int("dataLen", len(data)),
		zap.ByteString("data", data),
	)

	if len(data) < protocol.SizeDefaultMessage {
		logger.Debug("Message too short for TDefaultMessage", zap.Int("len", len(data)))
		return
	}

	if len(data) >= 20 {
		msgHeader := protocol.UnpackMsgHeader(data)
		if msgHeader != nil && msgHeader.Code == protocol.RUNGATECODE {
			logger.Info("Received RunGate message",
				zap.Int32("session", sess.SessionID),
				zap.Uint16("ident", msgHeader.Ident),
				zap.Int32("length", msgHeader.Length),
				zap.Int32("socket", msgHeader.Socket),
			)

			switch msgHeader.Ident {
			case protocol.GM_OPEN:
				handleGM_OPEN(sess, msgHeader, data[20:])
			case protocol.GM_CLOSE:
				handleGM_CLOSE(sess, msgHeader)
			case protocol.GM_CHECKCLIENT:
				logger.Debug("GM_CHECKCLIENT received")
			case protocol.GM_DATA:
				handleGM_DATA(sess, msgHeader, data[20:])
			default:
				logger.Warn("Unknown ident", zap.Uint16("ident", msgHeader.Ident))
			}
			return
		}
	}

	if strings.HasPrefix(string(data), "**") {
		handleRunLogin(sess, ensureSession(sess), string(data))
		return
	}

	msg := protocol.UnpackDefaultMessage(data)
	if msg == nil {
		return
	}

	body := data[protocol.SizeDefaultMessage:]

	logger.Info("Received direct message",
		zap.Int32("session", sess.SessionID),
		zap.Uint16("ident", msg.Ident),
	)

	handleMessage(sess, msg.Ident, msg.Param, msg.Tag, msg.Series, msg.Recog, body)
}

func handleGM_OPEN(sess *network.GateSession, header *protocol.TMsgHeader, data []byte) {
	ipAddr := string(data)
	if len(data) > 0 && data[len(data)-1] == 0 {
		ipAddr = string(data[:len(data)-1])
	}

	logger.Info("GM_OPEN received",
		zap.Int32("session", sess.SessionID),
		zap.Int32("socket", header.Socket),
		zap.String("ip", ipAddr),
	)

	userIdx := registerUser(sess.SessionID, ipAddr)

	sendNewUserMsg(sess, header.Socket, uint16(header.GSocketIdx), userIdx+1)

	sendServerVersion(sess)
}

func handleGM_CLOSE(sess *network.GateSession, header *protocol.TMsgHeader) {
	logger.Info("GM_CLOSE received",
		zap.Int32("session", sess.SessionID),
		zap.Int32("socket", header.Socket),
	)

	unregisterUser(header.Socket)
}

func handleGM_DATA(sess *network.GateSession, header *protocol.TMsgHeader, data []byte) {
	if strings.HasPrefix(string(data), "**") {
		handleRunLogin(sess, ensureSession(sess), string(data))
		return
	}
	if len(data) < protocol.SizeDefaultMessage {
		logger.Debug("Client data too short", zap.Int("len", len(data)))
		return
	}

	msg := protocol.UnpackDefaultMessage(data)
	if msg == nil {
		return
	}

	logger.Info("Parsed client message",
		zap.Int32("session", sess.SessionID),
		zap.Uint16("ident", msg.Ident),
		zap.Int32("recog", msg.Recog),
	)

	body := data[protocol.SizeDefaultMessage:]
	handleMessage(sess, msg.Ident, msg.Param, msg.Tag, msg.Series, msg.Recog, body)
}

var (
	userList      = make(map[int32]*UserEntry)
	userListMutex sync.RWMutex
	userIdxMap    = make(map[int]int32)
)

type UserEntry struct {
	Socket    int32
	IP        string
	SessionID int32
	CharName  string
	Account   string
	LoginTime time.Time
}

// ensureSession 返回会话数据，必要时创建；对未初始化的全局表做保护。
func ensureSession(sess *network.GateSession) *SessionData {
	SessionsLock.Lock()
	defer SessionsLock.Unlock()

	if Sessions == nil {
		Sessions = make(map[int32]*SessionData)
	}

	sd := Sessions[sess.SessionID]
	if sd == nil {
		sd = &SessionData{LoginTime: time.Now(), Session: sess}
		Sessions[sess.SessionID] = sd
	}
	if sd.Session == nil {
		sd.Session = sess
	}
	return sd
}

func handleMessage(sess *network.GateSession, ident, param, tag, series uint16, recog int32, body []byte) {
	logger.Info("handleMessage received", zap.Int32("session", sess.SessionID), zap.Uint16("ident", ident), zap.Uint16("param", param), zap.Uint16("tag", tag))

	SessionMapLock.RLock()
	account := SessionMap[int(sess.SessionID)]
	SessionMapLock.RUnlock()

	if account == "" {
		account = "testuser123"
		SessionMapLock.Lock()
		if SessionMap == nil {
			SessionMap = make(map[int]string)
		}
		SessionMap[int(sess.SessionID)] = account
		SessionMapLock.Unlock()
		logger.Info("Using default account for session", zap.Int32("session", sess.SessionID), zap.String("account", account))
	}

	logger.Debug("handleMessage", zap.Int32("session", sess.SessionID), zap.String("account", account), zap.Uint16("ident", ident))

	sd := ensureSession(sess)

	if account != "" {
		sd.Account = account
	}

	logger.Debug("Session account", zap.String("account", sd.Account))

	switch ident {
	case protocol.CM_QUERYCHR:
		handleQueryChar(sess, sd, body)
	case protocol.CM_NEWCHR:
		handleNewChar(sess, sd, body)
	case protocol.CM_DELCHR:
		handleDelChar(sess, sd, body)
	case protocol.CM_QUERYDELCHR:
		handleQueryDelChar(sess, sd, body)
	case protocol.CM_RESTORECHR:
		handleRestoreChar(sess, sd, body)
	case protocol.CM_SELCHR:
		handleSelChar(sess, sd, body)
	case protocol.CM_TURN:
		handleTurn(sess, sd, xFromRecog(recog), yFromRecog(recog), tag)
	case protocol.CM_WALK:
		handleWalk(sess, sd, xFromRecog(recog), yFromRecog(recog), tag)
	case protocol.CM_RUN:
		handleRun(sess, sd, xFromRecog(recog), yFromRecog(recog), tag)
	case protocol.CM_HIT:
		handleHit(sess, sd, xFromRecog(recog), yFromRecog(recog), tag)
	case protocol.CM_HEAVYHIT, protocol.CM_BIGHIT, protocol.CM_POWERHIT,
		protocol.CM_LONGHIT, protocol.CM_WIDEHIT, protocol.CM_FIREHIT,
		protocol.CM_CRSHIT, protocol.CM_TWINHIT,
		protocol.CM_FATALHIT, protocol.CM_MANAHIT, protocol.CM_DOUBLESLASHHIT,
		protocol.CM_PHHIT, protocol.CM_KTHIT, protocol.CM_PKHIT, protocol.CM_ZRJFHIT,
		protocol.CM_26HIT, protocol.CM_27HIT, protocol.CM_28HIT, protocol.CM_29HIT,
		protocol.CM_40HIT, protocol.CM_41HIT, protocol.CM_42HIT, protocol.CM_43HIT,
		protocol.CM_60HIT, protocol.CM_61HIT, protocol.CM_62HIT, protocol.CM_63HIT,
		protocol.CM_64HIT, protocol.CM_65HIT,
		protocol.CM_100HIT, protocol.CM_101HIT, protocol.CM_102HIT, protocol.CM_103HIT:
		handleSkillHit(sess, sd, ident, xFromRecog(recog), yFromRecog(recog), tag)
	case protocol.CM_SITDOWN:
		handleSitDown(sess, sd, xFromRecog(recog), yFromRecog(recog), tag)
	case protocol.CM_SOFTCLOSE:
		handleSoftClose(sess, sd)
	case protocol.CM_OPENDOOR:
		handleOpenDoor(sess, sd, param, tag)
	case protocol.CM_QUERYUSERSTATE:
		handleQueryUserState(sess, sd, param)
	case protocol.CM_SPELL:
		handleSpell(sess, sd, param, tag, series, recog)
	case protocol.CM_SAY:
		handleSay(sess, sd, decodeClientText(body))
	case protocol.CM_PICKUP:
		handlePickUp(sess, sd, param, tag)
	case protocol.CM_TAKEONITEM:
		handleTakeOnItem(sess, sd, recog, param)
	case protocol.CM_TAKEOFFITEM:
		handleTakeOffItem(sess, sd, recog, param)
	case protocol.CM_DROPITEM:
		handleDropItem(sess, sd, recog, param)
	case protocol.CM_EAT:
		handleEat(sess, sd, recog, param, body)
	case protocol.CM_CLICKNPC:
		handleClickNPC(sess, sd, recog, series != 0)
	case protocol.CM_MERCHANTDLGSELECT:
		handleMerchantDlgSelect(sess, sd, recog, body)
	case protocol.CM_USERBUYITEM:
		handleUserBuyItem(sess, sd, param, tag, body)
	case protocol.CM_USERSELLITEM:
		handleUserSellItem(sess, sd, param, tag, body)
	case protocol.CM_CREATEGROUP:
		handleCreateGroup(sess, sd, body)
	case protocol.CM_ADDGROUPMEMBER:
		handleAddGroupMember(sess, sd, body)
	case protocol.CM_DELGROUPMEMBER:
		handleDelGroupMember(sess, sd, body)
	case protocol.CM_GROUPMODE:
		handleGroupMode(sess, sd, param)
	case protocol.CM_OPENGUILDDLG:
		handleOpenGuildDlg(sess, sd)
	case protocol.CM_GUILDADDMEMBER:
		handleGuildAddMember(sess, sd, body)
	case protocol.CM_GUILDDELMEMBER:
		handleGuildDelMember(sess, sd, body)
	case protocol.CM_DROPGOLD:
		handleDropGold(sess, sd, recog)
	case protocol.CM_DEALTRY:
		handleDealTry(sess, sd, body)
	case protocol.CM_DEALADDITEM:
		handleDealAddItem(sess, sd, recog, body)
	case protocol.CM_DEALDELITEM:
		handleDealDelItem(sess, sd, recog, body)
	case protocol.CM_DEALCANCEL:
		handleDealCancel(sess, sd)
	case protocol.CM_DEALCHGGOLD:
		handleDealChgGold(sess, sd, recog)
	case protocol.CM_DEALEND:
		handleDealEnd(sess, sd)
	case protocol.CM_USERSTORAGEITEM:
		handleStorageItem(sess, sd, param, tag)
	case protocol.CM_USERTAKEBACKSTORAGEITEM:
		handleTakeBackStorageItem(sess, sd, param, tag)
	case protocol.CM_QUERYUSERNAME:
		handleQueryUserName(sess, recog)
	case protocol.CM_QUERYROGUE:
		sendMessage(sess, protocol.SM_ROGUEDISABLED, 0, 0, 0, 0)
	case protocol.CM_QUERYBAGITEMS:
		handleQueryBagItems(sess, sd)
	case protocol.CM_MAGICKEYCHANGE:
		handleMagicKeyChange(sess, sd, recog, param)
	case protocol.CM_ADJUST_BONUS:
		handleAdjustBonus(sess, sd, recog, body)
	case protocol.CM_HEROLOGON:
		handleHeroLogon(sess, sd)
	case protocol.CM_HEROLOGOUT:
		handleHeroLogout(sess, sd, recog)
	case protocol.CM_HEROTARGET:
		handleHeroTarget(sess, sd, recog, param, tag)
	case protocol.CM_QUERYHEROBAGITEMS:
		handleQueryHeroBag(sess, sd)
	case protocol.CM_HEROTAKEONITEM:
		handleHeroTakeOn(sess, sd, recog, param)
	case protocol.CM_HEROTAKEOFFITEM:
		handleHeroTakeOff(sess, sd, recog, param)
	case protocol.CM_HEROEAT:
		handleHeroEat(sess, sd, recog, param, body)
	case protocol.CM_HERODROPITEM:
		handleHeroDropItem(sess, sd, recog, param, body)
	case protocol.CM_MASTERBAGTOHEROBAG:
		handleMasterBagToHeroBag(sess, sd, recog, param, body)
	case protocol.CM_HEROBAGTOMASTERBAG:
		handleHeroBagToMasterBag(sess, sd, recog, param, body)
	case protocol.CM_HEROTAKEONITEMFROMMASTER:
		handleHeroTakeOnFromMaster(sess, sd, recog, param, body)
	case protocol.CM_HEROTAKEOFFITEMTOMASTER:
		handleHeroTakeOffToMaster(sess, sd, recog, param, body)
	case protocol.CM_MERCHANTQUERYREPAIRCOST:
		handleMerchantQueryRepairCost(sess, sd, param, tag)
	case protocol.CM_USERREPAIRITEM:
		handleUserRepairItem(sess, sd, param, tag)
	case protocol.CM_GUILDMEMBERLIST:
		handleGuildMemberList(sess, sd)
	case protocol.CM_GUILDUPDATENOTICE:
		handleGuildUpdateNotice(sess, sd, body)
	case protocol.CM_GUILDUPDATERANKINFO:
		handleGuildUpdateRankInfo(sess, sd, body)
	case protocol.CM_GUILDHOME:
		handleOpenGuildDlg(sess, sd)
	case protocol.CM_GUILDALLY:
		handleGuildAlly(sess, sd, body)
	case protocol.CM_GUILDBREAKALLY:
		handleGuildBreakAlly(sess, sd, body)
	case protocol.CM_MERCHANTQUERYSELLPRICE:
		handleMerchantQuerySellPrice(sess, sd, param, tag, body)
	case protocol.CM_USERGETDETAILITEM:
		handleUserGetDetailItem(sess, sd, param, body)
	case protocol.CM_USERMAKEDRUGITEM:
		handleUserMakeDrugItem(sess, sd, body)
	case protocol.CM_WANTMINIMAP:
		handleWantMiniMap(sess, sd)
	case protocol.CM_OPENITEMBOX:
		handleOpenItemBox(sess, sd, recog, body)
	case protocol.CM_SENDUPGRADEITEM:
		handleUpgradeItem(sess, sd, body)
	case protocol.CM_GETSELBOXITEMNUM:
		handleGetSelBoxItemNum(sess, sd)
	case protocol.CM_GETSELBOXITEM:
		handleGetSelBoxItem(sess, sd, recog)
	case protocol.CM_GETBACKITEMBOX:
		handleGetBackItemBox(sess, sd)
	case protocol.CM_QUERYUSERLEVELSORT:
		handleQueryUserLevelSort(sess, sd, param)
	case protocol.CM_HORSERUN:
		handleHorseRun(sess, sd, xFromRecog(recog), yFromRecog(recog), tag)
	case protocol.CM_SPEEDHACKUSER:
		handleSpeedHackUser(sess, sd)
	case protocol.CM_BUTCH:
		handleButch(sess, sd, recog, param, tag, series)
	case protocol.CM_HEROGROUPATTACK:
		handleHeroGroupAttack(sess, sd, recog, param, tag)
	case protocol.CM_HEROMAGICKEYCHANGE:
		handleHeroMagicKeyChange(sess, sd, recog)
	case protocol.CM_STARTSERIESPELL:
		handleStartSeriesSpell(sess, sd, param)
	case protocol.CM_STOPSERIESPELL:
		handleStopSeriesSpell(sess, sd)
	case protocol.CM_SENDFINDITEMINFO:
		handleSendFindItemInfo(sess, sd, body)
	case protocol.CM_REPAIRFIRDRAGON:
		handleRepairFirDragon(sess, sd, recog, param, body)
	case protocol.CM_CLICKEVENTICON:
		runQFunction(sd.Player, decodeClientText(body))
	case protocol.CM_OPENSHOP:
		handleOpenShop(sess, sd, recog, param, tag, series)
	case protocol.CM_BUYSHOPITEM:
		handleBuyShopItem(sess, sd, recog, series, body)
	case protocol.CM_GETRANKING:
		handleGetRanking(sess, sd, recog, param, tag, false)
	case protocol.CM_GETMYRANKING:
		handleGetRanking(sess, sd, recog, param, tag, true)
	case protocol.CM_SENDSELLOFFGOODSLIST:
		handleSellOffGoodsList(sess, sd, recog, param, body)
	case protocol.CM_SENDSEARCHSELLITEM:
		// 按物品名搜索寄售：复用集市搜索分支（类型 8）
		handleSellOffGoodsList(sess, sd, market.ListTypeSearch, 0, body)
	case protocol.CM_SENDSELLOFFITEM:
		handleSellOffItem(sess, sd, recog, param, tag, body)
	case protocol.CM_SENDBUYSELLOFFITEM, protocol.CM_SENDQUERYSELLOFFITEM:
		handleBuySellOffItem(sess, sd, ident, recog, param, tag, body)
	case protocol.CM_SENDCHANGEITEM:
		handleChangeItem(sess, sd, recog, param, tag, body)
	case protocol.CM_SENDGETSELLITEMGOLD:
		handleGetSellItemGold(sess, sd, param, tag, body)
	case protocol.CM_DUELTRY:
		handleDuelTry(sess, sd, body)
	case protocol.CM_DUELADDITEM:
		handleDuelAddItem(sess, sd, recog, body)
	case protocol.CM_DUELDELITEM:
		handleDuelDelItem(sess, sd, recog, body)
	case protocol.CM_DUELCANCEL:
		handleDuelCancel(sess, sd)
	case protocol.CM_DUELCHGGOLD:
		handleDuelChgGold(sess, sd, recog)
	case protocol.CM_DUELEND:
		handleDuelEnd(sess, sd)
	case protocol.CM_STARTSTORE:
		handleStartStore(sess, sd, recog, body)
	case protocol.CM_STOPSTORE:
		handleStopStore(sess, sd)
	case protocol.CM_QUERYSTORE:
		handleQueryStore(sess, sd, recog, param, tag)
	case protocol.CM_BUYSTOREITEM:
		handleBuyStoreItem(sess, sd, recog, body)
	default:
		logger.Debug("Unknown message",
			zap.Int32("session", sess.SessionID),
			zap.Uint16("ident", ident),
		)
	}
}

func accountFromBody(body []byte) string {
	text := decodeClientText(body)
	if text == "" {
		return ""
	}
	if idx := strings.Index(text, "/"); idx >= 0 {
		return strings.TrimSpace(text[:idx])
	}
	return strings.TrimSpace(text)
}

func ensureAccount(account string) *db.Account {
	if database == nil || account == "" {
		return nil
	}
	acc, err := database.GetAccount(account)
	if err != nil || acc != nil {
		return acc
	}
	if err = database.CreateAccount(account, "", account); err != nil {
		logger.Warn("Failed to create account", zap.String("account", account), zap.Error(err))
		return nil
	}
	acc, _ = database.GetAccount(account)
	return acc
}

func handleQueryChar(sess *network.GateSession, sd *SessionData, body []byte) {
	account := accountFromBody(body)
	if account == "" {
		SessionMapLock.RLock()
		account = SessionMap[int(sess.SessionID)]
		SessionMapLock.RUnlock()
	}
	if account == "" {
		account = "testuser123"
	}
	if sd != nil {
		sd.Account = account
	}

	if database != nil {
		if acc := ensureAccount(account); acc != nil {
			characters, err := database.GetCharactersByAccount(acc.AccountID)
			if err == nil {
				sendCharList(sess, characters)
				return
			}
		}
	}
	sendCharList(sess, nil)
}

// sendCharList 按源码格式发送 SM_QUERYCHR：`[*]名字/职业/发型/等级/性别/`。
func sendCharList(sess *network.GateSession, characters []*db.Character) {
	if sess == nil {
		return
	}
	var body []byte
	for _, char := range characters {
		if char == nil {
			continue
		}
		body = append(body, []byte(fmt.Sprintf("%s/%d/%d/%d/%d/",
			char.Name, char.Job, char.Hair, char.Level, char.Gender))...)
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_QUERYCHR,
		Recog: int32(len(characters)),
		Tag:   1,
	}
	data := append(msg.Pack(), encodeTextBody(string(body))...)
	sess.Send(network.EncodePacket(data))
	logger.Info("Sent character list", zap.Int("count", len(characters)))
}

func parseCharName(body []byte) string {
	text := decodeClientText(body)
	if text == "" {
		return ""
	}
	if idx := strings.LastIndex(text, "/"); idx >= 0 {
		text = text[idx+1:]
	}
	return strings.TrimSpace(text)
}

// parseNewCharBody 解析 CM_NEWCHR：官方客户端格式 `uid/name/hair/job/sex`。
func parseNewCharBody(body []byte) (name string, job, gender, hair byte, ok bool) {
	parts := strings.Split(decodeClientText(body), "/")
	if len(parts) >= 5 {
		name = strings.TrimSpace(parts[1])
		hairV, err1 := strconv.Atoi(strings.TrimSpace(parts[2]))
		jobV, err2 := strconv.Atoi(strings.TrimSpace(parts[3]))
		sexV, err3 := strconv.Atoi(strings.TrimSpace(parts[4]))
		if name == "" || err1 != nil || err2 != nil || err3 != nil {
			return "", 0, 0, 0, false
		}
		return name, byte(jobV), byte(sexV), byte(hairV), true
	}

	if len(body) >= 62 {
		name = strings.TrimSpace(strings.TrimRight(string(body[:30]), "\x00 "))
		if name == "" {
			return "", 0, 0, 0, false
		}
		return name, body[30], body[31], uint8(body[32]), true
	}

	return "", 0, 0, 0, false
}

func sendCharInfo(sess *network.GateSession, char *db.Character) {
	sendCharList(sess, []*db.Character{char})
}

func sendTestCharInfo(sess *network.GateSession, account string) {
	sendCharList(sess, []*db.Character{{
		Name:    account + "_char",
		Job:     0,
		Hair:    2,
		Level:   1,
		Gender:  0,
		MapName: "0",
	}})
}

func handleNewChar(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil {
		sendMessage(sess, protocol.SM_NEWCHR_FAIL, 0, 0, 0, 0)
		return
	}
	if account := accountFromBody(body); account != "" {
		sd.Account = account
	}
	if sd.Account == "" {
		sendMessage(sess, protocol.SM_NEWCHR_FAIL, 0, 0, 0, 0)
		return
	}

	name, job, gender, hair, ok := parseNewCharBody(body)
	if !ok || name == "" || isChrNameDenied(name) || len([]byte(name)) > 14 || job > 2 || gender > 1 {
		sendMessage(sess, protocol.SM_NEWCHR_FAIL, 0, 0, 0, 0)
		return
	}

	startX, startY := 289, 618
	if x, y, ok := randomStartPoint("0"); ok {
		startX, startY = x, y
	}

	newChar := &db.Character{
		Name:    name,
		Job:     actor.Job(job),
		Gender:  actor.Gender(gender),
		Hair:    hair,
		Level:   1,
		Gold:    0,
		MapName: "0",
		X:       startX,
		Y:       startY,
		HP:      100,
		MP:      100,
		Exp:     0,
	}

	if database != nil {
		acc := ensureAccount(sd.Account)
		if acc == nil {
			sendMessage(sess, protocol.SM_NEWCHR_FAIL, 0, 0, 0, 0)
			return
		}
		if chars, err := database.GetCharactersByAccount(acc.AccountID); err == nil && len(chars) >= 5 {
			sendMessage(sess, protocol.SM_NEWCHR_FAIL, 0, 0, 0, 0)
			return
		}
		newChar.AccountID = acc.AccountID
		if err := database.CreateCharacter(newChar); err != nil {
			logger.Error("Failed to create character", zap.Error(err))
			sendMessage(sess, protocol.SM_NEWCHR_FAIL, 0, 0, 0, 0)
			return
		}
	}

	sendMessage(sess, protocol.SM_NEWCHR_SUCCESS, 0, 0, 0, newChar.CharID)
}

func handleDelChar(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil {
		sendMessage(sess, protocol.SM_DELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	name := parseCharName(body)
	if name == "" {
		sendMessage(sess, protocol.SM_DELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	if database != nil {
		ch, _ := database.GetCharacterByName(name)
		if ch != nil {
			err := database.DeleteCharacter(ch.CharID)
			if err == nil {
				sendMessage(sess, protocol.SM_DELCHR_SUCCESS, 0, 0, 0, ch.CharID)
				return
			}
		}
	}

	sendMessage(sess, protocol.SM_DELCHR_FAIL, 0, 0, 0, 0)
}

func encodeDisabledChar(ch *db.Character) []byte {
	buf := make([]byte, 21)
	if ch == nil {
		return buf
	}
	name := []byte(ch.Name)
	if len(name) > 14 {
		name = name[:14]
	}
	buf[0] = byte(len(name))
	copy(buf[1:15], name)
	binary.LittleEndian.PutUint32(buf[15:19], uint32(ch.Level))
	buf[19] = byte(ch.Job)
	buf[20] = byte(ch.Gender)
	return buf
}

func handleQueryDelChar(sess *network.GateSession, sd *SessionData, body []byte) {
	account := accountFromBody(body)
	if account == "" && sd != nil {
		account = sd.Account
	}
	if account == "" {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	deletedDB, ok := database.(db.DeletedCharacterDB)
	if database == nil || !ok {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}
	acc := ensureAccount(account)
	if acc == nil {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	chars, err := deletedDB.GetDeletedCharactersByAccount(acc.AccountID)
	if err != nil {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	var data []byte
	count := 0
	for _, ch := range chars {
		if ch == nil || count >= 10 {
			continue
		}
		data = append(data, encodeDisabledChar(ch)...)
		data = append(data, '/')
		count++
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_FINDDELCHR,
		Recog: int32(count),
		Tag:   1,
	}
	packet := append(msg.Pack(), data...)
	sess.Send(network.EncodePacket(packet))
}

func handleRestoreChar(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}
	account := accountFromBody(body)
	if account == "" {
		account = sd.Account
	}
	name := parseCharName(body)
	if account == "" || name == "" {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	deletedDB, ok := database.(db.DeletedCharacterDB)
	if database == nil || !ok {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}
	acc := ensureAccount(account)
	if acc == nil {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	active, _ := database.GetCharactersByAccount(acc.AccountID)
	if len(active) >= 5 {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	deleted, err := deletedDB.GetDeletedCharactersByAccount(acc.AccountID)
	if err != nil {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}
	var target *db.Character
	for _, ch := range deleted {
		if ch != nil && strings.EqualFold(ch.Name, name) {
			target = ch
			break
		}
	}
	if target == nil {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}
	if err = deletedDB.RestoreCharacter(target.CharID); err != nil {
		sendMessage(sess, protocol.SM_FINDDELCHR_FAIL, 0, 0, 0, 0)
		return
	}

	characters, _ := database.GetCharactersByAccount(acc.AccountID)
	sendCharList(sess, characters)
}

func handleSelChar(sess *network.GateSession, sd *SessionData, body []byte) {
	if sess == nil || sd == nil {
		if sess != nil {
			sendMessage(sess, protocol.SM_STARTFAIL, 0, 0, 0, 0)
		}
		return
	}
	name := parseCharName(body)
	if name == "" {
		sendMessage(sess, protocol.SM_STARTFAIL, 0, 0, 0, 0)
		return
	}
	if database != nil {
		ch, err := database.GetCharacterByName(name)
		if err != nil || ch == nil || !ch.DeleteTime.IsZero() {
			sendMessage(sess, protocol.SM_STARTFAIL, 0, 0, 0, 0)
			return
		}
	}

	ip := "127.0.0.1"
	port := 7200
	if cfg != nil {
		if cfg.RunGate.IP != "" && cfg.RunGate.IP != "0.0.0.0" {
			ip = cfg.RunGate.IP
		}
		if cfg.RunGate.Port > 0 {
			port = cfg.RunGate.Port
		}
	}

	msg := &protocol.TDefaultMessage{Ident: protocol.SM_STARTPLAY}
	data := append(msg.Pack(), encodeTextBody(fmt.Sprintf("%s/%d", ip, port))...)
	sess.Send(network.EncodePacket(data))
	logger.Info("Sent SM_STARTPLAY", zap.String("char", name), zap.String("rungate", ip), zap.Int("port", port))
}

func playerCastleType(player *actor.Player) byte {
	if player == nil || player.GuildID == 0 {
		return 0
	}
	for _, castle := range game.DefaultCastleManager.GetAllCastles() {
		if castle == nil || !castle.IsOwnedGuild(player.GuildID) {
			continue
		}
		if player.GuildRank == 1 {
			return 1
		}
		return 2
	}
	return 0
}

// startPlayerSession 在 RunGate 登录验证通过后创建玩家并发送完整登录序列。
func startPlayerSession(sess *network.GateSession, sd *SessionData, char *db.Character) {
	if sess == nil || sd == nil || char == nil {
		return
	}

	player := actor.NewPlayer(0, char.Name)
	player.CharID = char.CharID
	player.Job = actor.Job(char.Job)
	player.Gender = actor.Gender(char.Gender)
	player.Level = char.Level
	player.MapName = char.MapName
	if player.MapName == "" {
		player.MapName = "0"
	}
	player.X = char.X
	player.Y = char.Y
	player.HP = int32(char.HP)
	player.MP = int32(char.MP)
	player.Gold = char.Gold
	player.Account = sd.Account
	if g, member := guild.DefaultGuildManager.FindMember(player.Name); g != nil && member != nil {
		player.GuildID = g.ID
		player.GuildRank = int(member.Rank)
	}
	player.CastleType = playerCastleType(player)
	if isAdminAccount(sd.Account) {
		player.Permission = 10
		player.GameMaster = true
		player.AdminMode = true
	}

	initPlayerMagics(player)
	loadPlayerSnapshot(player)

	logger.Info("Player created", zap.String("name", player.Name), zap.Int32("ID", player.ID))

	if database != nil {
		if data, err := database.LoadPlayerData(char.CharID); err == nil && len(data) > 0 {
			logger.Debug("Loaded player data", zap.String("name", char.Name))
		}
	}

	sd.Player = player
	PlayerMgr.AddPlayer(player)

	if m := MapMgr.GetMap(player.MapName); m != nil {
		m.AddPlayer(player)
		broadcastToMap(player.MapName, player.X, player.Y, 12, buildPlayerAppearPacket(player))
		broadcastToMap(player.MapName, player.X, player.Y, 12, buildUserNamePacket(player.ID, player.Name, 0))
	}

	newMapMsg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_NEWMAP,
		Recog:  player.ID,
		Param:  uint16(player.X),
		Tag:    uint16(player.Y),
		Series: 0,
	}
	newMapData := append(newMapMsg.Pack(), encodeTextBody(player.MapName)...)
	sess.Send(network.EncodePacket(newMapData))

	sendCharBaseInfo(sess, player)
	sendUserCastle(sess, player.CastleType)
	sendServerVersion(sess)
	sendSubAbility(sess, player)
	sendUseItems(sess, player)
	sendMagicList(sess, player)
	sendMapInfo(sess, player)
	sendBagItems(sess, player)
	sendHealth(sess, player)
	sendWeight(sess, player)
	sendMapObjects(sess, player)

	triggerLogin(player)

	logger.Info("Player logged in", zap.String("name", player.Name))
}

// handleRunLogin 处理 RunGate 转发的客户端 RunLogin 认证串（**账号/角色/...）。
func handleRunLogin(sess *network.GateSession, sd *SessionData, raw string) {
	if sess == nil {
		return
	}
	if sd == nil {
		sd = ensureSession(sess)
	}
	text := strings.TrimPrefix(raw, "**")
	parts := strings.Split(text, "/")
	if len(parts) < 2 {
		logger.Warn("Invalid RunLogin", zap.String("raw", raw))
		return
	}
	account := strings.TrimSpace(parts[0])
	charName := strings.TrimSpace(parts[1])
	if len(parts) >= 4 {
		n1, err1 := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
		n2, err2 := strconv.ParseInt(strings.TrimSpace(parts[3]), 10, 64)
		if err1 == nil && err2 == nil && (n1^0x3EB2C5CC) != (n2^0x54B163FD) {
			logger.Warn("RunLogin certification mismatch", zap.String("account", account))
		}
	}
	sd.Account = account

	var char *db.Character
	if database != nil {
		ch, err := database.GetCharacterByName(charName)
		if err != nil || ch == nil || !ch.DeleteTime.IsZero() {
			logger.Warn("RunLogin character not found", zap.String("char", charName))
			sendMessage(sess, protocol.SM_STARTFAIL, 0, 0, 0, 0)
			return
		}
		char = ch
	} else {
		startX, startY := 289, 618
		if x, y, ok := randomStartPoint("0"); ok {
			startX, startY = x, y
		}
		char = &db.Character{
			Name:    charName,
			Level:   1,
			MapName: "0",
			X:       startX,
			Y:       startY,
			HP:      100,
			MP:      100,
		}
	}

	startPlayerSession(sess, sd, char)
}

func xFromRecog(recog int32) uint16 {
	return uint16(uint32(recog) & 0xFFFF)
}

func yFromRecog(recog int32) uint16 {
	return uint16((uint32(recog) >> 16) & 0xFFFF)
}

func buildPlayerAppearPacket(player *actor.Player) []byte {
	msg := &protocol.TDefaultMessage{
		Recog:  player.ID,
		Ident:  protocol.SM_TURN,
		Param:  uint16(player.X),
		Tag:    uint16(player.Y),
		Series: uint16(player.Direction),
	}
	data := make([]byte, 0, protocol.SizeDefaultMessage+32)
	data = append(data, msg.Pack()...)
	data = append(data, actorCharDescBody(player)...)
	return data
}

func tryUseMapGate(sess *network.GateSession, sd *SessionData, nx, ny int) bool {
	if sess == nil || sd == nil || sd.Player == nil {
		return false
	}
	player := sd.Player
	current := getMap(player.MapName)
	if current == nil {
		return false
	}
	gate := current.GetGate(nx, ny)
	if gate == nil {
		return false
	}
	target := getMap(gate.TargetMap)
	if target == nil {
		logger.Warn("Map gate target missing",
			zap.String("from", player.MapName),
			zap.String("to", gate.TargetMap),
		)
		return false
	}

	oldMapName, oldX, oldY := player.MapName, player.X, player.Y
	current.DelPlayer(player.ID)

	player.MapName = gate.TargetMap
	player.X = gate.TargetX
	player.Y = gate.TargetY
	target.AddPlayer(player)

	disappear := &protocol.TDefaultMessage{Ident: protocol.SM_DISAPPEAR, Recog: player.ID}
	broadcastToMap(oldMapName, oldX, oldY, 12, disappear.Pack())
	broadcastToMap(player.MapName, player.X, player.Y, 12, buildPlayerAppearPacket(player))
	broadcastToMap(player.MapName, player.X, player.Y, 12, buildUserNamePacket(player.ID, player.Name, 0))

	darkness := uint16(0)
	if target.DARK {
		darkness = 1
	}
	msg := &protocol.TDefaultMessage{
		Recog:  player.ID,
		Ident:  protocol.SM_CHANGEMAP,
		Param:  uint16(player.X),
		Tag:    uint16(player.Y),
		Series: darkness,
	}
	data := append(msg.Pack(), encodeTextBody(player.MapName)...)
	sess.Send(network.EncodePacket(data))

	sendMapObjects(sess, player)
	sendHealth(sess, player)
	sendActionStatus(sess, true)

	logger.Info("Player entered another map",
		zap.String("player", player.Name),
		zap.String("from", oldMapName),
		zap.String("to", player.MapName),
		zap.Int("x", player.X),
		zap.Int("y", player.Y),
	)
	return true
}

func handleTurn(sess *network.GateSession, sd *SessionData, x, y, dir uint16) {
	if sd == nil || sd.Player == nil {
		return
	}
	sd.Player.SetDirection(byte(dir & 0x07))
	broadcastActorActionExcept(sd.Player, protocol.SM_TURN, x, y, dir&0x07, sd.Player.ID, sd.Player)
	sendActionStatus(sess, true)
}

func handleWalk(sess *network.GateSession, sd *SessionData, x, y, dir uint16) {
	if sd == nil || sd.Player == nil {
		return
	}
	if !sd.Player.CanMove() {
		sendMoveFail(sess, sd.Player)
		return
	}

	xi, yi := int(x), int(y)
	if tryUseMapGate(sess, sd, xi, yi) {
		return
	}
	m := MapMgr.GetMap(sd.Player.MapName)
	if m == nil || !m.CanWalk(xi, yi) {
		sendMoveFail(sess, sd.Player)
		return
	}

	sd.Player.SetX(xi)
	sd.Player.SetY(yi)
	sd.Player.SetDirection(byte(dir & 0x07))
	broadcastActorAction(sd.Player, protocol.SM_WALK, x, y, dir&0x07, sd.Player.ID)
	syncPlayerView(sess, sd.Player, false)
	sendActionStatus(sess, true)
}

func handleRun(sess *network.GateSession, sd *SessionData, x, y, dir uint16) {
	if sd == nil || sd.Player == nil {
		return
	}
	if !sd.Player.CanMove() {
		sendMoveFail(sess, sd.Player)
		return
	}
	xi, yi := int(x), int(y)
	if tryUseMapGate(sess, sd, xi, yi) {
		return
	}
	m := MapMgr.GetMap(sd.Player.MapName)
	if m == nil || !m.CanWalk(xi, yi) {
		sendMoveFail(sess, sd.Player)
		return
	}
	sd.Player.SetX(xi)
	sd.Player.SetY(yi)
	sd.Player.SetDirection(byte(dir & 0x07))
	broadcastActorAction(sd.Player, protocol.SM_RUN, x, y, dir&0x07, sd.Player.ID)
	syncPlayerView(sess, sd.Player, false)
	sendActionStatus(sess, true)
}

func handlePickUp(sess *network.GateSession, sd *SessionData, param, tag uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	logger.Debug("Player pick up", zap.String("player", sd.Player.Name))

	m := MapMgr.GetMap(sd.Player.MapName)
	if m == nil {
		logger.Warn("Pick up: map is nil", zap.String("map", sd.Player.MapName))
		return
	}

	items := item.DefaultItemManager.GetPickableItems(sd.Player.MapName, sd.Player.X, sd.Player.Y, sd.Player.ID)
	if len(items) == 0 {
		logger.Debug("Pick up: no items found nearby", zap.String("player", sd.Player.Name))
		return
	}

	pickedItem := items[0]
	if param != 0 || tag != 0 {
		for _, it := range items {
			if it.X == int(param) && it.Y == int(tag) {
				pickedItem = it
				break
			}
		}
	}

	if len(sd.Player.BagItems) >= protocol.MAXBAGITEM {
		logger.Warn("Pick up: bag is full", zap.String("player", sd.Player.Name))
		sendSystemMessage(sess, "背包已满!")
		return
	}

	actorItem := actor.ToActorItem(pickedItem.Item)
	if !sd.Player.AddItem(actorItem) {
		logger.Warn("Pick up: failed to add item to bag", zap.String("player", sd.Player.Name))
		return
	}

	item.DefaultItemManager.DelItem(pickedItem.MakeIndex)

	actor.BroadcastItemHide(pickedItem)

	logger.Info("Item picked up",
		zap.String("player", sd.Player.Name),
		zap.String("item", pickedItem.Item.Name),
		zap.Int32("makeIndex", pickedItem.MakeIndex),
	)

	sendItemUpdate(sess, actorItem)
}

func sendItemUpdate(sess *network.GateSession, itemObj *actor.TItem) {
	data := clientItemBody(itemObj)
	if data == nil {
		return
	}
	sendPacket(sess, protocol.SM_ADDITEM, data)
}

func handleTakeOnItem(sess *network.GateSession, sd *SessionData, recog int32, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	bagIdx := findBagIndexByMakeIndex(sd.Player, recog)
	if bagIdx < 0 && recog == 0 {
		bagIdx = int(param)
	}
	if bagIdx < 0 || bagIdx >= len(sd.Player.BagItems) {
		sendMessage(sess, protocol.SM_TAKEON_FAIL, param, 0, 0, sd.Player.ID)
		return
	}

	bagItem := sd.Player.BagItems[bagIdx]
	equipSlot := -1
	if bagItem != nil {
		if attr := item.GetItemByIndex(int(bagItem.Index)); attr != nil {
			equipSlot = sd.Player.EquipPosition(attr)
		}
	}

	if !sd.Player.TakeOnItem(bagIdx) {
		logger.Debug("Take on: failed", zap.String("player", sd.Player.Name), zap.Int("bagIndex", bagIdx))
		sendMessage(sess, protocol.SM_TAKEON_FAIL, param, 0, 0, sd.Player.ID)
		return
	}

	logger.Info("Player take on item",
		zap.String("player", sd.Player.Name),
		zap.Int("bagIndex", bagIdx),
	)

	triggerTakeOn(sd.Player, equipSlot)

	bodyText := ""
	if bagItem != nil {
		if attr := item.GetItemByIndex(int(bagItem.Index)); attr != nil {
			bodyText = fmt.Sprintf("%d/%s/%d", equipSlot, attr.Name, bagItem.MakeIndex)
		}
	}
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_TAKEON_OK,
		Recog: sd.Player.GetFeature(),
	}
	data := append(msg.Pack(), encodeTextBody(bodyText)...)
	sess.Send(network.EncodePacket(data))
	sendAbility(sess, sd.Player)
	sendSubAbility(sess, sd.Player)
	sendUseItems(sess, sd.Player)
	sendBagItems(sess, sd.Player)
}

func handleTakeOffItem(sess *network.GateSession, sd *SessionData, recog int32, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	slot := int(param)
	if slot >= 0 && slot <= int(protocol.U_CHARM) && recog != 0 && sd.Player.UseItems[slot].MakeIndex != recog {
		slot = -1
	}
	if slot < 0 || slot > int(protocol.U_CHARM) || sd.Player.UseItems[slot].MakeIndex == 0 {
		slot = -1
		if recog != 0 {
			for i := range sd.Player.UseItems {
				if sd.Player.UseItems[i].MakeIndex == recog {
					slot = i
					break
				}
			}
		}
	}
	if slot < 0 {
		logger.Debug("Take off: failed", zap.String("player", sd.Player.Name), zap.Int32("makeIndex", recog))
		sendMessage(sess, protocol.SM_TAKEOFF_FAIL, param, 0, 0, sd.Player.ID)
		return
	}

	removedItem := sd.Player.UseItems[slot]

	if !sd.Player.TakeOffItem(slot) {
		logger.Debug("Take off: failed", zap.String("player", sd.Player.Name), zap.Uint16("position", param))
		sendMessage(sess, protocol.SM_TAKEOFF_FAIL, param, 0, 0, sd.Player.ID)
		return
	}

	logger.Info("Player take off item",
		zap.String("player", sd.Player.Name),
		zap.Uint16("position", param),
	)

	triggerTakeOff(sd.Player, slot)

	bodyText := ""
	if attr := item.GetItemByIndex(int(removedItem.Index)); attr != nil {
		bodyText = fmt.Sprintf("%d/%s/%d", slot, attr.Name, removedItem.MakeIndex)
	}
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_TAKEOFF_OK,
		Recog: sd.Player.GetFeature(),
	}
	data := append(msg.Pack(), encodeTextBody(bodyText)...)
	sess.Send(network.EncodePacket(data))
	sendAbility(sess, sd.Player)
	sendSubAbility(sess, sd.Player)
	sendUseItems(sess, sd.Player)
	sendBagItems(sess, sd.Player)
}

// findBagIndexByMakeIndex 按 MakeIndex 查找背包下标。
func findBagIndexByMakeIndex(player *actor.Player, makeIndex int32) int {
	if player == nil || makeIndex == 0 {
		return -1
	}
	for i, it := range player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			return i
		}
	}
	return -1
}

func handleDropItem(sess *network.GateSession, sd *SessionData, recog int32, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	bagIdx := findBagIndexByMakeIndex(sd.Player, recog)
	if bagIdx < 0 && recog == 0 {
		bagIdx = int(param)
	}
	if bagIdx < 0 || bagIdx >= len(sd.Player.BagItems) {
		logger.Debug("Drop item: invalid bag index", zap.Int("bagIdx", bagIdx))
		return
	}

	bagItem := sd.Player.BagItems[bagIdx]
	if bagItem == nil {
		return
	}

	actorItem := sd.Player.BagItems[bagIdx]
	makeIndex := actorItem.MakeIndex

	if !sd.Player.DelItem(makeIndex) {
		logger.Warn("Drop item: failed to remove from bag", zap.String("player", sd.Player.Name))
		return
	}

	userItem := actor.ToUserItem(actorItem)
	userItem.MakeIndex = item.DefaultItemManager.GetNextIndex()
	if attr := item.GetItemByIndex(int(userItem.Index)); attr != nil {
		userItem.Name = attr.Name
	}

	dropInfo := &item.ItemDrop{
		Item:    userItem,
		MapName: sd.Player.MapName,
		X:       sd.Player.X,
		Y:       sd.Player.Y,
		OwnerID: sd.Player.ID,
		CanPick: true,
	}
	item.DefaultItemManager.AddItem(dropInfo)
	actor.BroadcastItemShow(dropInfo)

	logger.Info("Item dropped",
		zap.String("player", sd.Player.Name),
		zap.Int("bagIdx", bagIdx),
		zap.String("item", userItem.Name),
	)

	sendDelItem(sess, bagItem)
	triggerDropUseItems(sd.Player)
}

func handleEat(sess *network.GateSession, sd *SessionData, recog int32, param uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	bagIdx := findBagIndexByMakeIndex(sd.Player, recog)
	if bagIdx < 0 && recog == 0 {
		bagIdx = int(param)
	}
	if bagIdx < 0 || bagIdx >= len(sd.Player.BagItems) {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	bagItem := sd.Player.BagItems[bagIdx]
	if bagItem == nil {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	itemAttr := item.GetItemByIndex(int(bagItem.Index))
	if itemAttr == nil {
		sendMessage(sess, protocol.SM_EAT_FAIL, 0, 0, 0, 0)
		return
	}

	name := strings.TrimSpace(decodeClientText(body))
	if name == "" {
		name = itemAttr.Name
	}

	clientUseItems(sess, sd, bagItem.MakeIndex, name)
}

func initDefaultNPCs() {
	weaponsmith := npc.NewMerchant(1, "武器店老板", "0", 282, 615)
	weaponsmith.AddGoods("木剑", 10, 100)
	weaponsmith.AddGoods("铁剑", 10, 300)
	weaponsmith.AddGoods("青铜剑", 10, 800)
	weaponsmith.AddGoods("炼狱", 5, 5000)
	weaponsmith.AddGoods("魔杖", 5, 400)
	weaponsmith.AddGoods("骨玉", 3, 3000)
	weaponsmith.AddGoods("血饮", 2, 8000)
	NpcMgr.AddNPC(weaponsmith.TNormNpc)

	armorsmith := npc.NewMerchant(2, "盔甲店老板", "0", 295, 615)
	armorsmith.AddGoods("布衣(男)", 10, 100)
	armorsmith.AddGoods("布衣(女)", 10, 100)
	armorsmith.AddGoods("轻型盔甲(男)", 10, 500)
	armorsmith.AddGoods("轻型盔甲(女)", 10, 500)
	armorsmith.AddGoods("中型盔甲(男)", 5, 2000)
	armorsmith.AddGoods("中型盔甲(女)", 5, 2000)
	armorsmith.AddGoods("重型盔甲(男)", 3, 6000)
	armorsmith.AddGoods("重型盔甲(女)", 3, 6000)
	armorsmith.AddGoods("魔法袍(男)", 5, 800)
	armorsmith.AddGoods("魔法袍(女)", 5, 800)
	NpcMgr.AddNPC(armorsmith.TNormNpc)

	pharmacy := npc.NewMerchant(3, "药店老板", "0", 300, 608)
	pharmacy.AddGoods("金创药(小)", 50, 50)
	pharmacy.AddGoods("金创药(中)", 30, 100)
	pharmacy.AddGoods("金创药(大)", 20, 200)
	pharmacy.AddGoods("魔法药(小)", 50, 50)
	pharmacy.AddGoods("魔法药(中)", 30, 100)
	pharmacy.AddGoods("魔法药(大)", 20, 200)
	pharmacy.AddGoods("强效金创药", 10, 300)
	pharmacy.AddGoods("强效魔法药", 10, 300)
	pharmacy.AddGoods("疗伤药", 5, 500)
	NpcMgr.AddNPC(pharmacy.TNormNpc)

	scrollshop := npc.NewMerchant(4, "杂货店老板", "0", 275, 622)
	scrollshop.AddGoods("回城卷", 20, 30)
	scrollshop.AddGoods("随机卷", 20, 50)
	scrollshop.AddGoods("地牢逃脱卷", 10, 80)
	scrollshop.AddGoods("祝福油", 5, 500)
	scrollshop.AddGoods("战神油", 5, 1000)
	scrollshop.AddGoods("修复油", 10, 300)
	NpcMgr.AddNPC(scrollshop.TNormNpc)

	jewellery := npc.NewMerchant(5, "首饰店老板", "0", 284, 610)
	jewellery.AddGoods("古铜戒指", 10, 100)
	jewellery.AddGoods("魔法戒指", 10, 500)
	jewellery.AddGoods("力量戒指", 5, 800)
	jewellery.AddGoods("护身符", 5, 1500)
	jewellery.AddGoods("大手镯", 10, 50)
	jewellery.AddGoods("小手镯", 10, 50)
	jewellery.AddGoods("坚固手套", 10, 300)
	jewellery.AddGoods("死神手套", 5, 2000)
	jewellery.AddGoods("骷髅头盔", 5, 1000)
	jewellery.AddGoods("道士头盔", 5, 1500)
	jewellery.AddGoods("项链", 10, 100)
	jewellery.AddGoods("Talisman", 5, 300)
	NpcMgr.AddNPC(jewellery.TNormNpc)

	logger.Info("Default NPCs initialized", zap.Int("count", len(NpcMgr.NpcList)))
}

func handleClickNPC(sess *network.GateSession, sd *SessionData, npcID int32, bigClose bool) {
	if sd == nil || sd.Player == nil {
		return
	}

	if bigClose {
		sendMessage(sess, protocol.SM_CLOSEBIGDIALOGBOX, 0, 0, 0, 0)
	}

	np := NpcMgr.GetNPC(npcID)
	if np == nil {
		logger.Debug("NPC not found", zap.Int32("npcID", npcID))
		sendSystemMessage(sess, "这个NPC不存在")
		return
	}

	logger.Debug("Player click NPC", zap.String("player", sd.Player.Name), zap.String("npc", np.Name))
	sd.NPC = np

	if tryNPCScript(sess, sd, np) {
		return
	}

	if np.ID == castleOfficialNPCID {
		sendCastleOfficialDialog(sess, sd)
		return
	}

	sendMerchantSay(sess, np.ID, np.Name, fmt.Sprintf("欢迎光临! 我是%s，需要什么帮助吗?", np.Name)+"<购买/@buy><出售/@sell>")
}

func handleBuildGuild(sess *network.GateSession, sd *SessionData, sel string) {
	if sess == nil || sd == nil || sd.Player == nil {
		return
	}
	player := sd.Player

	fail := func(code int32) {
		sendMessage(sess, protocol.SM_BUILDGUILD_FAIL, 0, 0, 0, code)
	}

	if player.GuildID != 0 {
		fail(-1)
		return
	}
	if setupCfg.BuildGuildPrice > 0 && player.Gold < setupCfg.BuildGuildPrice {
		fail(-2)
		return
	}

	name := ""
	if parts := strings.SplitN(sel, "\r", 2); len(parts) == 2 {
		name = strings.TrimSpace(parts[1])
	}
	if name == "" || len([]byte(name)) > 16 {
		fail(0)
		return
	}
	if guild.DefaultGuildManager.GetGuildByName(name) != nil {
		fail(0)
		return
	}

	g := guild.DefaultGuildManager.CreateGuild(player.Name, name)
	if g == nil {
		fail(0)
		return
	}

	player.GuildID = g.ID
	player.GuildRank = int(guild.GUILDRANK_LEADER)
	player.CastleType = playerCastleType(player)
	player.Gold -= setupCfg.BuildGuildPrice
	if player.Gold < 0 {
		player.Gold = 0
	}
	sendGoldChanged(sess, player.Gold)
	sendMessage(sess, protocol.SM_BUILDGUILD_OK, 0, 0, 0, g.ID)
	sendChangeGuildName(sess, player, g)
	sendUserCastle(sess, player.CastleType)
	saveAllGuilds()

	logger.Info("Guild created", zap.String("guild", g.Name), zap.String("leader", player.Name))
}

func sendChangeGuildName(sess *network.GateSession, player *actor.Player, g *guild.TGuild) {
	if sess == nil || player == nil || g == nil {
		return
	}
	rankName := ""
	if m := g.Members[player.Name]; m != nil {
		rankName = m.RankName
	}
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_CHANGEGUILDNAME}
	data := append(msg.Pack(), encodeTextBody(g.Name+"/"+rankName)...)
	sess.Send(network.EncodePacket(data))
}

func handleMerchantDlgSelect(sess *network.GateSession, sd *SessionData, npcID int32, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	sel := strings.TrimSpace(decodeClientText(body))
	if sel == "" {
		return
	}
	if np := NpcMgr.GetNPC(npcID); np != nil {
		sd.NPC = np
	}
	logger.Debug("Merchant dialog select", zap.String("player", sd.Player.Name), zap.String("selection", sel))

	if handleCastleOfficialSelect(sess, sd, sel) {
		return
	}

	scriptHandled := continueNPCScript(sess, sd, sel)

	label := strings.TrimSpace(strings.SplitN(sel, "\r", 2)[0])
	if sd.NPC != nil {
		npcID = sd.NPC.ID
	}

	switch {
	case strings.EqualFold(label, "@buy"):
		sendGoodsList(sess, sd)
	case strings.EqualFold(label, "@sell"):
		sendUserSellList(sess, sd)
	case strings.EqualFold(label, "@@buildguildnow"):
		handleBuildGuild(sess, sd, sel)
	case strings.EqualFold(label, "@storage"), strings.EqualFold(label, "@bigstorage"):
		sendMessage(sess, protocol.SM_SENDUSERSTORAGEITEM, 0, 0, 0, npcID)
	case strings.EqualFold(label, "@getback"), strings.EqualFold(label, "@biggetback"):
		sendStorageList(sess, sd, npcID)
	case strings.EqualFold(label, "@repair"), strings.EqualFold(label, "@s_repair"):
		sendMessage(sess, protocol.SM_SENDUSERREPAIR, 0, 0, 0, npcID)
	case strings.EqualFold(label, "@prices"):
		sendUserSellList(sess, sd)
	default:
		if !scriptHandled {
			logger.Debug("Unknown merchant selection", zap.String("sel", sel))
		}
	}
}

func handleUserBuyItem(sess *network.GateSession, sd *SessionData, param, tag uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	itemAttr := findBuyItem(body, param, tag)
	if itemAttr == nil {
		sendMessage(sess, protocol.SM_BUYITEM_FAIL, 0, 0, 0, 1)
		return
	}

	if sd.NPC != nil {
		stocked := false
		for i := range sd.NPC.GoodsList {
			if !strings.EqualFold(sd.NPC.GoodsList[i].ItemName, itemAttr.Name) {
				continue
			}
			if sd.NPC.GoodsList[i].Count <= 0 {
				sendMessage(sess, protocol.SM_BUYITEM_FAIL, 0, 0, 0, 1)
				return
			}
			sd.NPC.GoodsList[i].Count--
			stocked = true
			break
		}
		if !stocked && len(sd.NPC.GoodsList) > 0 {
			sendMessage(sess, protocol.SM_BUYITEM_FAIL, 0, 0, 0, 1)
			return
		}
	}

	count := 1
	totalPrice := itemAttr.Price * int32(count)
	if sd.Player.Gold < totalPrice {
		sendMessage(sess, protocol.SM_BUYITEM_FAIL, 0, 0, 0, 3)
		return
	}

	if len(sd.Player.BagItems) >= protocol.MAXBAGITEM {
		sendMessage(sess, protocol.SM_BUYITEM_FAIL, 0, 0, 0, 2)
		return
	}

	userItem := item.NewUserItem(itemAttr.Index)
	if userItem == nil {
		sendMessage(sess, protocol.SM_BUYITEM_FAIL, 0, 0, 0, 1)
		return
	}
	userItem.MakeIndex = int32(time.Now().UnixNano())
	actorItem := actor.ToActorItem(userItem)
	if !sd.Player.AddItem(actorItem) {
		sendMessage(sess, protocol.SM_BUYITEM_FAIL, 0, 0, 0, 2)
		return
	}
	sendItemUpdate(sess, actorItem)

	sd.Player.Gold -= totalPrice
	sendGoldChanged(sess, sd.Player.Gold)

	nInt := int32(uint32(param) | uint32(tag)<<16)
	sendMessage(sess, protocol.SM_BUYITEM_SUCCESS,
		uint16(uint32(nInt)&0xFFFF), uint16((uint32(nInt)>>16)&0xFFFF), 0, sd.Player.Gold)
}

// findBuyItem 优先按官方客户端的 EncodeString(物品名) 查找。
func findBuyItem(body []byte, param, tag uint16) *item.ItemAttr {
	if name := strings.TrimSpace(decodeClientText(body)); name != "" {
		if attr := item.FindItem(name); attr != nil {
			return attr
		}
	}
	idx := int(param) | int(tag)<<16
	return item.GetItemByIndex(idx)
}

func handleUserSellItem(sess *network.GateSession, sd *SessionData, param, tag uint16, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	makeIndex := int32(param) | int32(tag)<<16
	if makeIndex == 0 && len(body) >= 2 {
		makeIndex = int32(binary.LittleEndian.Uint16(body[0:2]))
	}

	var bagIdx int = -1
	for i, it := range sd.Player.BagItems {
		if it != nil && it.MakeIndex == makeIndex {
			bagIdx = i
			break
		}
	}

	if bagIdx < 0 {
		logger.Debug("Sell item: not found in bag", zap.Int32("makeIndex", makeIndex))
		sendMessage(sess, protocol.SM_USERSELLITEM_FAIL, 0, 0, 0, 0)
		return
	}

	bagItem := sd.Player.BagItems[bagIdx]
	itemAttr := item.GetItemByIndex(int(bagItem.Index))
	if itemAttr == nil {
		sendMessage(sess, protocol.SM_USERSELLITEM_FAIL, 0, 0, 0, 0)
		return
	}

	sellPrice := itemAttr.Price / 2
	if sellPrice < 1 {
		sellPrice = 1
	}

	if !sd.Player.DelItem(makeIndex) {
		sendMessage(sess, protocol.SM_USERSELLITEM_FAIL, 0, 0, 0, 0)
		return
	}

	sd.Player.Gold += sellPrice
	sendGoldChanged(sess, sd.Player.Gold)
	sendDelItem(sess, bagItem)

	logger.Info("Player sold item",
		zap.String("player", sd.Player.Name),
		zap.String("item", itemAttr.Name),
		zap.Int32("price", sellPrice),
	)

	sendMessage(sess, protocol.SM_USERSELLITEM_OK, 0, 0, 0, sd.Player.Gold)
}

func handleCreateGroup(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	if sd.Player.GroupID != 0 {
		sendMessage(sess, protocol.SM_CREATEGROUP_FAIL, 0, 0, 0, 0)
		return
	}

	withName := strings.TrimSpace(decodeClientText(body))
	if withName == "" {
		sendMessage(sess, protocol.SM_CREATEGROUP_FAIL, 0, 0, 0, 0)
		return
	}
	target := actor.GetPlayerManager().GetPlayerByName(withName)
	if target == nil || target == sd.Player || !target.Alive {
		sendMessage(sess, protocol.SM_CREATEGROUP_FAIL, 0, 0, 0, 0)
		return
	}
	if target.GroupID != 0 {
		sendMessage(sess, protocol.SM_CREATEGROUP_FAIL, 0, 0, 0, 0)
		return
	}

	group := actor.GetGroupManager().CreateGroup(sd.Player)
	if group == nil {
		sendMessage(sess, protocol.SM_CREATEGROUP_FAIL, 0, 0, 0, 0)
		return
	}
	if !group.AddMember(target) {
		actor.GetGroupManager().LeaveGroup(sd.Player)
		sendMessage(sess, protocol.SM_CREATEGROUP_FAIL, 0, 0, 0, 0)
		return
	}

	sendMessage(sess, protocol.SM_CREATEGROUP_OK, 0, 0, 0, group.GroupID)
	broadcastGroupMembers(group)
	triggerGroupCreate(sd.Player)
}

func broadcastGroupMembers(group *actor.TGroup) {
	if group == nil {
		return
	}
	members := group.GetMembers()
	names := make([]string, 0, len(members))
	for _, member := range members {
		if member != nil {
			names = append(names, member.Name)
		}
	}
	if len(names) == 0 {
		return
	}
	body := encodeTextBody(strings.Join(names, "/"))
	for _, member := range members {
		if member == nil {
			continue
		}
		if sess := findSession(member); sess != nil {
			sendPacket(sess, protocol.SM_GROUPMEMBERS, body)
		}
	}
}

func handleAddGroupMember(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	targetName := strings.TrimSpace(decodeClientText(body))
	if targetName == "" {
		sendMessage(sess, protocol.SM_GROUPADDMEM_FAIL, 0, 0, 0, 0)
		return
	}
	targetPlayer := actor.GetPlayerManager().GetPlayerByName(targetName)
	if targetPlayer == nil {
		sendMessage(sess, protocol.SM_GROUPADDMEM_FAIL, 0, 0, 0, 0)
		return
	}

	if targetPlayer.GroupID != 0 {
		sendMessage(sess, protocol.SM_GROUPADDMEM_FAIL, 0, 0, 0, 0)
		return
	}

	group := actor.GetGroupManager().GetPlayerGroup(sd.Player)
	if group == nil {
		sendMessage(sess, protocol.SM_GROUPADDMEM_FAIL, 0, 0, 0, 0)
		return
	}

	if group.AddMember(targetPlayer) {
		sendMessage(sess, protocol.SM_GROUPADDMEM_OK, 0, 0, 0, targetPlayer.ID)
		broadcastGroupMembers(group)
		triggerGroupAddMember(sd.Player)
		triggerGroupAddMember(targetPlayer)
	} else {
		sendMessage(sess, protocol.SM_GROUPADDMEM_FAIL, 0, 0, 0, 0)
	}
}

func handleDelGroupMember(sess *network.GateSession, sd *SessionData, body []byte) {
	if sd == nil || sd.Player == nil {
		return
	}

	targetName := strings.TrimSpace(decodeClientText(body))
	if targetName == "" {
		sendMessage(sess, protocol.SM_GROUPDELMEM_FAIL, 0, 0, 0, 0)
		return
	}
	targetPlayer := actor.GetPlayerManager().GetPlayerByName(targetName)
	if targetPlayer == nil {
		sendMessage(sess, protocol.SM_GROUPDELMEM_FAIL, 0, 0, 0, 0)
		return
	}

	group := actor.GetGroupManager().GetPlayerGroup(sd.Player)
	if group == nil {
		sendMessage(sess, protocol.SM_GROUPDELMEM_FAIL, 0, 0, 0, 0)
		return
	}

	if group.DelMember(targetPlayer) {
		sendMessage(sess, protocol.SM_GROUPDELMEM_OK, 0, 0, 0, targetPlayer.ID)
		broadcastGroupMembers(group)
		triggerGroupDelMember(sd.Player)
		triggerGroupDelMember(targetPlayer)
	} else {
		sendMessage(sess, protocol.SM_GROUPDELMEM_FAIL, 0, 0, 0, 0)
	}
}

func handleGroupMode(sess *network.GateSession, sd *SessionData, param uint16) {
	if sd == nil || sd.Player == nil {
		return
	}

	if param == 1 {
		sd.Player.GroupID = 1
		sendMessage(sess, protocol.SM_GROUPMODECHANGED, 1, 0, 0, 0)
	} else {
		if sd.Player.GroupID != 0 {
			actor.GetGroupManager().LeaveGroup(sd.Player)
		}
		sd.Player.GroupID = 0
		sendMessage(sess, protocol.SM_GROUPMODECHANGED, 0, 0, 0, 0)
	}
}

func handleOpenGuildDlg(sess *network.GateSession, sd *SessionData) {
	if sd == nil || sd.Player == nil {
		return
	}

	if sd.Player.GuildID == 0 {
		sendMessage(sess, protocol.SM_OPENGUILDDLG_FAIL, 0, 0, 0, 0)
		return
	}
	g := guild.DefaultGuildManager.GetGuild(sd.Player.GuildID)
	if g == nil {
		sendMessage(sess, protocol.SM_OPENGUILDDLG_FAIL, 0, 0, 0, 0)
		return
	}

	var body strings.Builder
	body.WriteString(g.Name)
	body.WriteByte('\r')
	body.WriteString(" ")
	body.WriteByte('\r')
	if sd.Player.GuildRank == int(guild.GUILDRANK_LEADER) {
		body.WriteString("1\r")
	} else {
		body.WriteString("0\r")
	}
	body.WriteString("<Notice>\r")
	for _, line := range strings.Split(g.Notice, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		body.WriteString(line)
		body.WriteByte('\r')
	}
	body.WriteString("<KillGuilds>\r")
	for _, id := range g.EnemyList {
		if enemy := guild.DefaultGuildManager.GetGuild(id); enemy != nil {
			body.WriteString(enemy.Name)
			body.WriteByte('\r')
		}
	}
	body.WriteString("<AllyGuilds>\r")
	for _, id := range g.AllyList {
		if ally := guild.DefaultGuildManager.GetGuild(id); ally != nil {
			body.WriteString(ally.Name)
			body.WriteByte('\r')
		}
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_OPENGUILDDLG,
		Series: 1,
	}
	data := append(msg.Pack(), encodeTextBody(body.String())...)
	sess.Send(network.EncodePacket(data))
}

func encodeTextBody(text string) []byte {
	return []byte(protocol.EncodeBuffer([]byte(text)))
}

// decodeClientText 解码客户端 EncodeString 编码的文本 body。
func decodeClientText(body []byte) string {
	raw := strings.TrimRight(string(body), "\x00")
	if raw == "" {
		return ""
	}
	decoded, err := protocol.DecodeBuffer(raw)
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(decoded), "\x00 ")
}

// decodeClientBinary 解码客户端 EncodeBuffer 编码的二进制 body。
func decodeClientBinary(body []byte) []byte {
	raw := strings.TrimRight(string(body), "\x00")
	if raw == "" {
		return nil
	}
	decoded, err := protocol.DecodeBuffer(raw)
	if err != nil {
		return nil
	}
	return decoded
}

// sendMerchantSay 发送 SM_MERCHANTSAY：客户端按 npcName/text 解析并处理 <text/@label> 按钮。
func sendMerchantSay(sess *network.GateSession, npcID int32, npcName, text string) {
	if sess == nil {
		return
	}
	if npcName == "" {
		npcName = "NPC"
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_MERCHANTSAY,
		Recog: npcID,
		Param: 1,
	}
	data := append(msg.Pack(), encodeTextBody(npcName+"/"+text)...)
	sess.Send(network.EncodePacket(data))
}

func sendMerchantSayMsg(sess *network.GateSession, text string) {
	sendMerchantSay(sess, 0, "NPC", text)
}

func sendMerchantDialog(sess *network.GateSession, options ...string) {
	if sess == nil || len(options) == 0 {
		return
	}
	var sb strings.Builder
	for _, opt := range options {
		sb.WriteString("<" + opt + "/" + opt + ">")
	}
	sendMerchantSay(sess, 0, "NPC", sb.String())
}

func sendGoodsList(sess *network.GateSession, sd *SessionData) {
	type goodsEntry struct {
		name  string
		sub   int
		price int
		stock int
	}

	var goods []goodsEntry
	npcID := int32(0)

	if sd != nil && sd.NPC != nil {
		npcID = sd.NPC.ID
		for _, g := range sd.NPC.GoodsList {
			attr := item.FindItem(g.ItemName)
			if attr == nil {
				continue
			}
			goods = append(goods, goodsEntry{name: attr.Name, price: int(attr.Price), stock: g.Count})
		}
	}

	if len(goods) == 0 {
		for _, g := range []struct {
			name  string
			price int
		}{
			{"金创药(小)", 50}, {"金创药(中)", 100}, {"金创药(大)", 200},
			{"魔法药(小)", 50}, {"魔法药(中)", 100}, {"魔法药(大)", 200},
			{"木剑", 100}, {"铁剑", 300}, {"青铜剑", 800},
			{"布衣(男)", 100}, {"布衣(女)", 100},
			{"回城卷", 30}, {"随机卷", 50},
		} {
			goods = append(goods, goodsEntry{name: g.name, price: g.price, stock: 100})
		}
	}

	var sb strings.Builder
	for _, g := range goods {
		sb.WriteString(fmt.Sprintf("%s/%d/%d/%d/", g.name, g.sub, g.price, g.stock))
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SENDGOODSLIST,
		Recog: npcID,
		Param: uint16(len(goods)),
	}
	data := append(msg.Pack(), encodeTextBody(sb.String())...)
	sess.Send(network.EncodePacket(data))
}

func sendUserSellList(sess *network.GateSession, sd *SessionData) {
	var npcID int32
	if sd != nil && sd.NPC != nil {
		npcID = sd.NPC.ID
	}
	sendMessage(sess, protocol.SM_SENDUSERSELL, 0, 0, 0, npcID)
}

func sendStorageList(sess *network.GateSession, sd *SessionData, npcID int32) {
	if sess == nil || sd == nil || sd.Player == nil {
		return
	}

	var items []*actor.TItem
	if storage := actor.DefaultStorageManager.GetStorage(sd.Player.CharID); storage != nil {
		items = storage.GetAllItems()
	}

	var sb strings.Builder
	for _, it := range items {
		if it == nil {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		std := itemAttrToStdItemWith(attr, it)
		clientItem := protocol.NewClientItem(std, it.MakeIndex, it.Dura, it.DuraMax)
		sb.WriteString(protocol.EncodeBuffer(clientItem.Pack()))
		sb.WriteByte('/')
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_SAVEITEMLIST,
		Recog:  npcID,
		Param:  0,
		Series: uint16(len(items)),
	}
	data := append(msg.Pack(), []byte(sb.String())...)
	sess.Send(network.EncodePacket(data))
}

func sendMessage(sess *network.GateSession, ident uint16, param, tag, series uint16, recog int32) {
	msg := &protocol.TDefaultMessage{
		Ident:  ident,
		Param:  param,
		Tag:    tag,
		Series: series,
		Recog:  recog,
	}

	data := msg.Pack()
	sess.Send(network.EncodePacket(data))
}

func sendCharBaseInfo(sess *network.GateSession, player *actor.Player) {
	wl := &protocol.TMessageBodyWL{
		LParam1: player.GetFeature(),
		LParam2: player.CharStatus,
		LTag2:   player.ID,
	}
	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_LOGON,
		Recog:  player.ID,
		Param:  uint16(player.X),
		Tag:    uint16(player.Y),
		Series: uint16(player.Direction),
	}
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(wl.Pack()))...)
	sess.Send(network.EncodePacket(data))

	feature := player.GetFeature()
	sendMessage(sess, protocol.SM_FEATURECHANGED,
		uint16(uint32(feature)&0xFFFF), uint16((uint32(feature)>>16)&0xFFFF), 0, player.ID)

	sendAbility(sess, player)
}

func broadcastMessage(target actor.Actor, ident uint16, param, tag, series uint16, recog int32) {
	msg := &protocol.TDefaultMessage{
		Ident:  ident,
		Param:  param,
		Tag:    tag,
		Series: series,
		Recog:  recog,
	}

	data := msg.Pack()
	if target != nil && target.GetMapName() != "" {
		broadcastToMap(target.GetMapName(), target.GetX(), target.GetY(), 12, data)
	}
}

func actorCharDescBody(target actor.Actor) []byte {
	var desc *protocol.TCharDesc
	switch obj := target.(type) {
	case *actor.Player:
		if obj != nil {
			desc = obj.GetCharDesc()
		}
	case *actor.Hero:
		if obj != nil {
			desc = obj.GetCharDesc()
		}
	case *actor.TMonster:
		if obj != nil {
			desc = obj.GetCharDesc()
		}
	case *npc.TNormNpc:
		if obj != nil {
			desc = obj.GetCharDesc()
		}
	}
	if desc == nil {
		return nil
	}
	return []byte(protocol.EncodeBuffer(desc.Pack()))
}

func broadcastActorAction(target actor.Actor, ident uint16, param, tag, series uint16, recog int32) {
	broadcastActorActionExcept(target, ident, param, tag, series, recog, nil)
}

func broadcastActorActionExcept(target actor.Actor, ident uint16, param, tag, series uint16, recog int32, except *actor.Player) {
	msg := &protocol.TDefaultMessage{
		Ident:  ident,
		Param:  param,
		Tag:    tag,
		Series: series,
		Recog:  recog,
	}
	data := append(msg.Pack(), actorCharDescBody(target)...)
	if target != nil && target.GetMapName() != "" {
		broadcastToMapExcept(target.GetMapName(), target.GetX(), target.GetY(), 12, data, except)
	}
}

func attackTarget(attacker *actor.Player, targetID int32) {

	damage := attacker.AddAbility.DC/2 + attacker.Level/5 + 1
	if damage < 1 {
		damage = 1
	}

	if bonus := attacker.DamageBonus(); bonus > 0 {
		damage = damage * (100 + bonus) / 100
	}

	if mon := actor.GetMonsterManager().GetMonster(targetID); mon != nil && mon.Alive {
		mon.StruckBy(attacker, damage)
		return
	}

	target := PlayerMgr.GetPlayer(targetID)
	if target == nil {
		return
	}

	if reduction := target.DamageReduction(false); reduction > 0 {
		damage = damage * (100 - reduction) / 100
	}
	if damage < 1 {
		damage = 1
	}

	target.AddHP(-damage)
	target.BroadcastStruck(damage)

	if target.GetHP() <= 0 {
		killedPlayer(attacker, target)
	}
}

func killedPlayer(killer, victim *actor.Player) {
	logger.Info("Player killed",
		zap.String("killer", killer.Name),
		zap.String("victim", victim.Name),
	)

	duelDefeat(victim, killer)

	victim.Die(killer)
}

func savePlayerData(player *actor.Player) {
	if database == nil || player == nil {
		return
	}

	char, _ := database.GetCharacterByName(player.Name)
	if char == nil {
		return
	}

	char.X = player.X
	char.Y = player.Y
	char.HP = player.HP
	char.MP = player.MP
	char.Level = player.Level
	char.Gold = player.Gold

	database.UpdateCharacter(char)

	if err := savePlayerSnapshot(player); err != nil {
		logger.Warn("Failed to save player snapshot", zap.String("player", player.Name), zap.Error(err))
	}
}

func registerUser(socket int32, ip string) int {
	userListMutex.Lock()
	defer userListMutex.Unlock()

	idx := len(userList)
	entry := &UserEntry{
		Socket:    socket,
		IP:        ip,
		SessionID: socket,
		LoginTime: time.Now(),
	}
	userList[socket] = entry
	userIdxMap[idx] = socket

	logger.Info("User registered",
		zap.Int32("socket", socket),
		zap.String("ip", ip),
		zap.Int("index", idx),
	)

	return idx
}

func unregisterUser(socket int32) {
	userListMutex.Lock()
	defer userListMutex.Unlock()

	if entry, ok := userList[socket]; ok {
		logger.Info("User unregistered",
			zap.Int32("socket", socket),
			zap.String("account", entry.Account),
		)
		delete(userList, socket)
		for idx, sock := range userIdxMap {
			if sock == socket {
				delete(userIdxMap, idx)
				break
			}
		}
	}
}

func sendNewUserMsg(sess *network.GateSession, socket int32, socketIdx uint16, userIdx int) {
	msgHeader := protocol.TMsgHeader{
		Code:          protocol.RUNGATECODE,
		Socket:        socket,
		GSocketIdx:    socketIdx,
		Ident:         protocol.GM_OPEN,
		UserListIndex: int32(userIdx),
		Length:        0,
	}

	headerData := msgHeader.Pack()

	logger.Info("Sending GM_OPEN response",
		zap.Int32("socket", socket),
		zap.Int("userIdx", userIdx),
		zap.ByteString("header", headerData),
	)

	_, err := sess.Conn.Write(headerData)
	if err != nil {
		logger.Error("Failed to send GM_OPEN response", zap.Error(err))
	}
}

func sendServerVersion(sess *network.GateSession) {
	nRunHuman := byte(0)
	nRunMon := byte(0)
	nRunNpc := byte(0)
	nWarRunAll := byte(0)

	recog := int32(nRunHuman) | (int32(nRunMon) << 8) | (int32(nRunNpc) << 16) | (int32(nWarRunAll) << 24)
	param := uint16(0x0005)

	serverConfig := &protocol.TServerConfig{
		BtShowClientItemStyle: 0,
		BoAllowItemAddValue:   1,
		BoAllowItemTime:       1,
		BoAllowItemAddPoint:   1,
		BoCheckSpeedHack:      0,
		NGreenNumber:          20,
		BoRUNHUMAN:            1,
		BoRUNMON:              1,
		BoRunNpc:              1,
		BoChgSpeed:            1,
		NFireDelayTime:        10000,
		NKTZDelayTime:         10000,
		NPKJDelayTime:         10000,
		NSkill50DelayTime:     5000,
		NZRJFDelayTime:        10000,
		NMaxLevel:             999,
		BoAllowPlayerAutoPot:  0,
	}

	configData := []byte(protocol.EncodeBuffer(serverConfig.Pack()))
	msgData := make([]byte, protocol.SizeDefaultMessage+len(configData))
	binary.LittleEndian.PutUint32(msgData[0:4], uint32(recog))
	binary.LittleEndian.PutUint16(msgData[4:6], protocol.SM_SERVERCONFIG)
	binary.LittleEndian.PutUint16(msgData[6:8], param)
	copy(msgData[protocol.SizeDefaultMessage:], configData)

	sess.Send(network.EncodePacket(msgData))
}

func sendMapInfo(sess *network.GateSession, player *actor.Player) {
	msg := &protocol.TDefaultMessage{Ident: protocol.SM_MAPDESCRIPTION}
	data := append(msg.Pack(), encodeTextBody(player.MapName)...)
	sess.Send(network.EncodePacket(data))

	m := MapMgr.GetMap(player.MapName)
	if m == nil {
		return
	}

	snow := uint16(0)
	if m.Flag.SNOW {
		snow = 1
	}
	sendMessage(sess, protocol.SM_SENDSNOW, uint16(m.Flag.SNOWLEVEL), snow, 0, 0)

	fog := uint16(0)
	if m.Flag.M3FOG {
		fog = 1
	}
	sendMessage(sess, protocol.SM_SENDM3FOG, uint16(m.Flag.M3FOGCOLOUR), fog, 0, 0)
}

func sendHealth(sess *network.GateSession, player *actor.Player) {
	if sess == nil || player == nil {
		return
	}
	health := &protocol.THealth{HP: player.HP, MP: player.MP, MaxHP: player.MaxHP}
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_HEALTHSPELLCHANGED,
		Recog: player.ID,
	}
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(health.Pack()))...)
	sess.Send(network.EncodePacket(data))
}

func sendWeight(sess *network.GateSession, player *actor.Player) {
	if sess == nil || player == nil {
		return
	}
	sendMessage(sess, protocol.SM_WEIGHTCHANGED,
		player.Ability.WearWeight, player.Ability.HandWeight, 0, int32(player.Ability.Weight))
}

func sendPacket(sess *network.GateSession, ident uint16, data []byte) {
	msg := make([]byte, protocol.SizeDefaultMessage+len(data))
	binary.LittleEndian.PutUint32(msg[0:4], 0)
	binary.LittleEndian.PutUint16(msg[4:6], ident)
	copy(msg[protocol.SizeDefaultMessage:], data)
	sess.Send(network.EncodePacket(msg))
}

func makeWord(lo, hi byte) uint16 {
	return uint16(lo) | uint16(hi)<<8
}

func sendAbility(sess *network.GateSession, player *actor.Player) {
	if sess == nil || player == nil {
		return
	}
	ability := player.GetAbility()
	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_ABILITY,
		Recog:  player.Gold,
		Param:  makeWord(byte(player.Job), 99),
		Tag:    uint16(uint32(player.GameGold) & 0xFFFF),
		Series: uint16((uint32(player.GameGold) >> 16) & 0xFFFF),
	}
	data := append(msg.Pack(), []byte(protocol.EncodeBuffer(ability.Pack()))...)
	sess.Send(network.EncodePacket(data))
}

func sendSubAbility(sess *network.GateSession, player *actor.Player) {
	if sess == nil || player == nil {
		return
	}
	ab := &player.AddAbility
	sendMessage(sess, protocol.SM_SUBABILITY,
		makeWord(byte(ab.HitPoint), byte(ab.SpeedPoint)),
		makeWord(byte(ab.AntiPoison), byte(ab.PoisonRecover)),
		makeWord(byte(ab.HealthRecover), byte(ab.SpellRecover)),
		makeLong(uint16(ab.AntiMagic), 0))
}

func sendGoldChanged(sess *network.GateSession, gold int32) {
	if sess == nil {
		return
	}
	var gameGold int32
	if sd := Sessions[sess.SessionID]; sd != nil && sd.Player != nil {
		gameGold = sd.Player.GameGold
	}
	sendMessage(sess, protocol.SM_GOLDCHANGED,
		uint16(uint32(gameGold)&0xFFFF), uint16((uint32(gameGold)>>16)&0xFFFF), 0, gold)
}

func sendUserCastle(sess *network.GateSession, castleType byte) {
	if sess == nil {
		return
	}
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_USERCASTLE,
		Param: uint16(castleType),
	}
	sess.Send(network.EncodePacket(msg.Pack()))
}

func sendUseItems(sess *network.GateSession, player *actor.Player) {
	if sess == nil || player == nil {
		return
	}
	var body []byte
	for i, it := range player.UseItems {
		if it.MakeIndex == 0 {
			continue
		}
		attr := item.GetItemByIndex(int(it.Index))
		if attr == nil {
			continue
		}
		std := itemAttrToStdItemWith(attr, &it)
		clientItem := protocol.NewClientItem(std, it.MakeIndex, it.Dura, it.DuraMax)
		body = append(body, []byte(fmt.Sprintf("%d/", i))...)
		body = append(body, []byte(protocol.EncodeBuffer(clientItem.Pack()))...)
		body = append(body, '/')
	}
	if len(body) == 0 {
		return
	}
	sendPacket(sess, protocol.SM_SENDUSEITEMS, body)
}

func sendBagItems(sess *network.GateSession, player *actor.Player) {
	if sess == nil || player == nil {
		return
	}
	var body []byte
	for _, bagItem := range player.BagItems {
		if bagItem == nil {
			continue
		}
		attr := item.GetItemByIndex(int(bagItem.Index))
		if attr == nil {
			continue
		}
		std := itemAttrToStdItemWith(attr, bagItem)
		clientItem := protocol.NewClientItem(std, bagItem.MakeIndex, bagItem.Dura, bagItem.DuraMax)
		body = append(body, []byte(protocol.EncodeBuffer(clientItem.Pack()))...)
		body = append(body, '/')
	}
	sendPacket(sess, protocol.SM_BAGITEMS, body)
}

func clientItemBody(itemObj *actor.TItem) []byte {
	if itemObj == nil {
		return nil
	}
	attr := item.GetItemByIndex(int(itemObj.Index))
	if attr == nil {
		return nil
	}
	std := itemAttrToStdItemWith(attr, itemObj)
	clientItem := protocol.NewClientItem(std, itemObj.MakeIndex, itemObj.Dura, itemObj.DuraMax)
	return []byte(protocol.EncodeBuffer(clientItem.Pack()))
}

func sendDelItem(sess *network.GateSession, itemObj *actor.TItem) {
	if sess == nil || itemObj == nil {
		return
	}
	data := clientItemBody(itemObj)
	if data == nil {
		return
	}
	sendPacket(sess, protocol.SM_DELITEM, data)
}

func sendItemShow(sess *network.GateSession, drop *item.ItemDrop) {
	if drop == nil || drop.Item == nil {
		return
	}
	name, looks := drop.Item.Name, uint16(0)
	if attr := item.GetItemByIndex(int(drop.Item.Index)); attr != nil {
		name, looks = attr.Name, attr.Looks
	}

	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_ITEMSHOW,
		Recog:  drop.MakeIndex,
		Param:  uint16(drop.X),
		Tag:    uint16(drop.Y),
		Series: looks,
	}
	data := append(msg.Pack(), encodeTextBody(name)...)
	sess.Send(network.EncodePacket(data))
}

func sendItemHide(sess *network.GateSession, drop *item.ItemDrop) {
	if drop == nil {
		return
	}
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_ITEMHIDE,
		Recog: drop.MakeIndex,
	}
	sess.Send(network.EncodePacket(msg.Pack()))
}

func sendDropItemFail(sess *network.GateSession) {
	sendMessage(sess, protocol.SM_DROPITEM_FAIL, 0, 0, 0, 0)
}

func sendDropItemSuccess(sess *network.GateSession) {
	sendMessage(sess, protocol.SM_DROPITEM_SUCCESS, 0, 0, 0, 0)
}

func handleDropGold(sess *network.GateSession, sd *SessionData, gold int32) {
	if sd == nil || sd.Player == nil {
		return
	}

	if gold <= 0 || gold > sd.Player.Gold {
		logger.Debug("Drop gold: invalid amount",
			zap.Int32("gold", gold),
			zap.Int32("playerGold", sd.Player.Gold),
		)
		return
	}

	sd.Player.Gold -= gold

	logger.Info("Player dropped gold",
		zap.String("player", sd.Player.Name),
		zap.Int32("gold", gold),
	)

	sendGoldChanged(sess, sd.Player.Gold)
}

func sendGroupMessage(sess *network.GateSession, fromName, message string) {
	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_GROUPMESSAGE,
		Param:  makeWord(0, 0),
		Series: 1,
	}
	data := append(msg.Pack(), encodeTextBody(fromName+": "+message)...)
	sess.Send(network.EncodePacket(data))
}

func sendGuildMessage(sess *network.GateSession, fromName, message string) {
	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_GUILDMESSAGE,
		Param:  makeWord(0, 0),
		Series: 1,
	}
	data := append(msg.Pack(), encodeTextBody(fromName+": "+message)...)
	sess.Send(network.EncodePacket(data))
}

func sendSystemMessage(sess *network.GateSession, message string) {
	sendSystemMessageColor(sess, message, 0, 0)
}

// sendSystemMessageColor 发送带前景/背景色的系统消息（Param/Tag 为颜色字节）。
func sendSystemMessageColor(sess *network.GateSession, message string, fg, bg byte) {
	if sess == nil || message == "" {
		return
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SYSMESSAGE,
		Param: uint16(fg),
		Tag:   uint16(bg),
	}
	data := append(msg.Pack(), encodeTextBody(message)...)
	sess.Send(network.EncodePacket(data))
}

func handleLoginServerConnection(serverCfg *config.ServerConfig) {
	for {
		if serverCfg == nil {
			logger.Warn("serverCfg is nil, retrying in 5s")
			time.Sleep(5 * time.Second)
			continue
		}
		loginSrvAddr := fmt.Sprintf("127.0.0.1:%d", serverCfg.LoginSrv.Port)

		conn, err := net.DialTimeout("tcp", loginSrvAddr, 5*time.Second)
		if err != nil {
			logger.Warn("Failed to connect to LoginSrv, retrying in 5s", zap.Error(err))
			time.Sleep(5 * time.Second)
			continue
		}

		logger.Info("Connected to LoginSrv", zap.String("addr", loginSrvAddr))

		buf := make([]byte, 8192)
		for {
			conn.SetReadDeadline(time.Now().Add(30 * time.Second))
			n, err := conn.Read(buf)
			if err != nil {
				logger.Warn("LoginSrv connection lost, reconnecting", zap.Error(err))
				break
			}

			data := buf[:n]
			processLoginServerMessage(data)
		}
	}
}

func processLoginServerMessage(data []byte) {
	logger.Debug("Received from LoginSrv", zap.ByteString("data", data))

	if len(data) < 6 {
		return
	}

	header := binary.LittleEndian.Uint32(data[0:4])
	if header != 0xAA55AA55 {
		logger.Warn("Invalid header from LoginSrv", zap.Uint32("header", header))
		return
	}

	msgID := binary.LittleEndian.Uint16(data[4:6])
	logger.Info("LoginSrv message", zap.Uint16("msgID", msgID))

	switch msgID {
	case protocol.SS_OPENSESSION:
		if len(data) > 6 {
			msg := string(data[6:])
			parts := strings.Split(msg, "/")
			if len(parts) >= 2 {
				sessionID := 0
				fmt.Sscanf(parts[1], "%d", &sessionID)
				account := parts[0]

				SessionMapLock.Lock()
				if SessionMap == nil {
					SessionMap = make(map[int]string)
				}
				SessionMap[sessionID] = account
				SessionMapLock.Unlock()

				logger.Info("Session opened", zap.Int("sessionID", sessionID), zap.String("account", account))
			}
		}
	case protocol.SS_CLOSESESSION:
		if len(data) > 6 {
			msg := string(data[6:])
			parts := strings.Split(msg, "/")
			if len(parts) >= 2 {
				sessionID := 0
				fmt.Sscanf(parts[1], "%d", &sessionID)

				SessionMapLock.Lock()
				delete(SessionMap, sessionID)
				SessionMapLock.Unlock()

				logger.Info("Session closed", zap.Int("sessionID", sessionID))
			}
		}
	}
}
