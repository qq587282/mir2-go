package protocol

import "encoding/binary"

const (
	GM_OPEN            = 1
	GM_CLOSE           = 2
	GM_CHECKSERVER     = 3
	GM_CHECKCLIENT     = 4
	GM_DATA            = 5
	GM_SERVERUSERINDEX = 6
	GM_RECEIVE_OK      = 7
)

type TMsgHeader struct {
	Code          uint32
	Socket        int32
	GSocketIdx    uint16
	Ident         uint16
	UserListIndex int32
	Length        int32
}

func (m *TMsgHeader) Pack() []byte {
	buf := make([]byte, 20)
	binary.LittleEndian.PutUint32(buf[0:4], m.Code)
	binary.LittleEndian.PutUint32(buf[4:8], uint32(m.Socket))
	binary.LittleEndian.PutUint16(buf[8:10], m.GSocketIdx)
	binary.LittleEndian.PutUint16(buf[10:12], m.Ident)
	binary.LittleEndian.PutUint32(buf[12:16], uint32(m.UserListIndex))
	binary.LittleEndian.PutUint32(buf[16:20], uint32(m.Length))
	return buf
}

func UnpackMsgHeader(data []byte) *TMsgHeader {
	if len(data) < 20 {
		return nil
	}
	return &TMsgHeader{
		Code:          binary.LittleEndian.Uint32(data[0:4]),
		Socket:        int32(binary.LittleEndian.Uint32(data[4:8])),
		GSocketIdx:    binary.LittleEndian.Uint16(data[8:10]),
		Ident:         binary.LittleEndian.Uint16(data[10:12]),
		UserListIndex: int32(binary.LittleEndian.Uint32(data[12:16])),
		Length:        int32(binary.LittleEndian.Uint32(data[16:20])),
	}
}

type TDefaultMessage struct {
	Recog  int32
	Ident  uint16
	Param  uint16
	Tag    uint16
	Series uint16
}

func (m *TDefaultMessage) Pack() []byte {
	buf := make([]byte, 14)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(m.Recog))
	binary.LittleEndian.PutUint16(buf[4:6], m.Ident)
	binary.LittleEndian.PutUint16(buf[6:8], m.Param)
	binary.LittleEndian.PutUint16(buf[8:10], m.Tag)
	binary.LittleEndian.PutUint16(buf[10:12], m.Series)
	buf[12] = 0
	buf[13] = 0
	return buf
}

func UnpackDefaultMessage(data []byte) *TDefaultMessage {
	if len(data) < 14 {
		return nil
	}
	return &TDefaultMessage{
		Recog:  int32(binary.LittleEndian.Uint32(data[0:4])),
		Ident:  binary.LittleEndian.Uint16(data[4:6]),
		Param:  binary.LittleEndian.Uint16(data[6:8]),
		Tag:    binary.LittleEndian.Uint16(data[8:10]),
		Series: binary.LittleEndian.Uint16(data[10:12]),
	}
}

type TMessageBodyW struct {
	Param1 uint16
	Param2 uint16
	Tag1   uint16
	Tag2   uint16
}

type TMessageBodyWL struct {
	LParam1 int32
	LParam2 int32
	LTag1   int32
	LTag2   int32
}

func (m *TMessageBodyWL) Pack() []byte {
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(m.LParam1))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(m.LParam2))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(m.LTag1))
	binary.LittleEndian.PutUint32(buf[12:16], uint32(m.LTag2))
	return buf
}

type TCharDesc struct {
	Feature   int32
	Status    int32
	Level     int32
	HP        int32
	MaxHP     int32
	AddStatus int32
}

func (c *TCharDesc) Pack() []byte {
	buf := make([]byte, 20)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(c.Feature))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(c.Status))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(c.Level))
	binary.LittleEndian.PutUint32(buf[12:16], uint32(c.HP))
	binary.LittleEndian.PutUint32(buf[16:20], uint32(c.MaxHP))
	return buf
}

type THealth struct {
	HP    int32
	MP    int32
	MaxHP int32
}

func (h *THealth) Pack() []byte {
	buf := make([]byte, 12)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(h.HP))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(h.MP))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(h.MaxHP))
	return buf
}

type TAbility struct {
	Level         int32
	AC            int32
	MAC           int32
	DC            int32
	MC            int32
	SC            int32
	CC            int32
	HP            int32
	MP            int32
	MaxHP         int32
	MaxMP         int32
	Exp           uint32
	MaxExp        uint32
	Weight        uint16
	MaxWeight     uint16
	WearWeight    uint16
	MaxWearWeight uint16
	HandWeight    uint16
	MaxHandWeight uint16
}

func (a *TAbility) Pack() []byte {
	buf := make([]byte, 60)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(a.Level))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(a.AC))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(a.MAC))
	binary.LittleEndian.PutUint32(buf[12:16], uint32(a.DC))
	binary.LittleEndian.PutUint32(buf[16:20], uint32(a.MC))
	binary.LittleEndian.PutUint32(buf[20:24], uint32(a.SC))
	binary.LittleEndian.PutUint32(buf[24:28], uint32(a.CC))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(a.HP))
	binary.LittleEndian.PutUint32(buf[32:36], uint32(a.MP))
	binary.LittleEndian.PutUint32(buf[36:40], uint32(a.MaxHP))
	binary.LittleEndian.PutUint32(buf[40:44], uint32(a.MaxMP))
	binary.LittleEndian.PutUint32(buf[44:48], a.Exp)
	binary.LittleEndian.PutUint32(buf[48:52], a.MaxExp)
	binary.LittleEndian.PutUint16(buf[52:54], a.Weight)
	binary.LittleEndian.PutUint16(buf[54:56], a.MaxWeight)
	binary.LittleEndian.PutUint16(buf[56:58], a.WearWeight)
	binary.LittleEndian.PutUint16(buf[58:60], a.MaxWearWeight)
	return buf
}

type TAddAbility struct {
	WHP           int32
	WMP           int32
	HitPoint      uint16
	SpeedPoint    uint16
	AC            int32
	MAC           int32
	DC            int32
	MC            int32
	SC            int32
	CC            int32
	Holy          byte
	UnHoly        byte
	AntiPoison    uint16
	PoisonRecover uint16
	HealthRecover uint16
	SpellRecover  uint16
	AntiMagic     uint16
	Luck          byte
	UnLuck        byte
	HitSpeed      int32
}

type TServerConfig struct {
	BtShowClientItemStyle byte
	BoAllowItemAddValue   byte
	BoAllowItemTime       byte
	BoAllowItemAddPoint   byte
	BoCheckSpeedHack      byte
	NGreenNumber          int32
	BoRUNHUMAN            byte
	BoRUNMON              byte
	BoRunNpc              byte
	BoChgSpeed            byte
	NFireDelayTime        int32
	NKTZDelayTime         int32
	NPKJDelayTime         int32
	NSkill50DelayTime     int32
	NZRJFDelayTime        int32
	NMaxLevel             int32
	BoAllowPlayerAutoPot  byte
}

func (c *TServerConfig) Pack() []byte {
	buf := make([]byte, 38)
	buf[0] = c.BtShowClientItemStyle
	buf[1] = c.BoAllowItemAddValue
	buf[2] = c.BoAllowItemTime
	buf[3] = c.BoAllowItemAddPoint
	buf[4] = c.BoCheckSpeedHack
	binary.LittleEndian.PutUint32(buf[5:9], uint32(c.NGreenNumber))
	buf[9] = c.BoRUNHUMAN
	buf[10] = c.BoRUNMON
	buf[11] = c.BoRunNpc
	buf[12] = c.BoChgSpeed
	binary.LittleEndian.PutUint32(buf[13:17], uint32(c.NFireDelayTime))
	binary.LittleEndian.PutUint32(buf[17:21], uint32(c.NKTZDelayTime))
	binary.LittleEndian.PutUint32(buf[21:25], uint32(c.NPKJDelayTime))
	binary.LittleEndian.PutUint32(buf[25:29], uint32(c.NSkill50DelayTime))
	binary.LittleEndian.PutUint32(buf[29:33], uint32(c.NZRJFDelayTime))
	binary.LittleEndian.PutUint32(buf[33:37], uint32(c.NMaxLevel))
	buf[37] = c.BoAllowPlayerAutoPot
	return buf
}

type TUserItem struct {
	MakeIndex int32
	Index     uint16
	Dura      uint16
	DuraMax   uint16
	Value     [14]byte
	AddValue  [14]byte
	AddPoint  [14]byte
	MaxDate   int64
}

func (u *TUserItem) Pack() []byte {
	buf := make([]byte, 60)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(u.MakeIndex))
	binary.LittleEndian.PutUint16(buf[4:6], u.Index)
	binary.LittleEndian.PutUint16(buf[6:8], u.Dura)
	binary.LittleEndian.PutUint16(buf[8:10], u.DuraMax)
	copy(buf[10:24], u.Value[:])
	copy(buf[24:38], u.AddValue[:])
	copy(buf[38:52], u.AddPoint[:])
	binary.LittleEndian.PutUint64(buf[52:60], uint64(u.MaxDate))
	return buf
}

func UnpackTUserItem(data []byte) *TUserItem {
	if len(data) < 60 {
		return nil
	}
	u := &TUserItem{
		MakeIndex: int32(binary.LittleEndian.Uint32(data[0:4])),
		Index:     binary.LittleEndian.Uint16(data[4:6]),
		Dura:      binary.LittleEndian.Uint16(data[6:8]),
		DuraMax:   binary.LittleEndian.Uint16(data[8:10]),
		MaxDate:   int64(binary.LittleEndian.Uint64(data[52:60])),
	}
	copy(u.Value[:], data[10:24])
	copy(u.AddValue[:], data[24:38])
	copy(u.AddPoint[:], data[38:52])
	return u
}

type TClientItem struct {
	s         TStdItem
	MakeIndex int32
	Dura      uint16
	DuraMax   uint16
}

func (s *TStdItem) Pack() []byte {
	buf := make([]byte, 80)
	copy(buf[0:31], s.Name[:])
	buf[31] = s.StdMode
	buf[32] = s.Shape
	buf[33] = s.Weight
	buf[34] = s.AniCount
	buf[35] = byte(s.Source)
	buf[36] = s.Reserved
	buf[37] = s.NeedIdentify
	binary.LittleEndian.PutUint16(buf[38:40], s.Looks)
	binary.LittleEndian.PutUint16(buf[40:42], s.DuraMax)
	binary.LittleEndian.PutUint16(buf[42:44], s.Reserved1)
	binary.LittleEndian.PutUint32(buf[44:48], uint32(s.AC))
	binary.LittleEndian.PutUint32(buf[48:52], uint32(s.MAC))
	binary.LittleEndian.PutUint32(buf[52:56], uint32(s.DC))
	binary.LittleEndian.PutUint32(buf[56:60], uint32(s.MC))
	binary.LittleEndian.PutUint32(buf[60:64], uint32(s.SC))
	binary.LittleEndian.PutUint32(buf[64:68], uint32(s.CC))
	binary.LittleEndian.PutUint32(buf[68:72], uint32(s.Need))
	binary.LittleEndian.PutUint32(buf[72:76], uint32(s.NeedLevel))
	binary.LittleEndian.PutUint32(buf[76:80], uint32(s.Price))
	return buf
}

func NewClientItem(std TStdItem, makeIndex int32, dura, duraMax uint16) *TClientItem {
	return &TClientItem{s: std, MakeIndex: makeIndex, Dura: dura, DuraMax: duraMax}
}

func (c *TClientItem) Pack() []byte {
	buf := make([]byte, 88)
	copy(buf[0:80], c.s.Pack())
	binary.LittleEndian.PutUint32(buf[80:84], uint32(c.MakeIndex))
	binary.LittleEndian.PutUint16(buf[84:86], c.Dura)
	binary.LittleEndian.PutUint16(buf[86:88], c.DuraMax)
	return buf
}

type TStdItem struct {
	Name         [31]byte
	StdMode      byte
	Shape        byte
	Weight       byte
	AniCount     byte
	Source       int8
	Reserved     byte
	NeedIdentify byte
	Looks        uint16
	DuraMax      uint16
	Reserved1    uint16
	AC           int32
	MAC          int32
	DC           int32
	MC           int32
	SC           int32
	CC           int32
	Need         int32
	NeedLevel    int32
	Price        int32
}

type TMagic struct {
	MagicID     uint16
	MagicName   [31]byte
	EffectType  byte
	Effect      byte
	unk1        byte
	Spell       uint16
	Power       uint16
	TrainLevel  [4]byte
	unk2        uint16
	MaxTrain    [4]int32
	TrainLv     byte
	Job         byte
	MagicIdx    uint16
	DelayTime   uint32
	DefSpell    byte
	DefPower    byte
	MaxPower    uint16
	DefMaxPower byte
	Descr       [19]byte
}

type TClientMagic struct {
	Key      byte
	Level    byte
	CurTrain int32
	Def      TMagic
}

func (m *TMagic) Pack() []byte {
	buf := make([]byte, 94)
	binary.LittleEndian.PutUint16(buf[0:2], m.MagicID)
	copy(buf[2:33], m.MagicName[:])
	buf[33] = m.EffectType
	buf[34] = m.Effect
	buf[35] = m.unk1
	binary.LittleEndian.PutUint16(buf[36:38], m.Spell)
	binary.LittleEndian.PutUint16(buf[38:40], m.Power)
	copy(buf[40:44], m.TrainLevel[:])
	binary.LittleEndian.PutUint16(buf[44:46], m.unk2)
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(buf[46+i*4:50+i*4], uint32(m.MaxTrain[i]))
	}
	buf[62] = m.TrainLv
	buf[63] = m.Job
	binary.LittleEndian.PutUint16(buf[64:66], m.MagicIdx)
	binary.LittleEndian.PutUint32(buf[66:70], m.DelayTime)
	buf[70] = m.DefSpell
	buf[71] = m.DefPower
	binary.LittleEndian.PutUint16(buf[72:74], m.MaxPower)
	buf[74] = m.DefMaxPower
	copy(buf[75:94], m.Descr[:])
	return buf
}

func (c *TClientMagic) Pack() []byte {
	buf := make([]byte, 100)
	buf[0] = c.Key
	buf[1] = c.Level
	binary.LittleEndian.PutUint32(buf[2:6], uint32(c.CurTrain))
	copy(buf[6:100], c.Def.Pack())
	return buf
}

type THumMagic struct {
	MagIdx    uint16
	Level     byte
	Key       byte
	TranPoint int32
}

type TQuestFlag [16]byte

type TCond事变 struct {
	Flags [16]byte
}

type TOSessInfo struct {
	Account         [13]byte
	IPaddr          [16]byte
	SessionID       int32
	Payment         int32
	PayMode         int32
	SessionStatus   int32
	StartTick       uint32
	ActiveTick      uint32
	MakeAccountTick uint32
	RefCount        int32
}

type TSessInfo struct {
	Account         string
	IPaddr          [16]byte
	SessionID       int32
	Payment         int32
	PayMode         int32
	SessionStatus   int32
	StartTick       uint32
	ActiveTick      uint32
	MakeAccountTick uint32
	RefCount        int32
}

type TLoadHuman struct {
	Account   [ACCOUNTLEN]byte
	ChrName   [ACTORNAMELEN]byte
	UserAddr  [16]byte
	SessionID int32
}

type TOLoadHuman struct {
	Account   [13]byte
	ChrName   [ACTORNAMELEN]byte
	UserAddr  [16]byte
	SessionID int32
}

type TNakedAbility struct {
	DC    uint16
	MC    uint16
	SC    uint16
	CC    uint16
	AC    uint16
	MAC   uint16
	HP    uint16
	MP    uint16
	Hit   uint16
	Speed uint16
	X2    uint16
}

func (a *TNakedAbility) Pack() []byte {
	buf := make([]byte, 22)
	binary.LittleEndian.PutUint16(buf[0:2], a.DC)
	binary.LittleEndian.PutUint16(buf[2:4], a.MC)
	binary.LittleEndian.PutUint16(buf[4:6], a.SC)
	binary.LittleEndian.PutUint16(buf[6:8], a.CC)
	binary.LittleEndian.PutUint16(buf[8:10], a.AC)
	binary.LittleEndian.PutUint16(buf[10:12], a.MAC)
	binary.LittleEndian.PutUint16(buf[12:14], a.HP)
	binary.LittleEndian.PutUint16(buf[14:16], a.MP)
	binary.LittleEndian.PutUint16(buf[16:18], a.Hit)
	binary.LittleEndian.PutUint16(buf[18:20], a.Speed)
	binary.LittleEndian.PutUint16(buf[20:22], a.X2)
	return buf
}

func UnpackTNakedAbility(data []byte) *TNakedAbility {
	if len(data) < 22 {
		return nil
	}
	return &TNakedAbility{
		DC:    binary.LittleEndian.Uint16(data[0:2]),
		MC:    binary.LittleEndian.Uint16(data[2:4]),
		SC:    binary.LittleEndian.Uint16(data[4:6]),
		CC:    binary.LittleEndian.Uint16(data[6:8]),
		AC:    binary.LittleEndian.Uint16(data[8:10]),
		MAC:   binary.LittleEndian.Uint16(data[10:12]),
		HP:    binary.LittleEndian.Uint16(data[12:14]),
		MP:    binary.LittleEndian.Uint16(data[14:16]),
		Hit:   binary.LittleEndian.Uint16(data[16:18]),
		Speed: binary.LittleEndian.Uint16(data[18:20]),
		X2:    binary.LittleEndian.Uint16(data[20:22]),
	}
}

type TMapInfo struct {
	Name            string
	MapNO           string
	L               int32
	ServerIndex     int32
	NEEDONOFFFlag   int32
	boNEEDONOFFFlag bool
	ShowName        string
	ReConnectMap    string
	SAFE            bool
	DARK            bool
	FIGHT           bool
	FIGHT3          bool
	DAY             bool
	QUIZ            bool
	NORECONNECT     bool
	NEEDHOLE        bool
	NORECALL        bool
	NORANDOMMOVE    bool
	NODRUG          bool
	MINE            bool
	NOPOSITIONMOVE  bool
}

type TMerchantInfo struct {
	Script  [15]byte
	MapName [15]byte
	X       int32
	Y       int32
	NPCName [41]byte
	Face    int32
	Body    int32
	Castle  bool
}

type TSendMessage struct {
	wIdent         uint16
	wParam         int32
	nParam1        int32
	nParam2        int32
	nParam3        int32
	dwAddTime      uint32
	dwDeliveryTime uint32
	boLateDelivery bool
	Buff           []byte
}

type TProcessMessage struct {
	wIdent         uint16
	wParam         int32
	nParam1        int32
	nParam2        int32
	nParam3        int32
	nParam4        int32
	nParam5        int32
	nParam6        int32
	boLateDelivery bool
	dwDeliveryTime uint32
	sMsg           string
}

type TClientPacket struct {
	Ident   uint16
	Socket  int32
	Socket2 int32
	Buff    [256]byte
	DefMsg  TDefaultMessage
	Length  int
}

type TServerPacket struct {
	Ident  uint16
	Socket int32
	Buff   [8192]byte
	DefMsg TDefaultMessage
	Length int
}

type TCheckOnline struct {
	Account string
	ChrName string
	Result  int32
}

type TUserInfo struct {
	Account      string
	IPAddress    string
	ConnectionID int32
	SessionID    int32
	Ready        bool
}

const (
	DB_LOADCHAR    = 1
	DB_SAVECHAR    = 2
	DB_CREATECHAR  = 3
	DB_DELCHAR     = 4
	DB_GETCHARLIST = 5
	DB_REFRESHCHAR = 6
)

const (
	LG_QUERY_NAME = 1
	LG_QUERY_PASS = 2
	LG_LOGIN_OK   = 3
	LG_LOGIN_FAIL = 4
	LG_CLOSE      = 5
)

const (
	SS_SERVERINFO  = 1
	SS_KICKUSER    = 2
	SS_USERSOCKET  = 3
	SS_RELOADGUILD = 10

	SS_OPENSESSION    = 1000
	SS_CLOSESESSION   = 1010
	SS_SOFTOUTSESSION = 1020
)

type TServerInfo struct {
	ServerID    int32
	ServerName  string
	ServerIP    string
	Port        int32
	PlayerCount int32
	ServerURL   string
}
