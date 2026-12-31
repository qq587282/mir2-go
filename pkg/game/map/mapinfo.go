package gamemap

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// TMapFlag 对应 LocalDB.pas 中从 MapInfo.txt 解析出的地图标记。
type TMapFlag struct {
	SAFE             bool
	FIGHT            bool
	FIGHT3           bool
	DARK             bool
	DAY              bool
	QUIZ             bool
	NORECONNECT      bool
	NEEDHOLE         bool
	NORECALL         bool
	NOGUILDRECALL    bool
	NODEARRECALL     bool
	NOMASTERRECALL   bool
	NORECALLHERO     bool
	NORANDOMMOVE     bool
	NODRUG           bool
	MINE             bool
	NOPOSITIONMOVE   bool
	RUNHUMAN         bool
	RUNMON           bool
	HORSE            bool
	DUEL             bool
	OPENSTORE        bool
	FIGHTPK          bool
	SNOW             bool
	M3FOG            bool
	NOTALLOWUSEMAGIC bool
	EXPRATE          int32
	MUSICID          int32
	SNOWLEVEL        int32
	M3FOGCOLOUR      int32
	RECONNECTMAP     string
}

func (m *GameMap) Flags() *TMapFlag {
	return &m.Flag
}

// LoadMapInfoFile 读取 envir/MapInfo.txt，并把标记应用到已加载的地图。
func (mm *MapManager) LoadMapInfoFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("map info: open: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	loaded := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "loadmapinfo") {
			continue
		}
		if !strings.HasPrefix(line, "[") {
			if srcMap, sx, sy, dstMap, dx, dy, ok := parseMapRoute(line); ok {
				mm.AddMapRoute(srcMap, sx, sy, dstMap, dx, dy)
			}
			continue
		}

		name, flags, ok := parseMapInfoLine(line)
		if !ok || name == "" {
			continue
		}

		if m := mm.GetMap(name); m != nil {
			m.Flag = flags
			loaded++
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("map info: scan: %w", err)
	}

	return nil
}

func parseMapRoute(line string) (string, int, int, string, int, int, bool) {
	arrow := strings.Index(line, "->")
	if arrow < 0 {
		return "", 0, 0, "", 0, 0, false
	}

	fields := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool {
			return r == ' ' || r == '\t' || r == ','
		})
	}

	left := fields(line[:arrow])
	right := fields(line[arrow+2:])
	if len(left) < 3 || len(right) < 3 {
		return "", 0, 0, "", 0, 0, false
	}

	sourceMap := strings.TrimSpace(left[0])
	sourceX, err1 := strconv.Atoi(left[1])
	sourceY, err2 := strconv.Atoi(left[2])
	targetMap := strings.TrimSpace(right[0])
	targetX, err3 := strconv.Atoi(right[1])
	targetY, err4 := strconv.Atoi(right[2])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || sourceMap == "" || targetMap == "" {
		return "", 0, 0, "", 0, 0, false
	}

	return sourceMap, sourceX, sourceY, targetMap, targetX, targetY, true
}

func parseMapInfoLine(line string) (string, TMapFlag, bool) {
	end := strings.Index(line, "]")
	if end < 0 {
		return "", TMapFlag{}, false
	}

	name := strings.TrimSpace(line[1:end])
	rest := strings.TrimSpace(line[end+1:])

	// [0] 描述|主地图 服务器编号 标记...
	if idx := strings.IndexAny(rest, " \t,"); idx > 0 {
		rest = strings.TrimSpace(rest[idx+1:])
	}
	if idx := strings.IndexAny(rest, " \t,"); idx > 0 {
		rest = strings.TrimSpace(rest[idx+1:])
	}

	flags := TMapFlag{MUSICID: -1}

	for _, token := range strings.FieldsFunc(rest, func(r rune) bool {
		return r == ' ' || r == '\t' || r == ','
	}) {
		upper := strings.ToUpper(token)
		key := upper
		arg := ""
		if idx := strings.Index(upper, "("); idx >= 0 {
			key = upper[:idx]
			arg = strings.Trim(upper[idx:], "()")
		}

		switch {
		case key == "SAFE":
			flags.SAFE = true
		case key == "FIGHT":
			flags.FIGHT = true
		case key == "FIGHT3":
			flags.FIGHT3 = true
		case key == "DARK":
			flags.DARK = true
		case key == "DAY":
			flags.DAY = true
		case key == "QUIZ":
			flags.QUIZ = true
		case key == "NORECONNECT":
			flags.NORECONNECT = true
			flags.RECONNECTMAP = arg
		case key == "NEEDHOLE":
			flags.NEEDHOLE = true
		case key == "NORECALL":
			flags.NORECALL = true
		case key == "NOGUILDRECALL":
			flags.NOGUILDRECALL = true
		case key == "NODEARRECALL":
			flags.NODEARRECALL = true
		case key == "NOMASTERRECALL":
			flags.NOMASTERRECALL = true
		case key == "NORECALLHERO":
			flags.NORECALLHERO = true
		case key == "NORANDOMMOVE":
			flags.NORANDOMMOVE = true
		case key == "NODRUG":
			flags.NODRUG = true
		case key == "MINE":
			flags.MINE = true
		case key == "NOPOSITIONMOVE":
			flags.NOPOSITIONMOVE = true
		case key == "RUNHUMAN":
			flags.RUNHUMAN = true
		case key == "RUNMON":
			flags.RUNMON = true
		case key == "HORSE":
			flags.HORSE = true
		case key == "DUEL":
			flags.DUEL = true
		case key == "OPENSTORE":
			flags.OPENSTORE = true
		case key == "FIGHTPK":
			flags.FIGHTPK = true
		case key == "NOTALLOWUSEMAGIC":
			flags.NOTALLOWUSEMAGIC = true
		case key == "EXPRATE":
			flags.EXPRATE = parseIntDefault(arg, 0)
		case key == "MUSIC":
			flags.MUSICID = parseIntDefault(arg, -1)
		case key == "SNOW":
			flags.SNOW = true
			flags.SNOWLEVEL = parseIntDefault(arg, 0)
		case key == "FOG":
			flags.M3FOG = true
			flags.M3FOGCOLOUR = parseIntDefault(arg, 0)
		}
	}

	return name, flags, true
}

func parseIntDefault(s string, def int32) int32 {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return def
	}
	return int32(n)
}
