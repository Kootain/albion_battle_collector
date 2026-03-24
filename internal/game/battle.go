package game

import (
	"albion_battle_collector/internal/domain"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bytedance/gg/gmap"
	"github.com/bytedance/gg/gslice"
)

const (
	AvalonBattlePlayerMax     = 21
	AvalonBattlePlayerMin     = 8
	AvalonBattleTeamMemberMax = 7
	AvalonBattleTeamMemberMin = 5
)

func splitGroup(events []domain.BattleEvent) map[string]int {
	input := gslice.Map(events, func(event domain.BattleEvent) []string {
		playerNames := gslice.Map(event.GroupMembers, func(player domain.PlayerInfo) string {
			return player.Name
		})
		if !gslice.Contains(playerNames, event.Killer.Name) {
			playerNames = append(playerNames, event.Killer.Name)
		}
		return playerNames
	})
	// parent 记录每个元素的根节点
	parent := make(map[string]string)

	// Find 操作：带有路径压缩，寻找元素的根节点
	var find func(x string) string
	find = func(x string) string {
		// 如果是第一次遇到这个人，将他初始化，根节点设为自己
		if parent[x] == "" {
			parent[x] = x
		}
		// 如果根节点不是自己，递归向上找，并进行路径压缩
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	// Union 操作：合并两个元素所在的集合
	union := func(x, y string) {
		rootX := find(x)
		rootY := find(y)
		// 如果不在同一个集合，将其中一个的根节点挂在另一个上
		if rootX != rootY {
			parent[rootX] = rootY
		}
	}

	// 1. 遍历所有输入的组队信息，进行合并
	for _, group := range input {
		if len(group) == 0 {
			continue
		}
		// 即使组里只有一个人，也要调用一次 find 确保他被加入到 parent map 中
		firstPerson := group[0]
		find(firstPerson)

		// 将组内的其他人都与第一个人合并
		for i := 1; i < len(group); i++ {
			union(firstPerson, group[i])
		}
	}

	// 2. 将所有人员按他们的最终根节点进行归类
	groupMap := make(map[string][]string)
	for person := range parent {
		root := find(person) // 再次调用 find 确保拿到的是最顶层的根节点
		groupMap[root] = append(groupMap[root], person)
	}

	// 3. 将 map 转换为输出所需的二维数组
	var result [][]string
	for _, members := range groupMap {
		result = append(result, members)
	}
	userGroup := make(map[string]int)
	for idx, users := range result {
		for _, user := range users {
			userGroup[user] = idx + 1
		}
	}
	return userGroup
}

type PlayerBattleSummary struct {
	Kills       int
	Deaths      int
	TeamKills   int
	TeamDeaths  int
	TeamMembers []domain.PlayerInfo
	Player      domain.PlayerInfo
	StartTime   time.Time
	BattleID    int64
}

type AvalonBattlePerformance struct {
	PlayerName string
	BattleCnt  int
	WinCnt     int
	LoseCnt    int
	TeamKills  int
	TeamDeaths int
	Kills      int
	Deaths     int

	BattleRecords []*PlayerBattleSummary
}

func (p *AvalonBattlePerformance) String() string {
	sumary := fmt.Sprintf("%s: %d/%d(%.2f%%) KD: %.2f", p.PlayerName, p.WinCnt, p.LoseCnt, float32(p.WinCnt)/float32(p.BattleCnt)*100, float32(p.TeamKills)/float32(p.TeamDeaths))
	detail := strings.Join(gslice.Map(p.BattleRecords, func(record *PlayerBattleSummary) string {
		return record.String()
	}), "\n")
	return fmt.Sprintf("%s\n%s", detail, sumary)
}

func (p *AvalonBattlePerformance) Summarize() {
	p.BattleCnt = len(p.BattleRecords)
	p.WinCnt = gslice.CountBy(p.BattleRecords, func(record *PlayerBattleSummary) bool {
		return record.Kills >= record.Deaths
	})
	p.LoseCnt = p.BattleCnt - p.WinCnt
	p.TeamKills = gslice.SumBy(p.BattleRecords, func(record *PlayerBattleSummary) int {
		return record.TeamKills
	})
	p.TeamDeaths = gslice.SumBy(p.BattleRecords, func(record *PlayerBattleSummary) int {
		return record.TeamDeaths
	})
	p.Kills = gslice.SumBy(p.BattleRecords, func(record *PlayerBattleSummary) int {
		return record.Kills
	})
	p.Deaths = gslice.SumBy(p.BattleRecords, func(record *PlayerBattleSummary) int {
		return record.Deaths
	})
}

func weaponName(n string) (name string, tier int, enchant int) {
	tokens := strings.Split(n, "_")
	tier, _ = strconv.Atoi(tokens[0][1:])
	name = strings.Join(tokens[1:], "_")
	tokens = strings.Split(name, "@")
	name = tokens[0]
	if len(tokens) > 1 {
		enchant, _ = strconv.Atoi(tokens[1])
	}
	return
}

func (record PlayerBattleSummary) String() string {
	flag := "🔴"
	if record.Kills >= record.Deaths {
		flag = "🟢"
	}
	weapon, tier, enchant := "Unknown", 0, 0
	if record.Player.Equipment.MainHand != nil {
		weapon, tier, enchant = weaponName(record.Player.Equipment.MainHand.Type)
	}
	return fmt.Sprintf("[%s] %s (%d/%d) [P%d]%s %s https://albiononline.com/killboard/battles/%d", record.StartTime.Format("2006-01-02 15:04:05"), flag, record.TeamKills, record.TeamDeaths, tier+enchant, weapon, record.TeamMembers, record.BattleID)
}

type BattleAnalyzeResult struct {
	Result    map[int]*BattleAnalyzeGroupResult
	Groups    map[string]int
	StartTime time.Time
	BattleID  int64
}

func (r *BattleAnalyzeResult) Summarize() {
	for _, group := range r.Result {
		group.Summarize()
	}
}

func (r *BattleAnalyzeResult) AddPlayer(player domain.PlayerInfo) {
	r.getOrCreateGroup(player).AddPlayer(player)
}

func (r *BattleAnalyzeResult) AddKill(player domain.PlayerInfo) {
	r.getOrCreateGroup(player).AddKill(player)
}

func (r *BattleAnalyzeResult) AddDeath(player domain.PlayerInfo) {
	r.getOrCreateGroup(player).AddDeath(player)
}

func (r *BattleAnalyzeResult) getOrCreateGroup(player domain.PlayerInfo) *BattleAnalyzeGroupResult {
	groupIdx := 0
	ok := false
	if groupIdx, ok = r.Groups[player.Name]; !ok {
		r.Groups[player.Name] = 0
	}
	if r.Result[groupIdx] == nil {
		r.Result[groupIdx] = &BattleAnalyzeGroupResult{
			Players: map[string]domain.PlayerInfo{
				player.Name: player,
			},
		}
	}
	return r.Result[groupIdx]
}

type BattleAnalyzeGroupResult struct {
	Players      map[string]domain.PlayerInfo
	PlayerKills  map[string]int
	PlayerDeaths map[string]int

	Kills            int
	Deaths           int
	AverageItemPower float64
}

func (r *BattleAnalyzeGroupResult) Summarize() {
	countPlayer := gslice.Filter(gmap.Values(r.Players), func(player domain.PlayerInfo) bool {
		return player.AverageItemPower > 0
	})
	r.AverageItemPower = gslice.SumBy(countPlayer, func(player domain.PlayerInfo) float64 {
		return player.AverageItemPower
	}) / float64(len(countPlayer))
	r.Kills = gmap.SumBy(r.PlayerKills, func(v int) int {
		return v
	})
	r.Deaths = gmap.SumBy(r.PlayerDeaths, func(v int) int {
		return v
	})
}

func (r *BattleAnalyzeGroupResult) AddPlayer(player domain.PlayerInfo) {
	if r.Players == nil {
		r.Players = map[string]domain.PlayerInfo{
			player.Name: player,
		}
		return
	}
	if _, ok := r.Players[player.Name]; !ok {
		r.Players[player.Name] = player
	}
}

func (r *BattleAnalyzeGroupResult) AddKill(player domain.PlayerInfo) {
	if r.PlayerKills == nil {
		r.PlayerKills = map[string]int{
			player.Name: 0,
		}
	}
	r.PlayerKills[player.Name]++
	r.Kills++
}

func (r *BattleAnalyzeGroupResult) AddDeath(player domain.PlayerInfo) {
	if r.PlayerDeaths == nil {
		r.PlayerDeaths = map[string]int{
			player.Name: 0,
		}
	}
	r.PlayerDeaths[player.Name]++
	r.Deaths++
}

func AnalyzePlayerAvalonPerformance(playerName string, results []*BattleAnalyzeResult) *AvalonBattlePerformance {
	performance := &AvalonBattlePerformance{
		BattleRecords: make([]*PlayerBattleSummary, 0, len(results)),
	}
	for _, result := range results {
		group := 0
		standardPlayerName := playerName
		for standardPlayerName, group = range result.Groups {
			if strings.EqualFold(standardPlayerName, playerName) {
				performance.PlayerName = standardPlayerName
				break
			}
		}
		if groupResult, ok := result.Result[group]; ok {
			performance.BattleRecords = append(performance.BattleRecords, &PlayerBattleSummary{
				Kills:       groupResult.PlayerKills[standardPlayerName],
				Deaths:      groupResult.PlayerDeaths[standardPlayerName],
				TeamKills:   groupResult.Kills,
				TeamDeaths:  groupResult.Deaths,
				TeamMembers: gmap.Values(groupResult.Players),
				Player:      groupResult.Players[standardPlayerName],
				StartTime:   result.StartTime,
				BattleID:    result.BattleID,
			})
		}

	}
	performance.Summarize()
	return performance
}

func AnalyzeAvalonBattle(battleInfo *domain.BattleInfo, events []domain.BattleEvent) *BattleAnalyzeResult {
	if len(battleInfo.Players) < AvalonBattlePlayerMin || len(battleInfo.Players) > AvalonBattlePlayerMax {
		return nil
	}
	userGroups := splitGroup(events)
	for group, t := range gslice.GroupBy(gmap.Values(userGroups), func(group int) int {
		return group
	}) {
		if (len(t) > AvalonBattleTeamMemberMax && group != 0) || (len(t) < AvalonBattleTeamMemberMin && group != 0) {
			return nil
		}
	}

	result := &BattleAnalyzeResult{
		Groups:    userGroups,
		Result:    map[int]*BattleAnalyzeGroupResult{},
		StartTime: battleInfo.StartTime,
		BattleID:  battleInfo.ID,
	}

	onlyInGroupUser := map[string]domain.PlayerInfo{}
	fullInfoUser := map[string]domain.PlayerInfo{}

	for _, event := range events {
		result.AddPlayer(event.Killer)
		result.AddPlayer(event.Victim)
		fullInfoUser[event.Killer.Name] = event.Killer
		fullInfoUser[event.Victim.Name] = event.Victim

		for _, player := range event.Participants {
			result.AddPlayer(player)
			fullInfoUser[player.Name] = player
		}
		for _, player := range event.GroupMembers {
			onlyInGroupUser[player.Name] = player
		}
		result.AddKill(event.Killer)
		result.AddDeath(event.Victim)
	}
	for name, player := range onlyInGroupUser {
		if _, ok := fullInfoUser[name]; !ok {
			result.AddPlayer(player)
		}
	}
	result.Summarize()

	return result
}
