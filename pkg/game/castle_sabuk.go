package game

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// LoadSabukWall 读取真实服务端的 Castle/<id>/SabukW.txt，覆盖城堡地图、坐标与防御单位。
func (cm *TCastleManager) LoadSabukWall(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	sections := map[string]map[string]string{}
	current := ""
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = strings.ToUpper(strings.TrimSpace(line[1 : len(line)-1]))
			sections[current] = map[string]string{}
			continue
		}
		if current == "" {
			continue
		}
		if idx := strings.Index(line, "="); idx > 0 {
			key := strings.ToUpper(strings.TrimSpace(line[:idx]))
			sections[current][key] = strings.TrimSpace(line[idx+1:])
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	setup := sections["SETUP"]
	def := sections["DEFENSE"]
	if def == nil {
		return nil
	}

	get := func(key string) string { return def[strings.ToUpper(key)] }
	getInt := func(key string, fallback int) int {
		if v := strings.TrimSpace(get(key)); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
		return fallback
	}

	castleMap := get("CASTLEMAP")
	if castleMap == "" {
		castleMap = "0"
	}

	name := "沙巴克城"
	if setup != nil {
		if v := setup["CASTLENAME"]; v != "" {
			name = v
		}
	}

	castle := &TCastle{
		CastleID:   0,
		CastleName: name,
		MapName:    castleMap,
		HomeMap:    get("CASTLEHOMEMAP"),
		HomeX:      getInt("CASTLEHOMEX", 0),
		HomeY:      getInt("CASTLEHOMEY", 0),
		WarRangeX:  getInt("CASTLEWARRANGEX", defaultWarRange),
		WarRangeY:  getInt("CASTLEWARRANGEY", defaultWarRange),
		State:      CASTLE_STATE_OPEN,
		RegUsers:   map[int32]bool{},
	}

	if v := get("CASTLEPLACEMAP"); v != "" {
		castle.Palace = &MapPoint{MapName: v, X: getInt("CASTLEPALACEDOORX", 0), Y: getInt("CASTLEPALACEDOORY", 0)}
	}
	castle.MainDoor = &MapPoint{MapName: castleMap, X: getInt("MAINDOORX", 0), Y: getInt("MAINDOORY", 0)}
	castle.LeftWall = &MapPoint{MapName: castleMap, X: getInt("LEFTWALLX", 0), Y: getInt("LEFTWALLY", 0)}
	castle.BkWall = &MapPoint{MapName: castleMap, X: getInt("CENTERWALLX", 0), Y: getInt("CENTERWALLY", 0)}
	castle.RightWall = &MapPoint{MapName: castleMap, X: getInt("RIGHTWALLX", 0), Y: getInt("RIGHTWALLY", 0)}
	if v := get("CASTLESECRETMAP"); v != "" {
		castle.SecretGate = &MapPoint{MapName: v, X: castle.HomeX, Y: castle.HomeY}
	}

	cm.AddCastle(castle)

	defense := EnsureCastleDefense(castle)
	if defense == nil {
		return nil
	}

	defense.Mutex.Lock()
	defer defense.Mutex.Unlock()

	doorHP := int32(getInt("MAINDOORHP", int(defaultDoorHP)))
	defense.Door = newDefenseUnit(get("MAINDOORNAME"), castleMap, castle.MainDoor.X, castle.MainDoor.Y, doorHP)

	wallHP := int32(getInt("LEFTWALLHP", int(defaultWallHP)))
	centerHP := int32(getInt("CENTERWALLHP", int(defaultWallHP)))
	rightHP := int32(getInt("RIGHTWALLHP", int(defaultWallHP)))

	defense.Walls = []*DefenseUnit{
		newDefenseUnit(get("LEFTWALLNAME"), castleMap, castle.LeftWall.X, castle.LeftWall.Y, wallHP),
		newDefenseUnit(get("CENTERWALLNAME"), castleMap, castle.BkWall.X, castle.BkWall.Y, centerHP),
		newDefenseUnit(get("RIGHTWALLNAME"), castleMap, castle.RightWall.X, castle.RightWall.Y, rightHP),
	}

	defense.Archers = defense.Archers[:0]
	for i := 1; i <= 64; i++ {
		prefix := "ARCHER_" + strconv.Itoa(i) + "_"
		x, okX := iniInt(def, prefix+"X")
		y, okY := iniInt(def, prefix+"Y")
		if !okX || !okY {
			continue
		}
		unitName := def[prefix+"NAME"]
		if unitName == "" {
			unitName = "Archer"
		}
		hp := int32(iniIntDefault(def, prefix+"HP", 0))
		defense.Archers = append(defense.Archers, newDefenseUnit(unitName, castleMap, x, y, hp))
	}

	defense.Guards = defense.Guards[:0]
	for i := 1; i <= 64; i++ {
		prefix := "GUARD_" + strconv.Itoa(i) + "_"
		unitName := def[prefix+"NAME"]
		if unitName == "" {
			continue
		}
		x, okX := iniInt(def, prefix+"X")
		y, okY := iniInt(def, prefix+"Y")
		if (!okX || !okY) && castle.Palace != nil {
			x = castle.Palace.X + (i%2)*2 - 1
			y = castle.Palace.Y + i/2
			okX, okY = true, true
		}
		if !okX || !okY {
			continue
		}
		hp := int32(iniIntDefault(def, prefix+"HP", 0))
		defense.Guards = append(defense.Guards, newDefenseUnit(unitName, castleMap, x, y, hp))
	}

	return nil
}

func iniInt(values map[string]string, key string) (int, bool) {
	v, ok := values[strings.ToUpper(key)]
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, false
	}
	return n, true
}

func iniIntDefault(values map[string]string, key string, def int) int {
	if n, ok := iniInt(values, key); ok {
		return n
	}
	return def
}
