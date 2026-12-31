package main

import (
	"os"
	"strings"
	"time"

	"go.uber.org/zap"
)

var lineNoticeList []string

// loadLineNotices 读取 Notice/LineNotice.txt（首字符为颜色：R 红、G 绿、B 蓝、C 自定义）。
func loadLineNotices() {
	lineNoticeList = loadLineNoticesFrom("Notice/LineNotice.txt")
	if len(lineNoticeList) > 0 {
		logger.Info("Line notices loaded", zap.Int("count", len(lineNoticeList)))
	} else {
		logger.Info("No LineNotice.txt, line notices disabled")
	}
}

func loadLineNoticesFrom(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var list []string
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		list = append(list, line)
	}
	return list
}

// processLineNotices 按间隔给在线玩家轮流发送滚动公告。
func processLineNotices() {
	if len(lineNoticeList) == 0 {
		return
	}

	interval := 300 * time.Second
	if cfg != nil && cfg.M2Server.LineNoticeInterval > 0 {
		interval = time.Duration(cfg.M2Server.LineNoticeInterval) * time.Second
	}

	now := time.Now()
	for _, player := range allPlayers() {
		if player == nil || !player.Alive || !player.LineNoticeTick.IsZero() && now.Sub(player.LineNoticeTick) < interval {
			continue
		}

		player.LineNoticeTick = now
		if player.LineNoticeIdx >= len(lineNoticeList) {
			player.LineNoticeIdx = 0
		}
		line := lineNoticeList[player.LineNoticeIdx]
		player.LineNoticeIdx++
		if player.LineNoticeIdx >= len(lineNoticeList) {
			player.LineNoticeIdx = 0
		}

		color := byte(3) // 默认蓝色
		text := line
		if len(line) > 1 {
			switch strings.ToUpper(line[:1]) {
			case "R":
				color = 1
				text = line[1:]
			case "G":
				color = 2
				text = line[1:]
			case "B":
				color = 3
				text = line[1:]
			case "C":
				color = 3
				text = line[1:]
			}
		}

		if sess := findSession(player); sess != nil {
			sendSystemMessageColor(sess, text, color, 0)
		}
	}
}
