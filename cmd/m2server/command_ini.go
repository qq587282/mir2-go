package main

import (
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game"
)

// loadCommandAliases 读取 Command.ini 的命令别名（[Command] 段 key=alias）。
func loadCommandAliases() {
	logger.Info("Command aliases loaded", zap.Int("count", loadCommandAliasesFrom("Command.ini")))
}

func loadCommandAliasesFrom(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	section := ""
	registered := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToUpper(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		if section != "COMMAND" {
			continue
		}
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}

		internal := strings.TrimSpace(line[:idx])
		alias := strings.TrimSpace(line[idx+1:])
		if internal == "" || alias == "" || strings.EqualFold(internal, alias) {
			continue
		}

		cmd := game.DefaultCommandManager.GetCommand(internal)
		if cmd == nil {
			continue
		}

		aliasCmd := *cmd
		aliasCmd.Name = alias
		game.DefaultCommandManager.Register(&aliasCmd)
		registered++
	}

	return registered
}
