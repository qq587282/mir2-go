package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mir2go/mir2/pkg/protocol"
)

const (
	loginGateAddr = "127.0.0.1:7000"
	selGateAddr   = "127.0.0.1:7100"
	runGateAddr   = "127.0.0.1:7200"
)

type packet struct {
	ident  uint16
	recog  int32
	param  uint16
	tag    uint16
	series uint16
	raw    []byte
	body   []byte
}

type client struct {
	name string
	conn net.Conn
	code int
	ch   chan packet
}

type loginState struct {
	client  *client
	account string
	char    string
	mapName string
	x       int
	y       int
	id      int32
	packets []packet
}

var failed int

func check(cond bool, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	if cond {
		fmt.Printf("[PASS] %s\n", msg)
		return
	}
	failed++
	fmt.Printf("[FAIL] %s\n", msg)
}

func main() {
	account := "test"
	charName := "ProbeChar"

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "hero":
			state, err := fullLogin(account, fmt.Sprintf("Hero%05d", time.Now().UnixNano()%100000))
			if err != nil {
				fatal("hero-only login failed: %v", err)
			}
			runHeroTests(state)
			if failed > 0 {
				fatal("%d check(s) failed", failed)
			}
			fmt.Println("hero-only checks passed")
			return
		case "guild":
			state, err := fullLogin(account, "GuildMain")
			if err != nil {
				fatal("guild-only login failed: %v", err)
			}
			runGuildTests(account, state)
			if failed > 0 {
				fatal("%d check(s) failed", failed)
			}
			fmt.Println("guild-only checks passed")
			return
		case "group":
			a, err := fullLogin(account, fmt.Sprintf("GrpA%05d", time.Now().UnixNano()%100000))
			if err != nil {
				fatal("group-only login A failed: %v", err)
			}
			b, err := fullLogin(account, fmt.Sprintf("GrpB%05d", time.Now().UnixNano()%100000))
			if err != nil {
				fatal("group-only login B failed: %v", err)
			}
			a.client.send(protocol.CM_CREATEGROUP, 0, 0, 0, 0, b.char)
			pa := a.client.collect(1600 * time.Millisecond)
			pb := b.client.collect(1600 * time.Millisecond)
			check(findPacket(pa, protocol.SM_CREATEGROUP_OK) != nil, "group created")
			check(findPacket(pb, protocol.SM_GROUPMEMBERS) != nil, "partner received group members")
			a.client.send(protocol.CM_DELGROUPMEMBER, 0, 0, 0, 0, b.char)
			pa = a.client.collect(1600 * time.Millisecond)
			check(findPacket(pa, protocol.SM_GROUPDELMEM_OK) != nil, "group member removed")
			if failed > 0 {
				fatal("%d check(s) failed", failed)
			}
			fmt.Println("group-only checks passed")
			return
		}
	}

	if weaponIdx, name, ok := findEquipItem(); ok {
		fmt.Printf("using equipment index %d (%s)\n", weaponIdx, name)
	}

	runAccountTests()

	first, err := fullLogin(account, charName)
	if err != nil {
		fatal("login failed: %v", err)
	}
	defer first.client.close()

	check(first.mapName != "", "SM_NEWMAP delivered map name %q", first.mapName)
	check(first.id != 0, "SM_LOGON delivered player id %d", first.id)

	runMovementTests(first.client, first)
	runChatTests(first.client, first)

	_, medOK := testMakeItem(first.client, 1)
	check(medOK, "CM_SAY @make 1 delivered SM_ADDITEM")

	runMerchantTests(first.client)
	runDeletedCharTests(account)

	if weaponIdx, _, ok := findEquipItem(); ok {
		eqMake, eqOK := testMakeItem(first.client, weaponIdx)
		check(eqOK, "CM_SAY @make %d delivered SM_ADDITEM", weaponIdx)
		if eqOK {
			runEquipTests(first.client, eqMake)
		}
	}

	runSkillTests(first.client, first)

	if medOK {
		dropMake, dropOK := testMakeItem(first.client, 1)
		check(dropOK, "drop test item delivered")
		if dropOK {
			runDropPickupTests(first.client, dropMake, first)
		}
	}

	runMultiClientTests(account, first)
	runCombatTests(first.client, first)
	runMapGateTests(first.client, first)
	runGuildTests(account, first)

	fmt.Println("--- reconnect to verify persistence ---")
	first.client.close()
	time.Sleep(3000 * time.Millisecond)

	second, err := fullLogin(account, charName)
	if err != nil {
		fatal("relogin failed: %v", err)
	}
	defer second.client.close()

	pkts := second.packets
	bagItems := findPacket(pkts, protocol.SM_BAGITEMS)
	if bagItems == nil || countEncodedChunks(bagItems.raw) == 0 {
		second.client.send(protocol.CM_QUERYBAGITEMS, 0, 0, 0, 0, "")
		pkts = append(pkts, second.client.collect(2500*time.Millisecond)...)
		bagItems = findPacket(pkts, protocol.SM_BAGITEMS)
	}
	useItems := findPacket(pkts, protocol.SM_SENDUSEITEMS)
	check(useItems != nil && countEncodedChunks(useItems.raw) > 0, "persisted equipment delivered after relogin")
	check(bagItems != nil && countEncodedChunks(bagItems.raw) > 0, "persisted bag items delivered after relogin (%d chunks)", rawChunkCount(bagItems))

	second.client.send(protocol.CM_CLICKNPC, noahNPCID, 0, 0, 0, "")
	second.client.collect(900 * time.Millisecond)
	second.client.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0, "@getback")
	pkts = second.client.collect(1400 * time.Millisecond)
	storage := findPacket(pkts, protocol.SM_SAVEITEMLIST)
	check(storage != nil && countEncodedChunks(storage.raw) > 0, "persisted storage items delivered after relogin")

	second.client.send(protocol.CM_OPENGUILDDLG, 0, 0, 0, 0, "")
	pkts = second.client.collect(1400 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_OPENGUILDDLG) != nil, "guild membership restored after relogin")

	if failed > 0 {
		fatal("%d check(s) failed", failed)
	}
	fmt.Println("all end-to-end checks passed")
}

func fatal(format string, args ...interface{}) {
	fmt.Printf("[ERROR] "+format+"\n", args...)
	os.Exit(1)
}

func findEquipItem() (int, string, bool) {
	data, err := os.ReadFile("envir/StdItem.txt")
	if err != nil {
		return 0, "", false
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines[1:] {
		fields := strings.Split(line, ",")
		if len(fields) < 15 {
			continue
		}
		idx, err1 := strconv.Atoi(strings.TrimSpace(fields[0]))
		mode, err2 := strconv.Atoi(strings.TrimSpace(fields[2]))
		need, err3 := strconv.Atoi(strings.TrimSpace(fields[14]))
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		if idx <= 1 || need > 1 {
			continue
		}
		if mode == 10 || mode == 5 || mode == 6 {
			return idx, strings.TrimSpace(fields[1]), true
		}
	}
	return 0, "", false
}

func runAccountTests() {
	fmt.Println("--- account create / password change ---")

	c, err := newClient("logingate-account", loginGateAddr)
	if err != nil {
		check(false, "connect login gate for account test: %v", err)
		return
	}
	defer c.close()

	account := fmt.Sprintf("probe%d", time.Now().UnixNano()%100000000)
	raw := make([]byte, 174)
	putProbeShortString(raw, 0, 31, account)
	putProbeShortString(raw, 31, 17, "secret")
	putProbeShortString(raw, 48, 21, "Probe Account")
	putProbeShortString(raw, 133, 41, "probe@example.com")

	c.send(protocol.CM_ADDNEWUSER, 0, 0, 0, 0, string(raw))
	check(findPacket(c.collect(1200*time.Millisecond), protocol.SM_NEWID_SUCCESS) != nil,
		"CM_ADDNEWUSER created account")

	c.send(protocol.CM_CHANGEPASSWORD, 0, 0, 0, 0, account+"\tsecret\tnewsecret")
	check(findPacket(c.collect(1200*time.Millisecond), protocol.SM_CHGPASSWD_SUCCESS) != nil,
		"CM_CHANGEPASSWORD changed password")

	c.send(107, 0, 0, 0, 0, "")
	c.collect(1200 * time.Millisecond)
	c.send(104, 0, 0, 0, 0, "Server1")
	c.collect(1200 * time.Millisecond)
	c.send(2001, 0, 0, 0, 0, account+"/newsecret")
	check(findPacket(c.collect(1600*time.Millisecond), protocol.SM_PASSOK_SELECTSERVER) != nil,
		"login with updated password")
}

func putProbeShortString(buf []byte, offset, size int, value string) {
	if offset < 0 || offset+size > len(buf) {
		return
	}
	if len(value) > size-1 {
		value = value[:size-1]
	}
	buf[offset] = byte(len(value))
	copy(buf[offset+1:offset+1+len(value)], value)
}

func fullLogin(account, charName string) (*loginState, error) {
	fmt.Println("--- login gate ---")
	lg, err := newClient("logingate", loginGateAddr)
	if err != nil {
		return nil, fmt.Errorf("connect login gate: %w", err)
	}

	lg.send(107, 0, 0, 0, 0, "")
	if findPacket(lg.collect(800*time.Millisecond), protocol.SM_SERVERNAME) == nil {
		lg.close()
		return nil, fmt.Errorf("SM_SERVERNAME not received")
	}

	lg.send(104, 0, 0, 0, 0, "Server1")
	if findPacket(lg.collect(800*time.Millisecond), protocol.SM_SELECTSERVER_OK) == nil {
		lg.close()
		return nil, fmt.Errorf("SM_SELECTSERVER_OK not received")
	}

	lg.send(2001, 0, 0, 0, 0, account+"/testpass")
	pkts := lg.collect(2000 * time.Millisecond)
	if findPacket(pkts, protocol.SM_PASSWD_FAIL) != nil {
		lg.close()
		return nil, fmt.Errorf("password rejected")
	}
	if findPacket(pkts, protocol.SM_PASSOK_SELECTSERVER) == nil {
		lg.close()
		return nil, fmt.Errorf("SM_PASSOK_SELECTSERVER not received")
	}
	lg.close()

	fmt.Println("--- selection gate ---")
	sel, err := newClient("selgate", selGateAddr)
	if err != nil {
		return nil, fmt.Errorf("connect sel gate: %w", err)
	}
	defer sel.close()

	sel.send(protocol.CM_QUERYCHR, 0, 0, 0, 0, account+"/0")
	pkts = sel.collect(2000 * time.Millisecond)
	query := findPacket(pkts, protocol.SM_QUERYCHR)
	if query == nil {
		return nil, fmt.Errorf("SM_QUERYCHR not received")
	}

	if !charListContains(query.raw, charName) {
		sel.send(protocol.CM_NEWCHR, 0, 0, 0, 0, fmt.Sprintf("%s/%s/0/0/0", account, charName))
		createPkts := sel.collect(2000 * time.Millisecond)
		if findPacket(createPkts, protocol.SM_NEWCHR_SUCCESS) == nil {
			return nil, fmt.Errorf("character creation failed: %v", identList(createPkts))
		}

		sel.send(protocol.CM_QUERYCHR, 0, 0, 0, 0, account+"/0")
		pkts = sel.collect(2000 * time.Millisecond)
		query = findPacket(pkts, protocol.SM_QUERYCHR)
		if query == nil || !charListContains(query.raw, charName) {
			return nil, fmt.Errorf("character %s missing after creation", charName)
		}
	}

	sel.send(protocol.CM_SELCHR, 0, 0, 0, 0, account+"/"+charName)
	pkts = sel.collect(4000 * time.Millisecond)
	if findPacket(pkts, protocol.SM_STARTFAIL) != nil {
		return nil, fmt.Errorf("SM_STARTFAIL received")
	}
	start := findPacket(pkts, protocol.SM_STARTPLAY)
	if start == nil {
		return nil, fmt.Errorf("SM_STARTPLAY not received: %v", identList(pkts))
	}

	fmt.Println("--- run gate ---")
	rg, err := newClient("rungate", runGateAddr)
	if err != nil {
		return nil, fmt.Errorf("connect run gate: %w", err)
	}

	cert := int32(0)
	runLogin := fmt.Sprintf("**%s/%s/%d/%d/%d/%d",
		account, charName,
		int64(cert)^0x3EB2C5CC, int64(cert)^0x54B163FD,
		20130126, 0)
	rg.sendRunLogin(runLogin)

	pkts = rg.collect(4000 * time.Millisecond)
	if findPacket(pkts, protocol.SM_STARTFAIL) != nil {
		rg.close()
		return nil, fmt.Errorf("run login rejected")
	}

	newMap := findPacket(pkts, protocol.SM_NEWMAP)
	logon := findPacket(pkts, protocol.SM_LOGON)
	if newMap == nil || logon == nil {
		rg.close()
		return nil, fmt.Errorf("login sequence incomplete: %v", identList(pkts))
	}

	state := &loginState{
		client:  rg,
		account: account,
		char:    charName,
		mapName: string(newMap.body),
		x:       int(logon.param),
		y:       int(logon.tag),
		id:      logon.recog,
		packets: pkts,
	}
	if len(logon.body) >= 16 {
		state.id = int32(binary.LittleEndian.Uint32(logon.body[12:16]))
	}
	fmt.Printf("logged in as %s on map %s at (%d,%d) id=%d\n",
		charName, state.mapName, state.x, state.y, state.id)
	return state, nil
}

func runMovementTests(c *client, state *loginState) {
	fmt.Println("--- movement / action ---")

	offsets := [8][2]int{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}
	moved := false
	for dir, off := range offsets {
		nx, ny := state.x+off[0], state.y+off[1]
		c.send(protocol.CM_WALK, makeLong(nx, ny), 0, uint16(dir), 0, "")
		pkts := c.collect(900 * time.Millisecond)
		if findPacket(pkts, protocol.SM_MOVEFAIL) != nil {
			continue
		}
		if findPacket(pkts, protocol.SM_WALK) == nil {
			continue
		}
		state.x, state.y = nx, ny
		moved = true
		break
	}
	check(moved, "CM_WALK moved player to (%d,%d)", state.x, state.y)

	ran := false
	for dir, off := range offsets {
		nx, ny := state.x+off[0], state.y+off[1]
		c.send(protocol.CM_RUN, makeLong(nx, ny), 0, uint16(dir), 0, "")
		pkts := c.collect(900 * time.Millisecond)
		if findPacket(pkts, protocol.SM_RUN) == nil {
			continue
		}
		state.x, state.y = nx, ny
		ran = true
		break
	}
	check(ran, "CM_RUN moved player to (%d,%d)", state.x, state.y)

	c.send(protocol.CM_TURN, makeLong(state.x, state.y), 0, 4, 0, "")
	check(findPacket(c.collect(900*time.Millisecond), protocol.SM_TURN) != nil, "CM_TURN broadcast SM_TURN")

	c.send(protocol.CM_HIT, makeLong(state.x, state.y), 0, 4, 0, "")
	check(findPacket(c.collect(900*time.Millisecond), protocol.SM_HIT) != nil, "CM_HIT broadcast SM_HIT")

	c.send(protocol.CM_SITDOWN, makeLong(state.x, state.y), 0, 4, 0, "")
	check(findPacket(c.collect(900*time.Millisecond), protocol.SM_SITDOWN) != nil, "CM_SITDOWN broadcast SM_SITDOWN")

	c.send(protocol.CM_QUERYUSERNAME, state.id, 0, 0, 0, "")
	check(findPacket(c.collect(900*time.Millisecond), protocol.SM_USERNAME) != nil, "CM_QUERYUSERNAME returned SM_USERNAME")
}

func runChatTests(c *client, state *loginState) {
	fmt.Println("--- chat ---")
	c.send(protocol.CM_SAY, 0, 0, 0, 0, "probe-chat")
	check(findPacket(c.collect(900*time.Millisecond), protocol.SM_HEAR) != nil, "CM_SAY broadcast SM_HEAR")
}

const (
	noahNPCID = int32(100034)
	drugName  = "(HP)DrugSmall"
)

func runDeletedCharTests(account string) {
	fmt.Println("--- deleted character query / restore ---")
	const tempName = "DelProbe"

	sel, err := newClient("selgate-deleted", selGateAddr)
	if err != nil {
		check(false, "connect selection gate for deleted char test: %v", err)
		return
	}
	defer sel.close()

	sel.send(protocol.CM_NEWCHR, 0, 0, 0, 0, fmt.Sprintf("%s/%s/0/0/0", account, tempName))
	sel.collect(1300 * time.Millisecond)

	sel.send(protocol.CM_DELCHR, 0, 0, 0, 0, account+"/"+tempName)
	sel.collect(1300 * time.Millisecond)

	sel.send(protocol.CM_QUERYDELCHR, 0, 0, 0, 0, account)
	pkts := sel.collect(1600 * time.Millisecond)
	found := findPacket(pkts, protocol.SM_FINDDELCHR)
	check(found != nil && found.recog >= 1 && len(found.raw) >= 21,
		"CM_QUERYDELCHR returned deleted character list")

	sel.send(protocol.CM_RESTORECHR, 0, 0, 0, 0, account+"/"+tempName)
	pkts = sel.collect(1600 * time.Millisecond)
	restored := findPacket(pkts, protocol.SM_QUERYCHR)
	check(restored != nil && charListContains(restored.raw, tempName),
		"CM_RESTORECHR restored character")
}

func bagHasMakeIndex(c *client, makeIndex int32) bool {
	c.send(protocol.CM_QUERYBAGITEMS, 0, 0, 0, 0, "")
	for _, p := range c.collect(1600 * time.Millisecond) {
		if p.ident != protocol.SM_BAGITEMS {
			continue
		}
		for _, part := range strings.Split(string(p.raw), "/") {
			if strings.TrimSpace(part) == "" {
				continue
			}
			raw, err := protocol.DecodeBuffer(part)
			if err != nil || len(raw) < 145 {
				continue
			}
			if int32(binary.LittleEndian.Uint32(raw[141:145])) == makeIndex {
				return true
			}
		}
	}
	return false
}

func runMarketTests(first, second *loginState) {
	fmt.Println("--- consignment market ---")

	a, b := first.client, second.client

	medMake := int32(0)
	for i := 0; i < 3; i++ {
		makeIndex, ok := testMakeItem(a, 1)
		if !ok {
			check(false, "market funding item missing")
			return
		}
		medMake = makeIndex
		a.send(protocol.CM_USERSELLITEM, noahNPCID, loWord(makeIndex), hiWord(makeIndex), 0, drugName)
		a.collect(1000 * time.Millisecond)
	}

	marketMake, ok := testMakeItem(a, 1)
	if !ok {
		check(false, "market item missing")
		return
	}

	a.send(protocol.CM_SENDSELLOFFITEM, noahNPCID, loWord(marketMake), hiWord(marketMake), 0,
		fmt.Sprintf("100/%s", drugName))
	pkts := a.collect(1400 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_SENDUSERSELLOFFITEM_OK) != nil, "listed item on consignment market")

	a.send(protocol.CM_SENDSELLOFFGOODSLIST, 6, 0, 0, 0, "")
	pkts = a.collect(1400 * time.Millisecond)
	list := findPacket(pkts, protocol.SM_SENDSELLOFFGOODSLIST)
	check(list != nil && countEncodedChunks(list.raw) > 0, "seller consignment list contains item")

	b.send(protocol.CM_SENDSELLOFFGOODSLIST, 0, 0, 0, 0, "")
	pkts = b.collect(1400 * time.Millisecond)
	list = findPacket(pkts, protocol.SM_SENDSELLOFFGOODSLIST)
	check(list != nil && countEncodedChunks(list.raw) > 0, "market list visible to buyer")

	if medMake != 0 {
		a.send(protocol.CM_SAY, 0, 0, 0, 0, "@Recall "+second.char)
		a.collect(1000 * time.Millisecond)
		b.collect(1000 * time.Millisecond)
	}
	a.send(protocol.CM_DEALTRY, 0, 0, 0, 0, second.char)
	a.collect(1400 * time.Millisecond)
	b.collect(1400 * time.Millisecond)
	a.send(protocol.CM_DEALCHGGOLD, 100, 0, 0, 0, "")
	pkts = a.collect(1400 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_DEALCHGGOLD_OK) != nil, "trade gold added by seller")
	a.send(protocol.CM_DEALEND, 0, 0, 0, 0, "")
	a.collect(1000 * time.Millisecond)
	b.send(protocol.CM_DEALEND, 0, 0, 0, 0, "")
	a.collect(1400 * time.Millisecond)
	b.collect(1400 * time.Millisecond)

	b.send(protocol.CM_SENDBUYSELLOFFITEM, 0, loWord(marketMake), hiWord(marketMake), 0, drugName)
	pkts = b.collect(1600 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_SENDBUYSELLOFFITEM_OK) != nil, "buyer purchased consignment item")
	check(bagHasMakeIndex(b, marketMake), "consignment item arrived in buyer bag")

	a.send(protocol.CM_SENDGETSELLITEMGOLD, 0, loWord(marketMake), hiWord(marketMake), 0, drugName)
	pkts = a.collect(1600 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_GOLDCHANGED) != nil, "seller collected consignment gold")

	a.collect(900 * time.Millisecond)
}

func runCombatTests(c *client, state *loginState) {
	fmt.Println("--- monster combat ---")

	killed := false
	gainedExp := false
	for dir := 0; dir < 8 && !killed; dir++ {
		c.send(protocol.CM_TURN, makeLong(state.x, state.y), 0, uint16(dir), 0, "")
		c.collect(500 * time.Millisecond)
		c.send(protocol.CM_SAY, 0, 0, 0, 0, "@MOB BugBat")
		c.send(protocol.CM_HIT, makeLong(state.x, state.y), 0, uint16(dir), 0, "")
		pkts := c.collect(1800 * time.Millisecond)
		if findPacket(pkts, protocol.SM_DEATH) != nil {
			killed = true
			if findPacket(pkts, protocol.SM_WINEXP) != nil {
				gainedExp = true
			} else if findPacket(c.collect(1000*time.Millisecond), protocol.SM_WINEXP) != nil {
				gainedExp = true
			}
		}
	}
	check(killed, "CM_HIT killed spawned monster and broadcast SM_DEATH")
	check(gainedExp, "killing monster sent SM_WINEXP")
}

func runGuildTests(account string, first *loginState) {
	fmt.Println("--- guild create / open / add member ---")

	charName := fmt.Sprintf("Gld%05d", time.Now().UnixNano()%100000)
	third, err := fullLogin(account, charName)
	if err != nil {
		check(false, "guild test client login failed: %v", err)
		return
	}
	defer third.client.close()

	third.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@AddGold 1000000")
	third.client.collect(1200 * time.Millisecond)

	guildName := fmt.Sprintf("G%05d", time.Now().UnixNano()%100000)
	third.client.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0,
		"@@buildguildnow\r"+guildName)
	pkts := third.client.collect(2000 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_BUILDGUILD_OK) != nil, "guild created through merchant dialog")
	check(findPacket(pkts, protocol.SM_CHANGEGUILDNAME) != nil, "guild name broadcast to founder")

	third.client.send(protocol.CM_OPENGUILDDLG, 0, 0, 0, 0, "")
	pkts = third.client.collect(1400 * time.Millisecond)
	guildDlg := findPacket(pkts, protocol.SM_OPENGUILDDLG)
	check(guildDlg != nil && strings.Contains(string(guildDlg.body), guildName), "guild dialog opens for founder with guild info")

	third.client.send(protocol.CM_GUILDADDMEMBER, 0, 0, 0, 0, first.char)
	pkts = third.client.collect(1600 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_GUILDADDMEMBER_OK) != nil, "guild member added")

	third.client.send(protocol.CM_GUILDUPDATERANKINFO, 0, 0, 0, 0,
		"#1 <掌门>\r"+charName+"\r#4 <会员>\r"+first.char)
	pkts = third.client.collect(1600 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_SENDGUILDMEMBERLIST) != nil, "guild rank info updated")

	first.client.send(protocol.CM_OPENGUILDDLG, 0, 0, 0, 0, "")
	pkts = first.client.collect(1400 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_OPENGUILDDLG) != nil, "added member can open guild dialog")

	third.client.send(protocol.CM_CLICKNPC, 100, 0, 0, 0, "")
	pkts = third.client.collect(1600 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_MERCHANTSAY) != nil, "castle official dialog opened")

	third.client.send(protocol.CM_MERCHANTDLGSELECT, 100, 0, 0, 0, "@攻城登记")
	pkts = third.client.collect(1800 * time.Millisecond)
	regOK := false
	var regMessages []string
	for _, p := range pkts {
		if p.ident == protocol.SM_SYSMESSAGE {
			regMessages = append(regMessages, string(p.body))
			if strings.Contains(string(p.body), "已登记") {
				regOK = true
			}
		}
	}
	check(regOK, "guild registered for castle war via NPC dialog (messages=%v)", regMessages)

	third.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@STARTCASTLE")
	pkts = third.client.collect(1800 * time.Millisecond)
	startOK := false
	for _, p := range pkts {
		if p.ident == protocol.SM_SYSMESSAGE && strings.Contains(string(p.body), "攻城战已强制开始") {
			startOK = true
		}
	}
	check(startOK, "castle war force-started")

	third.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@STOPCASTLE")
	third.client.collect(1500 * time.Millisecond)

	third.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@CHANGESABUKLORD SabukWall "+guildName)
	pkts = third.client.collect(1800 * time.Millisecond)
	castlePkt := findPacket(pkts, protocol.SM_USERCASTLE)
	check(castlePkt != nil && castlePkt.param == 1, "castle owner badge set to leader")

	allyChar := fmt.Sprintf("Aly%05d", time.Now().UnixNano()%100000)
	allyState, err := fullLogin(account, allyChar)
	if err != nil {
		check(false, "ally test client login failed: %v", err)
		return
	}
	defer allyState.client.close()

	allyState.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@AddGold 1000000")
	allyState.client.collect(1200 * time.Millisecond)
	allyGuildName := fmt.Sprintf("A%05d", time.Now().UnixNano()%100000)
	allyState.client.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0,
		"@@buildguildnow\r"+allyGuildName)
	pkts = allyState.client.collect(2000 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_BUILDGUILD_OK) != nil, "ally guild created")

	third.client.send(protocol.CM_GUILDALLY, 0, 0, 0, 0, allyGuildName)
	pkts = third.client.collect(1800 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_GUILDMAKEALLY_OK) != nil, "guild alliance formed")
}

func runMapGateTests(c *client, state *loginState) {
	fmt.Println("--- map gate ---")

	c.send(protocol.CM_SAY, 0, 0, 0, 0, "@PositionMove 0 345 186")
	c.collect(1200 * time.Millisecond)

	c.send(protocol.CM_WALK, makeLong(346, 186), 0, 2, 0, "")
	pkts := c.collect(3000 * time.Millisecond)
	gate := findPacket(pkts, protocol.SM_CHANGEMAP)
	check(gate != nil && strings.TrimSpace(string(gate.body)) == "0122",
		"CM_WALK used map gate and entered 0122")
	if gate != nil {
		state.mapName = strings.TrimSpace(string(gate.body))
		state.x = int(gate.param)
		state.y = int(gate.tag)
	}
}

func runMultiClientTests(account string, first *loginState) {
	fmt.Println("--- multi-client trade / group / duel ---")

	second, err := fullLogin(account, "TradeProbe")
	if err != nil {
		check(false, "second client login failed: %v", err)
		return
	}
	defer second.client.close()
	check(findPacket(second.packets, protocol.SM_USERNAME) != nil, "map objects include actor names")

	makeIndex, ok := testMakeItem(first.client, 1)
	if !ok {
		check(false, "trade item missing")
		return
	}

	first.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@Recall "+second.char)
	first.client.collect(900 * time.Millisecond)
	second.client.collect(900 * time.Millisecond)

	first.client.send(protocol.CM_DEALTRY, 0, 0, 0, 0, second.char)
	pktsA := first.client.collect(1400 * time.Millisecond)
	pktsB := second.client.collect(1400 * time.Millisecond)
	check(findPacket(pktsA, protocol.SM_DEALMENU) != nil, "trade request opened deal menu for initiator")
	check(findPacket(pktsB, protocol.SM_DEALMENU) != nil, "trade request opened deal menu for partner")

	first.client.send(protocol.CM_DEALADDITEM, makeIndex, 0, 0, 0, drugName)
	pktsA = first.client.collect(1400 * time.Millisecond)
	pktsB = second.client.collect(1400 * time.Millisecond)
	check(findPacket(pktsA, protocol.SM_DEALADDITEM_OK) != nil, "trade add item succeeded")
	check(findPacket(pktsB, protocol.SM_DEALREMOTEADDITEM) != nil, "partner saw remote trade item")

	first.client.send(protocol.CM_DEALEND, 0, 0, 0, 0, "")
	first.client.collect(1000 * time.Millisecond)
	second.client.send(protocol.CM_DEALEND, 0, 0, 0, 0, "")
	pktsA = first.client.collect(1600 * time.Millisecond)
	pktsB = second.client.collect(1600 * time.Millisecond)
	check(findPacket(pktsA, protocol.SM_DEALSUCCESS) != nil, "trade completed for initiator")
	check(findPacket(pktsB, protocol.SM_DEALSUCCESS) != nil, "trade completed for partner")
	check(bagHasMakeIndex(second.client, makeIndex), "traded item arrived in partner bag")

	runMarketTests(first, second)

	first.client.send(protocol.CM_CREATEGROUP, 0, 0, 0, 0, second.char)
	pktsA = first.client.collect(1400 * time.Millisecond)
	pktsB = second.client.collect(1400 * time.Millisecond)
	check(findPacket(pktsA, protocol.SM_CREATEGROUP_OK) != nil, "group created")
	check(findPacket(pktsB, protocol.SM_GROUPMEMBERS) != nil, "partner received group member list")

	first.client.send(protocol.CM_DELGROUPMEMBER, 0, 0, 0, 0, second.char)
	pktsA = first.client.collect(1400 * time.Millisecond)
	check(findPacket(pktsA, protocol.SM_GROUPDELMEM_OK) != nil, "group member removed")

	first.client.send(protocol.CM_DUELTRY, 0, 0, 0, 0, second.char)
	pktsA = first.client.collect(1400 * time.Millisecond)
	pktsB = second.client.collect(1400 * time.Millisecond)
	check(findPacket(pktsA, protocol.SM_DUELMENU) != nil, "duel request opened menu for initiator")
	check(findPacket(pktsB, protocol.SM_DUELMENU) != nil, "duel request opened menu for partner")

	first.client.send(protocol.CM_DUELCANCEL, 0, 0, 0, 0, "")
	pktsA = first.client.collect(1400 * time.Millisecond)
	pktsB = second.client.collect(1400 * time.Millisecond)
	check(findPacket(pktsA, protocol.SM_DUELCANCEL) != nil, "duel cancelled for initiator")
	check(findPacket(pktsB, protocol.SM_DUELCANCEL) != nil, "duel cancelled for partner")

	runHeroTests(second)
}

func runHeroTests(c *loginState) {
	fmt.Println("--- hero create / logon / logout ---")

	c.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@Level 30")
	c.client.collect(1200 * time.Millisecond)
	c.client.send(protocol.CM_SAY, 0, 0, 0, 0, "@AddGold 1000000")
	c.client.collect(1200 * time.Millisecond)

	c.client.send(protocol.CM_CLICKNPC, 100006, 0, 0, 0, "")
	c.client.collect(2200 * time.Millisecond)
	c.client.send(protocol.CM_MERCHANTDLGSELECT, 100006, 0, 0, 0, "@herostep1")
	c.client.collect(2200 * time.Millisecond)

	c.client.send(protocol.CM_MERCHANTDLGSELECT, 100006, 0, 0, 0, "@CREATEHERO_WARR_MAN")
	c.client.collect(2600 * time.Millisecond)

	c.client.send(protocol.CM_HEROLOGON, 0, 0, 0, 0, "")
	pkts := c.client.collect(3000 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_HEROLOGON) != nil, "hero logged on")

	c.client.send(protocol.CM_HEROLOGOUT, 0, 0, 0, 0, "")
	pkts = c.client.collect(2600 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_HEROLOGOUT) != nil, "hero logged out")

	c.client.send(protocol.CM_HEROLOGON, 0, 0, 0, 0, "")
	pkts = c.client.collect(3000 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_HEROLOGON) != nil, "hero record reused after logout")
}

func runMerchantTests(c *client) {
	fmt.Println("--- merchant / shop / storage ---")

	c.send(protocol.CM_CLICKNPC, noahNPCID, 0, 0, 0, "")
	pkts := c.collect(1200 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_MERCHANTSAY) != nil, "CM_CLICKNPC opened Noah dialog")

	c.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0, "@sell")
	pkts = c.collect(1200 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_SENDUSERSELL) != nil, "@sell opened sell dialog")

	sold := 0
	for i := 0; i < 2; i++ {
		makeIndex, ok := testMakeItem(c, 1)
		if !ok {
			break
		}
		c.send(protocol.CM_USERSELLITEM, noahNPCID,
			loWord(makeIndex), hiWord(makeIndex), 0, drugName)
		if findPacket(c.collect(900*time.Millisecond), protocol.SM_USERSELLITEM_OK) != nil {
			sold++
		}
	}
	check(sold == 2, "sold %d/2 medicines for gold", sold)

	c.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0, "@buy")
	pkts = c.collect(1200 * time.Millisecond)
	goods := findPacket(pkts, protocol.SM_SENDGOODSLIST)
	check(goods != nil && strings.Contains(string(goods.body), drugName), "@buy delivered goods list with %s", drugName)

	c.send(protocol.CM_USERBUYITEM, noahNPCID, 0, 0, 0, drugName)
	pkts = c.collect(1300 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_BUYITEM_SUCCESS) != nil && findPacket(pkts, protocol.SM_ADDITEM) != nil,
		"CM_USERBUYITEM bought %s", drugName)

	c.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0, "@storage")
	pkts = c.collect(1100 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_SENDUSERSTORAGEITEM) != nil, "@storage opened storage dialog")

	storeIndex, ok := testMakeItem(c, 1)
	if !ok {
		check(false, "storage test item missing")
		return
	}
	c.send(protocol.CM_USERSTORAGEITEM, noahNPCID, loWord(storeIndex), hiWord(storeIndex), 0, drugName)
	pkts = c.collect(1200 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_STORAGE_OK) != nil, "CM_USERSTORAGEITEM stored item")

	c.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0, "@getback")
	pkts = c.collect(1300 * time.Millisecond)
	list := findPacket(pkts, protocol.SM_SAVEITEMLIST)
	check(list != nil && countEncodedChunks(list.raw) > 0, "@getback delivered storage list")

	c.send(protocol.CM_USERTAKEBACKSTORAGEITEM, noahNPCID, loWord(storeIndex), hiWord(storeIndex), 0, drugName)
	pkts = c.collect(1300 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_TAKEBACKSTORAGEITEM_OK) != nil, "CM_USERTAKEBACKSTORAGEITEM retrieved item")

	c.send(protocol.CM_MERCHANTDLGSELECT, noahNPCID, 0, 0, 0, "@repair")
	pkts = c.collect(900 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_SENDUSERREPAIR) != nil, "@repair opened repair dialog")

	persistIndex, ok := testMakeItem(c, 1)
	if !ok {
		check(false, "persistent storage item missing")
		return
	}
	c.send(protocol.CM_USERSTORAGEITEM, noahNPCID, loWord(persistIndex), hiWord(persistIndex), 0, drugName)
	check(findPacket(c.collect(1100*time.Millisecond), protocol.SM_STORAGE_OK) != nil, "stored item for relogin check")
}

func loWord(v int32) uint16 {
	return uint16(uint32(v) & 0xFFFF)
}

func hiWord(v int32) uint16 {
	return uint16((uint32(v) >> 16) & 0xFFFF)
}

func testMakeItem(c *client, itemIndex int) (int32, bool) {
	c.collect(150 * time.Millisecond)
	c.send(protocol.CM_SAY, 0, 0, 0, 0, fmt.Sprintf("@make %d", itemIndex))
	pkts := c.collect(1100 * time.Millisecond)
	add := findPacket(pkts, protocol.SM_ADDITEM)
	if add == nil || len(add.body) < 145 {
		return 0, false
	}
	makeIndex := int32(binary.LittleEndian.Uint32(add.body[141:145]))
	return makeIndex, makeIndex != 0
}

func runSkillTests(c *client, state *loginState) {
	fmt.Println("--- skill learn / cast ---")

	c.send(protocol.CM_SAY, 0, 0, 0, 0, "@Level 20")
	c.collect(1400 * time.Millisecond)

	const bookIndex = 28
	makeIndex, ok := testMakeItem(c, bookIndex)
	if !ok {
		check(false, "magic book missing")
		return
	}

	c.send(protocol.CM_EAT, makeIndex, 0, 0, 0, "")
	pkts := c.collect(3000 * time.Millisecond)
	magicPkt := findPacket(pkts, protocol.SM_ADDMAGIC)
	check(magicPkt != nil, "CM_EAT magic book returned SM_ADDMAGIC")
	if magicPkt == nil {
		return
	}

	bodyRaw := magicPkt.body
	if len(bodyRaw) == 0 {
		bodyRaw = magicPkt.raw
	}
	if len(bodyRaw) < 8 {
		check(false, "SM_SENDMYMAGIC body too short (%d)", len(bodyRaw))
		return
	}
	magicID := binary.LittleEndian.Uint16(bodyRaw[6:8])
	check(magicID != 0, "learned magic id %d", magicID)
	if magicID == 0 {
		return
	}

	targetX, targetY := state.x+1, state.y
	c.send(protocol.CM_SPELL, makeLong(targetX, targetY), 0, magicID, 0, "")
	pkts = c.collect(3000 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_SPELL) != nil, "CM_SPELL broadcast SM_SPELL")
}

func runEquipTests(c *client, makeIndex int32) {
	fmt.Println("--- equipment ---")
	if makeIndex == 0 {
		check(false, "equipment make index missing")
		return
	}

	c.send(protocol.CM_TAKEONITEM, makeIndex, protocol.U_WEAPON, 0, 0, "")
	pkts := c.collect(1300 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_TAKEON_OK) != nil, "CM_TAKEONITEM returned SM_TAKEON_OK")

	c.send(protocol.CM_TAKEOFFITEM, makeIndex, protocol.U_WEAPON, 0, 0, "")
	pkts = c.collect(1300 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_TAKEOFF_OK) != nil, "CM_TAKEOFFITEM returned SM_TAKEOFF_OK")

	c.send(protocol.CM_TAKEONITEM, makeIndex, protocol.U_WEAPON, 0, 0, "")
	pkts = c.collect(1300 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_TAKEON_OK) != nil, "CM_TAKEONITEM re-equipped item")
}

func runDropPickupTests(c *client, makeIndex int32, state *loginState) {
	fmt.Println("--- drop / pickup ---")
	if makeIndex == 0 {
		check(false, "medicine make index missing")
		return
	}

	c.send(protocol.CM_DROPITEM, makeIndex, 0, 0, 0, "")
	pkts := c.collect(1100 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_DELITEM) != nil, "CM_DROPITEM returned SM_DELITEM")

	c.send(protocol.CM_PICKUP, 0, uint16(state.x), uint16(state.y), 0, "")
	pkts = c.collect(1300 * time.Millisecond)
	check(findPacket(pkts, protocol.SM_ADDITEM) != nil, "CM_PICKUP returned SM_ADDITEM")
}

func (c *client) collect(quiet time.Duration) []packet {
	var out []packet
	timer := time.NewTimer(quiet)
	defer timer.Stop()
	capTimer := time.NewTimer(quiet * 8)
	defer capTimer.Stop()

	for {
		select {
		case p, ok := <-c.ch:
			if !ok {
				return out
			}
			out = append(out, p)
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(quiet)
		case <-timer.C:
			return out
		case <-capTimer.C:
			return out
		}
	}
}

func (c *client) send(ident uint16, recog int32, param, tag, series uint16, body string) {
	msg := &protocol.TDefaultMessage{
		Ident:  ident,
		Recog:  recog,
		Param:  param,
		Tag:    tag,
		Series: series,
	}
	payload := protocol.EncodeBuffer(msg.Pack())
	if body != "" {
		payload += protocol.EncodeString(body)
	}
	c.sendRaw(payload)
}

func (c *client) sendRunLogin(text string) {
	c.sendRaw(protocol.EncodeString(text))
}

func (c *client) sendRaw(encoded string) {
	c.code++
	if c.code > 9 {
		c.code = 1
	}
	_, err := c.conn.Write([]byte(fmt.Sprintf("#%d%s!", c.code, encoded)))
	if err != nil {
		fmt.Printf("send error on %s: %v\n", c.name, err)
	}
}

func (c *client) close() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

func newClient(name, addr string) (*client, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	c := &client{
		name: name,
		conn: conn,
		code: 0,
		ch:   make(chan packet, 256),
	}
	go c.readLoop()
	return c, nil
}

func (c *client) readLoop() {
	var pending []byte
	buf := make([]byte, 16384)
	for {
		n, err := c.conn.Read(buf)
		if n > 0 {
			pending = append(pending, buf[:n]...)
			for {
				idx := bytes.IndexByte(pending, '!')
				if idx < 0 {
					break
				}
				frame := pending[:idx]
				pending = pending[idx+1:]
				if p, ok := parseFrame(frame); ok {
					select {
					case c.ch <- p:
					default:
					}
				}
			}
		}
		if err != nil {
			close(c.ch)
			return
		}
	}
}

func parseFrame(frame []byte) (packet, bool) {
	if len(frame) == 0 || frame[0] != '#' {
		return packet{}, false
	}
	data := frame[1:]
	if len(data) > 0 && data[0] >= '0' && data[0] <= '9' {
		data = data[1:]
	}
	if len(data) < protocol.DEFBLOCKSIZE {
		return packet{}, false
	}

	headerBytes, err := protocol.DecodeBuffer(string(data[:protocol.DEFBLOCKSIZE]))
	if err != nil || len(headerBytes) < protocol.SizeDefaultMessage {
		return packet{}, false
	}
	msg := protocol.UnpackDefaultMessage(headerBytes)
	if msg == nil {
		return packet{}, false
	}

	p := packet{
		ident:  msg.Ident,
		recog:  msg.Recog,
		param:  msg.Param,
		tag:    msg.Tag,
		series: msg.Series,
		raw:    data[protocol.DEFBLOCKSIZE:],
	}
	if len(p.raw) > 0 {
		if body, err := protocol.DecodeBuffer(string(p.raw)); err == nil {
			p.body = body
		}
	}
	return p, true
}

func findPacket(pkts []packet, ident uint16) *packet {
	for i := range pkts {
		if pkts[i].ident == ident {
			return &pkts[i]
		}
	}
	return nil
}

func identList(pkts []packet) string {
	var sb strings.Builder
	for _, p := range pkts {
		if sb.Len() > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, "%d", p.ident)
	}
	return sb.String()
}

func charListContains(raw []byte, name string) bool {
	if len(raw) == 0 {
		return false
	}
	decoded, err := protocol.DecodeBuffer(string(raw))
	if err != nil {
		return false
	}
	for _, field := range strings.Split(string(decoded), "/") {
		if strings.TrimSpace(field) == name {
			return true
		}
	}
	return false
}

func rawChunkCount(p *packet) int {
	if p == nil {
		return 0
	}
	return countEncodedChunks(p.raw)
}

func countEncodedChunks(raw []byte) int {
	count := 0
	for _, part := range strings.Split(string(raw), "/") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if _, err := protocol.DecodeBuffer(part); err == nil {
			count++
		}
	}
	return count
}

func makeLong(x, y int) int32 {
	return int32(uint32(uint16(x)) | uint32(uint16(y))<<16)
}
