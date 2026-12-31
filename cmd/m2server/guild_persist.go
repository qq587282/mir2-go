package main

import (
	"time"

	"go.uber.org/zap"

	"github.com/mir2go/mir2/pkg/db"
	"github.com/mir2go/mir2/pkg/game/guild"
)

func loadGuilds() {
	if database == nil {
		return
	}
	list, err := database.LoadAllGuilds()
	if err != nil {
		logger.Warn("Failed to load guilds", zap.Error(err))
		return
	}

	for _, summary := range list {
		if summary == nil {
			continue
		}
		data := summary
		if full, err := database.LoadGuild(summary.GuildID); err == nil && full != nil {
			data = full
		}

		g := &guild.TGuild{
			ID:         data.GuildID,
			Name:       data.Name,
			Leader:     data.Leader,
			Members:    make(map[string]*guild.TGuildMember),
			Notice:     data.Notice,
			GuildWar:   make(map[string]time.Time),
			CreateTime: data.CreateTime,
			MaxCount:   50,
			Level:      data.Level,
			Exp:        data.Exp,
			Gold:       data.Gold,
			CastleID:   data.CastleID,
		}
		if g.MaxCount <= 0 {
			g.MaxCount = 50
		}
		if g.Level <= 0 {
			g.Level = 1
		}
		for _, m := range data.Members {
			if m == nil || m.Name == "" {
				continue
			}
			g.Members[m.Name] = &guild.TGuildMember{
				Name:       m.Name,
				Rank:       guild.GuildRank(m.Rank),
				RankName:   m.RankName,
				JoinDate:   m.JoinDate,
				Contribute: m.Contribute,
				Offer:      m.Offer,
			}
			g.RankList = append(g.RankList, m.Name)
		}
		guild.DefaultGuildManager.AddLoadedGuild(g)
	}

	logger.Info("Guilds loaded", zap.Int("count", len(list)))
}

func saveAllGuilds() {
	if database == nil {
		return
	}
	for _, g := range guild.DefaultGuildManager.GetAllGuilds() {
		if g == nil {
			continue
		}
		data := &db.GuildData{
			GuildID:    g.ID,
			Name:       g.Name,
			Leader:     g.Leader,
			Level:      g.Level,
			Exp:        g.Exp,
			Gold:       g.Gold,
			CastleID:   g.CastleID,
			Notice:     g.Notice,
			CreateTime: g.CreateTime,
			Members:    make([]*db.GuildMemberData, 0, len(g.Members)),
		}
		for _, m := range g.Members {
			if m == nil {
				continue
			}
			data.Members = append(data.Members, &db.GuildMemberData{
				Name:       m.Name,
				Rank:       int(m.Rank),
				RankName:   m.RankName,
				JoinDate:   m.JoinDate,
				Contribute: m.Contribute,
				Offer:      m.Offer,
			})
		}
		if err := database.SaveGuild(data); err != nil {
			logger.Warn("Failed to save guild", zap.String("guild", g.Name), zap.Error(err))
		}
	}
}
