package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/item"
	"github.com/mir2go/mir2/pkg/network"
	"github.com/mir2go/mir2/pkg/protocol"
)

var (
	unbindMutex sync.RWMutex
	unbindList  = map[byte]string{}
	unbindFile  string
	// unbindListPath 可在测试中覆盖。
	unbindListPath = filepath.Join("envir", "UnbindList.txt")
)

// loadUnbindList 读取 UnbindList.txt（格式：形状 物品名）。
func loadUnbindList() {
	path := unbindListPath

	unbindMutex.RLock()
	loaded := unbindFile == path && len(unbindList) > 0
	unbindMutex.RUnlock()
	if loaded {
		return
	}

	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	list := make(map[byte]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		shape, err := strconv.Atoi(fields[0])
		if err != nil || shape <= 0 || shape > 255 {
			continue
		}

		name := strings.TrimSpace(strings.Trim(strings.Join(fields[1:], " "), "\""))
		if name == "" {
			continue
		}
		list[byte(shape)] = name
	}

	unbindMutex.Lock()
	unbindList = list
	unbindFile = path
	unbindMutex.Unlock()

	logger.Info("Unbind list loaded", zap.String("path", path), zap.Int("count", len(list)))
}

// reloadUnbindList 清空缓存，下次使用时重新读取。
func reloadUnbindList() {
	unbindMutex.Lock()
	unbindList = map[byte]string{}
	unbindFile = ""
	unbindMutex.Unlock()
}

// unbindItemName 返回形状对应的捆绑物品名。
func unbindItemName(shape byte) string {
	loadUnbindList()

	unbindMutex.RLock()
	defer unbindMutex.RUnlock()
	return unbindList[shape]
}

// giveUnbindItems 发放 nBundleSize 个捆绑物品。
func giveUnbindItems(sess *network.GateSession, player *actor.Player, shape byte) int {
	name := unbindItemName(shape)
	if name == "" {
		return 0
	}

	attr := item.FindItem(name)
	if attr == nil {
		return 0
	}

	count := 1
	if cfg != nil && cfg.M2Server.BundleSize > 0 {
		count = cfg.M2Server.BundleSize
	}

	added := 0
	for i := 0; i < count; i++ {
		if len(player.BagItems) >= protocol.MAXBAGITEM {
			break
		}

		ui := item.NewUserItem(attr.Index)
		if ui == nil {
			break
		}
		ui.MakeIndex = item.DefaultItemManager.GetNextIndex()
		it := actor.ToActorItem(ui)
		if !player.AddItem(it) {
			break
		}
		sendItemUpdate(sess, it)
		added++
	}
	return added
}
