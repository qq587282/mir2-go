package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/config"
	"github.com/mir2go/mir2/pkg/db"
	"github.com/mir2go/mir2/pkg/protocol"
)

var (
	logger     *zap.Logger
	database   db.Database
	configFile string
	cfg        *config.ServerConfig
	m2Conn     net.Conn
)

type UserInfo struct {
	sessionID      int
	loginSessionID int
	account        string
	serverName     string
	selServer      bool
	sockIndex      string
	remoteIP       string
	conn           net.Conn
}

var (
	userList      = make(map[int]*UserInfo)
	userListMutex sync.Mutex
	userCount     int
	sessionMutex  sync.Mutex
	nextSessionID = 2
)

func init() {
	flag.StringVar(&configFile, "config", "config.yaml", "config file path")
}

var printLog func(string)

func main() {
	flag.Parse()

	logFile, _ := os.Create("loginsrv.log")
	printLog = func(msg string) {
		fmt.Println(msg)
		logFile.WriteString(msg + "\n")
		logFile.Sync()
	}

	printLog("=== LoginSrv Starting ===")

	zapLogger, _ := zap.NewProduction()
	logger = zapLogger
	defer logger.Sync()

	logger.Info("Starting LoginSrv...")

	var err error
	cfg, err = config.LoadConfig(configFile)
	if err != nil {
		logger.Warn("Failed to load config, using default", zap.Error(err))
		cfg = config.GetDefaultConfig()
	}

	dbCfg := db.DBConfig{
		Type:     cfg.DBServer.Type,
		Host:     cfg.DBServer.IP,
		Port:     cfg.DBServer.Port,
		User:     cfg.DBServer.User,
		Password: cfg.DBServer.Password,
		Database: cfg.DBServer.Database,
	}

	database, err = db.NewDatabase(dbCfg)
	if err != nil {
		logger.Warn("Failed to connect database, using memory storage", zap.Error(err))
	}

	addr := fmt.Sprintf("%s:%d", cfg.LoginSrv.IP, cfg.LoginSrv.Port)
	logger.Info("Listening on " + addr)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Error("Failed to listen", zap.Error(err))
		os.Exit(1)
	}

	logger.Info("LoginSrv started", zap.String("addr", addr))

	for {
		conn, err := listener.Accept()
		if err != nil {
			logger.Error("Accept error", zap.Error(err))
			continue
		}
		logger.Info("Client connected", zap.String("addr", conn.RemoteAddr().String()))
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	logger.Info("Client connected from: " + conn.RemoteAddr().String())

	buf := make([]byte, 8192)
	leftover := ""

	for {
		conn.SetReadDeadline(time.Time{})
		n, err := conn.Read(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			logger.Info("Client disconnected:", zap.Error(err))
			break
		}

		data := leftover + string(buf[:n])
		logger.Debug("Received:", zap.String("data", data))

		for idx := strings.Index(data, "$"); idx >= 0; idx = strings.Index(data, "$") {
			line := data[:idx+1]
			data = data[idx+1:]
			line = strings.TrimSuffix(line, "$")

			if len(line) == 0 {
				continue
			}

			logger.Debug("Processing:", zap.String("msg", line))
			processMessage(conn, line)
		}
		leftover = data
	}

	userListMutex.Lock()
	for id, user := range userList {
		if user.conn == conn {
			delete(userList, id)
			break
		}
	}
	userListMutex.Unlock()
	conn.Close()
}

func processMessage(conn net.Conn, msg string) {
	if len(msg) < 2 || msg[0] != '%' {
		return
	}

	msg = msg[1:]

	switch msg[0] {
	case 'N':
		handleNewConnection(conn, msg[1:])
	case 'C':
		handleDisconnect(conn, msg[1:])
	case 'D':
		handleClientMessage(conn, msg[1:])
	default:
		if msg[0] >= '0' && msg[0] <= '9' {
			handleClientMessage(conn, msg)
		} else {
			logger.Debug("Unknown message type", zap.String("msg", msg))
		}
	}
}

func handleNewConnection(conn net.Conn, data string) {
	parts := strings.SplitN(data, "/", 3)
	if len(parts) < 2 {
		return
	}

	sessionID := 0
	fmt.Sscanf(parts[0], "%d", &sessionID)
	remoteIP := parts[1]
	if len(parts) > 2 && parts[2] != "" {
		remoteIP = parts[2]
	}

	user := &UserInfo{
		sessionID: sessionID,
		sockIndex: fmt.Sprintf("%d", sessionID),
		remoteIP:  remoteIP,
		conn:      conn,
		selServer: false,
	}
	userListMutex.Lock()
	if sessionID >= userCount {
		userCount = sessionID + 1
	}
	userList[sessionID] = user
	userListMutex.Unlock()

	logger.Info("New session", zap.Int("id", sessionID), zap.String("ip", remoteIP))
}

func handleDisconnect(conn net.Conn, data string) {
	data = strings.TrimSuffix(data, "$")
	sessionID := 0
	fmt.Sscanf(data, "%d", &sessionID)

	userListMutex.Lock()
	if _, ok := userList[sessionID]; ok {
		delete(userList, sessionID)
	}
	userListMutex.Unlock()
	logger.Info("User disconnected", zap.Int("id", sessionID))
}

func selGateAddress() string {
	ip := "127.0.0.1"
	port := 7100
	if cfg != nil {
		if cfg.SelGate.IP != "" && cfg.SelGate.IP != "0.0.0.0" {
			ip = cfg.SelGate.IP
		}
		if cfg.SelGate.Port > 0 {
			port = cfg.SelGate.Port
		}
	}
	return fmt.Sprintf("%s/%d", ip, port)
}

func nextLoginSessionID() int {
	sessionMutex.Lock()
	defer sessionMutex.Unlock()
	if nextSessionID < 2 {
		nextSessionID = 2
	}
	id := nextSessionID
	nextSessionID++
	return id
}

func sendServerPacket(conn net.Conn, sessionID int, msg *protocol.TDefaultMessage, bodyEncoded string) {
	if conn == nil || msg == nil {
		return
	}
	header := encode6Bit(msg.Pack())
	packet := fmt.Sprintf("%%%d/#%s%s!$", sessionID, header, bodyEncoded)
	if _, err := conn.Write([]byte(packet)); err != nil {
		logger.Warn("Failed to send login packet", zap.Error(err))
	}
}

func sendServerName(conn net.Conn, sessionID int) {
	count := 0
	var sb strings.Builder
	if cfg != nil {
		for _, srv := range cfg.LoginSrv.ServerList {
			sb.WriteString(srv.Name)
			sb.WriteString("/0/")
			count++
		}
	}
	msg := &protocol.TDefaultMessage{
		Ident:  protocol.SM_SERVERNAME,
		Series: uint16(count),
	}
	sendServerPacket(conn, sessionID, msg, encodeString(sb.String()))
	logger.Info("Sent SM_SERVERNAME", zap.Int("count", count))
}

func handleSelectServer(conn net.Conn, user *UserInfo, serverName string) {
	if user == nil {
		return
	}
	user.selServer = true
	user.serverName = serverName
	if user.loginSessionID == 0 {
		user.loginSessionID = nextLoginSessionID()
	}
	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_SELECTSERVER_OK,
		Recog: int32(user.loginSessionID),
	}
	body := fmt.Sprintf("%s/%d", selGateAddress(), user.loginSessionID)
	sendServerPacket(conn, user.sessionID, msg, encodeString(body))
	logger.Info("Sent SM_SELECTSERVER_OK", zap.String("server", serverName), zap.Int("session", user.loginSessionID))
}

func handleLogin(conn net.Conn, user *UserInfo, data string) {
	if user == nil {
		return
	}
	parts := strings.SplitN(data, "/", 2)
	if len(parts) < 2 {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_PASSWD_FAIL, Recog: 3}, "")
		return
	}
	account := strings.TrimSpace(parts[0])
	password := parts[1]

	result := 0
	if database != nil {
		acc, err := database.GetAccount(account)
		if err != nil {
			result = 1
		} else if acc == nil {
			if err = database.CreateAccount(account, password, account); err != nil {
				result = 1
			}
		} else if acc.LoginPW != password {
			result = 3
		}
	}

	user.account = account
	if result != 0 {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_PASSWD_FAIL, Recog: int32(result)}, "")
		return
	}

	serverName := user.serverName
	if serverName == "" && cfg != nil && len(cfg.LoginSrv.ServerList) > 0 {
		serverName = cfg.LoginSrv.ServerList[0].Name
		user.serverName = serverName
	}
	if user.loginSessionID == 0 {
		user.loginSessionID = nextLoginSessionID()
	}

	msg := &protocol.TDefaultMessage{
		Ident: protocol.SM_PASSOK_SELECTSERVER,
	}
	body := fmt.Sprintf("%s/%d", selGateAddress(), user.loginSessionID)
	sendServerPacket(conn, user.sessionID, msg, encodeString(body))
	logger.Info("Login ok", zap.String("account", account), zap.Int("session", user.loginSessionID))
}

func parseUserEntryShortString(raw []byte, offset, size int) string {
	if offset < 0 || offset >= len(raw) || size <= 0 {
		return ""
	}
	if offset+size > len(raw) {
		size = len(raw) - offset
	}
	length := int(raw[offset])
	if length > size-1 {
		length = size - 1
	}
	if length <= 0 {
		return ""
	}
	return strings.TrimSpace(string(raw[offset+1 : offset+1+length]))
}

func decodeUserEntry(data string) (*db.Account, bool) {
	raw := decode6Bit(data)
	if len(raw) < 174 {
		return nil, false
	}
	acc := &db.Account{
		LoginID:  parseUserEntryShortString(raw, 0, 31),
		LoginPW:  parseUserEntryShortString(raw, 31, 17),
		UserName: parseUserEntryShortString(raw, 48, 21),
		SSNo:     parseUserEntryShortString(raw, 69, 15),
		PhoneNum: parseUserEntryShortString(raw, 84, 15),
		Quiz:     parseUserEntryShortString(raw, 99, 21),
		Answer:   parseUserEntryShortString(raw, 120, 13),
		EMail:    parseUserEntryShortString(raw, 133, 41),
	}
	if acc.LoginID == "" {
		return nil, false
	}
	return acc, true
}

func handleCreateAccount(conn net.Conn, user *UserInfo, body string) {
	if user == nil {
		return
	}
	if database == nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_NEWID_FAIL, Recog: 1}, "")
		return
	}

	entry, ok := decodeUserEntry(body)
	if !ok {
		fields := strings.Split(decodeString(body), "/")
		if len(fields) >= 2 {
			entry = &db.Account{
				LoginID:  strings.TrimSpace(fields[0]),
				LoginPW:  fields[1],
				UserName: strings.TrimSpace(fields[0]),
			}
			ok = entry.LoginID != ""
		}
	}
	if !ok || entry.LoginPW == "" {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_NEWID_FAIL, Recog: 1}, "")
		return
	}

	existing, err := database.GetAccount(entry.LoginID)
	if err != nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_NEWID_FAIL, Recog: 1}, "")
		return
	}
	if existing != nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_NEWID_FAIL, Recog: 2}, "")
		return
	}
	if err = database.CreateAccount(entry.LoginID, entry.LoginPW, entry.UserName); err != nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_NEWID_FAIL, Recog: 1}, "")
		return
	}
	if created, _ := database.GetAccount(entry.LoginID); created != nil {
		created.SSNo = entry.SSNo
		created.PhoneNum = entry.PhoneNum
		created.Quiz = entry.Quiz
		created.Answer = entry.Answer
		created.EMail = entry.EMail
		_ = database.UpdateAccount(created)
	}
	sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_NEWID_SUCCESS}, "")
	logger.Info("Account created", zap.String("account", entry.LoginID))
}

func handleChangePassword(conn net.Conn, user *UserInfo, data string) {
	if user == nil {
		return
	}
	fields := strings.Split(data, "\t")
	if len(fields) < 3 || database == nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_CHGPASSWD_FAIL}, "")
		return
	}
	loginID := strings.TrimSpace(fields[0])
	oldPassword := fields[1]
	newPassword := fields[2]
	acc, err := database.GetAccount(loginID)
	if err != nil || acc == nil || acc.LoginPW != oldPassword || newPassword == "" {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_CHGPASSWD_FAIL}, "")
		return
	}
	acc.LoginPW = newPassword
	if err = database.UpdateAccount(acc); err != nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_CHGPASSWD_FAIL}, "")
		return
	}
	sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_CHGPASSWD_SUCCESS}, "")
	logger.Info("Password changed", zap.String("account", loginID))
}

func handleUpdateAccount(conn net.Conn, user *UserInfo, body string) {
	if user == nil {
		return
	}
	if database == nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_UPDATEID_FAIL, Recog: 1}, "")
		return
	}
	entry, ok := decodeUserEntry(body)
	if !ok {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_UPDATEID_FAIL, Recog: 1}, "")
		return
	}
	acc, err := database.GetAccount(entry.LoginID)
	if err != nil || acc == nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_UPDATEID_FAIL, Recog: 2}, "")
		return
	}
	if acc.LoginPW != entry.LoginPW {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_UPDATEID_FAIL, Recog: 3}, "")
		return
	}
	acc.SSNo = entry.SSNo
	acc.PhoneNum = entry.PhoneNum
	acc.Quiz = entry.Quiz
	acc.Answer = entry.Answer
	acc.EMail = entry.EMail
	if entry.UserName != "" {
		acc.UserName = entry.UserName
	}
	if err = database.UpdateAccount(acc); err != nil {
		sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_UPDATEID_FAIL, Recog: 1}, "")
		return
	}
	sendServerPacket(conn, user.sessionID, &protocol.TDefaultMessage{Ident: protocol.SM_UPDATEID_SUCCESS}, "")
	logger.Info("Account updated", zap.String("account", entry.LoginID))
}

func handleClientMessage(conn net.Conn, data string) {
	slashIdx := strings.Index(data, "/")
	if slashIdx < 0 {
		return
	}
	sessionID := 0
	fmt.Sscanf(data[:slashIdx], "%d", &sessionID)
	packet := data[slashIdx+1:]

	userListMutex.Lock()
	user := userList[sessionID]
	userListMutex.Unlock()
	if user == nil {
		return
	}
	processClientMessage(conn, user, packet)
}

func processClientMessage(conn net.Conn, user *UserInfo, packet string) {
	if user == nil {
		return
	}
	packet = strings.TrimPrefix(packet, "#")
	packet = strings.TrimSuffix(packet, "!")
	if len(packet) < 1+protocol.DEFBLOCKSIZE {
		return
	}
	packet = packet[1:] // strip client session code digit
	headerBytes := decode6Bit(packet[:protocol.DEFBLOCKSIZE])
	if len(headerBytes) < protocol.SizeDefaultMessage {
		return
	}
	msg := protocol.UnpackDefaultMessage(headerBytes)
	if msg == nil {
		return
	}
	body := packet[protocol.DEFBLOCKSIZE:]

	switch msg.Ident {
	case 107: // CM_QUERYSERVERNAME
		sendServerName(conn, user.sessionID)
	case 104: // CM_SELECTSERVER
		serverName := decodeString(body)
		handleSelectServer(conn, user, serverName)
	case 2001: // CM_IDPASSWORD
		handleLogin(conn, user, decodeString(body))
	case protocol.CM_ADDNEWUSER:
		handleCreateAccount(conn, user, body)
	case protocol.CM_CHANGEPASSWORD:
		handleChangePassword(conn, user, decodeString(body))
	case protocol.CM_UPDATEUSER:
		handleUpdateAccount(conn, user, body)
	default:
		logger.Debug("LoginSrv unhandled ident", zap.Uint16("ident", msg.Ident))
	}
}

func connectToM2Server() {
	m2Addr := fmt.Sprintf("127.0.0.1:%d", cfg.M2Server.Port)
	for {
		conn, err := net.DialTimeout("tcp", m2Addr, 5*time.Second)
		if err != nil {
			logger.Warn("Failed to connect to M2Server, retrying in 5s", zap.Error(err))
			time.Sleep(5 * time.Second)
			continue
		}
		m2Conn = conn
		logger.Info("Connected to M2Server")
		go handleM2ServerMessages()
		return
	}
}

func handleM2ServerMessages() {
	buf := make([]byte, 8192)
	for {
		if m2Conn == nil {
			return
		}
		m2Conn.SetReadDeadline(time.Time{})
		n, err := m2Conn.Read(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			logger.Warn("M2Server connection lost, reconnecting", zap.Error(err))
			m2Conn = nil
			go connectToM2Server()
			return
		}
		data := buf[:n]
		logger.Debug("Received from M2Server", zap.ByteString("data", data))
	}
}

func sendSessionToM2Server(account string, sessionID int, serverName string) {
	for i := 0; i < 10; i++ {
		if m2Conn != nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	if m2Conn == nil {
		logger.Warn("M2Server not connected, cannot send session")
		return
	}

	msg := fmt.Sprintf("%s/%d/%s", account, sessionID, serverName)
	data := make([]byte, 6+len(msg))
	binary.LittleEndian.PutUint32(data[0:4], 0xAA55AA55)
	binary.LittleEndian.PutUint16(data[4:6], uint16(protocol.SS_OPENSESSION))
	copy(data[6:], []byte(msg))

	logger.Info("Sending SS_OPENSESSION to M2Server", zap.ByteString("data", data), zap.String("msg", msg))

	_, err := m2Conn.Write(data)
	if err != nil {
		logger.Error("Failed to send session to M2Server", zap.Error(err))
	} else {
		logger.Info("Sent SS_OPENSESSION to M2Server", zap.String("account", account), zap.Int("sessionID", sessionID))
	}
}

func encode6Bit(data []byte) string {
	return protocol.EncodeBuffer(data)
}

func decode6Bit(s string) []byte {
	result, err := protocol.DecodeBuffer(s)
	if err != nil {
		return nil
	}
	return result
}

func encodeString(s string) string {
	return protocol.EncodeString(s)
}

func decodeString(s string) string {
	result, err := protocol.DecodeBuffer(s)
	if err != nil {
		return ""
	}
	return string(result)
}
