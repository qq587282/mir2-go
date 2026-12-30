package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mir2go/mir2/pkg/script"
)

func main() {
	counts := map[string]int{}
	condCounts := map[string]int{}
	se := script.NewScriptEngine()

	for _, dir := range []string{"envir/Npc_def", "envir/Market_def", "envir/MapQuest_def"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".txt") {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			parsed, err := se.ParseScript(path, string(data))
			if err != nil {
				continue
			}
			for _, line := range parsed.Lines {
				if line.Command != "" {
					counts[line.Command]++
				}
				for _, cond := range line.Conditions {
					condCounts[cond.Type]++
				}
			}
		}
	}

	type kv struct {
		Key   string
		Count int
	}
	list := make([]kv, 0, len(counts))
	for k, v := range counts {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Count > list[j].Count })
	fmt.Println("=== commands ===")
	for _, item := range list {
		fmt.Printf("%6d %s\n", item.Count, item.Key)
	}

	conds := make([]kv, 0, len(condCounts))
	for k, v := range condCounts {
		conds = append(conds, kv{k, v})
	}
	sort.Slice(conds, func(i, j int) bool { return conds[i].Count > conds[j].Count })
	fmt.Println("=== conditions ===")
	for _, item := range conds {
		fmt.Printf("%6d %s\n", item.Count, item.Key)
	}
}
