package domain

import (
	"time"

	"github.com/vbauerster/mpb/v8"
)

// BattleInfo represents the summarized information of a battle.
type BattleInfo struct {
	ID            int64                       `json:"id" bson:"_id"`
	StartTime     time.Time                   `json:"startTime" bson:"startTime"`
	EndTime       time.Time                   `json:"endTime" bson:"endTime"`
	Timeout       time.Time                   `json:"timeout" bson:"timeout"`
	TotalFame     int64                       `json:"totalFame" bson:"totalFame"`
	TotalKills    int                         `json:"totalKills" bson:"totalKills"`
	ClusterName   *string                     `json:"clusterName" bson:"clusterName"`
	Players       map[string]SimplePlayerInfo `json:"players" bson:"players"`
	Guilds        map[string]interface{}      `json:"guilds" bson:"guilds"`
	Alliances     map[string]interface{}      `json:"alliances" bson:"alliances"`
	BattleTimeout int                         `json:"battle_TIMEOUT" bson:"battle_TIMEOUT"`
}

type SimplePlayerInfo struct {
	Name         string `json:"name" bson:"name"`
	Kills        int    `json:"kills" bson:"kills"`
	Deaths       int    `json:"deaths" bson:"deaths"`
	GuildName    string `json:"guildName" bson:"guildName"`
	GuildID      string `json:"guildId" bson:"guildId"`
	AllianceName string `json:"allianceName" bson:"allianceName"`
	AllianceID   string `json:"allianceId" bson:"allianceId"`
}

type ItemSlot struct {
	Type    string `json:"Type" bson:"Type"`
	Count   int    `json:"Count" bson:"Count"`
	Quality int    `json:"Quality" bson:"Quality"`
}

type Equipment struct {
	MainHand *ItemSlot `json:"MainHand,omitempty" bson:"MainHand,omitempty"`
	OffHand  *ItemSlot `json:"OffHand,omitempty" bson:"OffHand,omitempty"`
	Head     *ItemSlot `json:"Head,omitempty" bson:"Head,omitempty"`
	Armor    *ItemSlot `json:"Armor,omitempty" bson:"Armor,omitempty"`
	Shoes    *ItemSlot `json:"Shoes,omitempty" bson:"Shoes,omitempty"`
	Bag      *ItemSlot `json:"Bag,omitempty" bson:"Bag,omitempty"`
	Cape     *ItemSlot `json:"Cape,omitempty" bson:"Cape,omitempty"`
	Mount    *ItemSlot `json:"Mount,omitempty" bson:"Mount,omitempty"`
	Potion   *ItemSlot `json:"Potion,omitempty" bson:"Potion,omitempty"`
	Food     *ItemSlot `json:"Food,omitempty" bson:"Food,omitempty"`
}

// PlayerInfo 对应 TypeScript 中的 Player 接口
type PlayerInfo struct {
	ID                 string
	Name               string
	AverageItemPower   float64
	Equipment          Equipment
	Inventory          interface{}
	GuildName          string
	GuildID            string
	AllianceName       string
	AllianceID         string
	AllianceTag        string
	Avatar             string
	AvatarRing         string
	DeathFame          int64
	KillFame           int64
	FameRatio          float64
	LifetimeStatistics interface{}
}

func (p PlayerInfo) String() string {
	return p.Name
}

// Equipment 和 EquipmentItem、PlayerStatistics 需要在同包或引入处定义，这里仅作占位
// type Equipment struct{}
// type EquipmentItem struct{}
// type PlayerStatistics struct{}

// BattleEvent represents a specific event (e.g. a kill) during a battle.
type BattleEvent struct {
	EventId              int64         `json:"EventId" bson:"_id"`
	TimeStamp            time.Time     `json:"TimeStamp" bson:"TimeStamp"`
	Version              int           `json:"Version" bson:"Version"`
	Killer               PlayerInfo    `json:"Killer" bson:"Killer"`
	Victim               PlayerInfo    `json:"Victim" bson:"Victim"`
	GroupMembers         []PlayerInfo  `json:"GroupMembers" bson:"GroupMembers"`
	DamageDone           []interface{} `json:"DamageDone" bson:"DamageDone"`
	HealingDone          []interface{} `json:"HealingDone" bson:"HealingDone"`
	Participants         []PlayerInfo  `json:"Participants" bson:"Participants"`
	BattleId             int64         `json:"BattleId" bson:"BattleId"`
	NumberOfParticipants int           `json:"numberOfParticipants" bson:"numberOfParticipants"`
	GroupMemberCount     int           `json:"groupMemberCount" bson:"groupMemberCount"`
	Type                 string        `json:"Type,omitempty" bson:"Type,omitempty"`
}

// Config represents the service configuration, like concurrency limit.
type Config struct {
	ConcurrencyLimit int
}

// PlayerBattlesFilter represents filter parameters for querying player battles.
type PlayerBattlesFilter struct {
	Limit    *int           // Maximum number of battle records to return
	Duration *time.Duration // Only return records within the recent duration
}

// PlayerBattlesQueryConfig represents configuration for querying player battles.
type PlayerBattlesQueryConfig struct {
	DisableAPI   bool // Whether to fetch from API if not found or needing update (default false)
	ForceRefresh bool // Whether to force fetch all history from API ignoring cache (default false)
	Progress     *mpb.Progress
}

// PlayerMonitor represents the high-water mark for a player's fetched battles.
type PlayerMonitor struct {
	PlayerName     string    `json:"playerName" bson:"_id"`
	LatestBattleID int64     `json:"latestBattleId" bson:"latestBattleId"`
	UpdatedAt      time.Time `json:"updatedAt" bson:"updatedAt"`
}

// PlayerBattleIndex represents an index mapping players to a battle.
type PlayerBattleIndex struct {
	BattleID  int64     `json:"battleId" bson:"_id"`
	Players   []string  `json:"players" bson:"players"`
	StartTime time.Time `json:"startTime" bson:"startTime"`
}
