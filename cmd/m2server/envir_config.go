package main

import (
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap"
)

var (
	adminAccounts   = map[string]bool{}
	denyChrNames    = map[string]bool{}
	allowSellOff    = map[string]bool{}
	safePointList   = map[string][]StartPoint{}
	envirConfigOnce bool
)

// loadEnvirConfigs 加载 Envir 下的杂项配置文件。
func loadEnvirConfigs() {
	if envirConfigOnce {
		return
	}
	envirConfigOnce = true

	loadAdminList()
	loadDenyChrNames()
	loadAllowSellOffItems()
	loadSafePoints()

	logger.Info("Envir configs loaded",
		zap.Int("admins", len(adminAccounts)),
		zap.Int("denyNames", len(denyChrNames)),
		zap.Int("sellOffItems", len(allowSellOff)),
	)
}

func loadAdminList() {
	data, err := os.ReadFile("envir/AdminList.txt")
	if err != nil {
		return
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimSpace(fields[1])
		if name != "" {
			adminAccounts[strings.ToLower(name)] = true
		}
	}
}

func loadDenyChrNames() {
	data, err := os.ReadFile("envir/DenyChrNameList.txt")
	if err != nil {
		return
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		denyChrNames[strings.ToLower(line)] = true
	}
}

func loadAllowSellOffItems() {
	data, err := os.ReadFile("envir/AllowSellOffItem.txt")
	if err != nil {
		return
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		allowSellOff[strings.ToLower(line)] = true
	}
}

func loadSafePoints() {
	data, err := os.ReadFile("envir/SafePoint.txt")
	if err != nil {
		return
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		x, errX := strconv.Atoi(fields[1])
		y, errY := strconv.Atoi(fields[2])
		if errX != nil || errY != nil {
			continue
		}
		safePointList[fields[0]] = append(safePointList[fields[0]], StartPoint{X: x, Y: y})
	}
}

// isAdminAccount 判断账号是否在 AdminList.txt 中。
func isAdminAccount(account string) bool {
	return adminAccounts[strings.ToLower(account)]
}

// isChrNameDenied 判断角色名是否在 DenyChrNameList.txt 中。
func isChrNameDenied(name string) bool {
	return denyChrNames[strings.ToLower(strings.TrimSpace(name))]
}

// isSellOffItemAllowed 判断物品是否允许寄售（列表为空表示全部允许）。
func isSellOffItemAllowed(name string) bool {
	if len(allowSellOff) == 0 {
		return true
	}
	return allowSellOff[strings.ToLower(name)]
}
