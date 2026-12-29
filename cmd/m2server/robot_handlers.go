package main

import (
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/game"
	"github.com/mir2go/mir2/pkg/game/actor"
	"github.com/mir2go/mir2/pkg/game/robot"
)

func init() {
	game.DefaultCommandManager.Register(&game.GameCommand{
		Name:        "RELOADROBOT",
		Permission:  game.PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Reload robot scripts from envir/Robot_def",
		Handler:     cmdReloadRobot,
	})

	game.DefaultCommandManager.Register(&game.GameCommand{
		Name:        "RELOADPLAYROBOT",
		Permission:  game.PermAdmin,
		MinPerm:     8,
		MaxPerm:     10,
		Description: "Reload personal robot list from envir/Robot.txt",
		Handler:     cmdReloadPlayRobot,
	})
}

func initRobots() {
	if err := robot.DefaultManager.LoadDir("envir/Robot_def"); err != nil {
		logger.Info("No Robot_def directory, robots disabled", zap.Error(err))
	} else {
		logger.Info("Robots loaded", zap.Int("count", robot.DefaultManager.Count()))
	}

	if err := robot.DefaultPlayRobotManager.LoadFile("envir/Robot.txt"); err != nil {
		logger.Info("No Robot.txt, personal robots disabled", zap.Error(err))
	} else {
		logger.Info("Personal robots loaded", zap.Int("count", robot.DefaultPlayRobotManager.Count()))
	}
}

func processRobots(now time.Time) {
	robot.DefaultManager.Run(now)

	for _, p := range PlayerMgr.GetAllPlayers() {
		if p != nil && p.RobotEnabled {
			robot.DefaultPlayRobotManager.RunFor(p, now)
		}
	}
}

func cmdReloadRobot(player *actor.Player, params []string) bool {
	if err := robot.DefaultManager.Reload(); err != nil {
		player.SendMessage("重新加载机器人失败: " + err.Error())
		return false
	}
	player.SendMessage("机器人脚本已重新加载")
	return true
}

func cmdReloadPlayRobot(player *actor.Player, params []string) bool {
	if err := robot.DefaultPlayRobotManager.Reload(); err != nil {
		player.SendMessage("重新加载个人机器人失败: " + err.Error())
		return false
	}
	player.SendMessage("个人机器人列表已重新加载")
	return true
}
