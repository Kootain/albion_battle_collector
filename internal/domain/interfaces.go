package domain

import (
	"context"
)

// APIClient defines the interface for fetching data from the Albion Online API.
type APIClient interface {
	GetBattleInfo(ctx context.Context, battleID int64) (*BattleInfo, error)
	GetBattleEvents(ctx context.Context, battleID int64) ([]BattleEvent, error)
	SearchPlayerBattles(ctx context.Context, playerName string, page int) ([]int64, error)
}

// Repository defines the interface for data persistence.
type Repository interface {
	GetBattleInfo(ctx context.Context, battleID int64) (*BattleInfo, error)
	GetBattleInfos(ctx context.Context, battleIDs []int64) ([]*BattleInfo, error)
	SaveBattleInfo(ctx context.Context, info *BattleInfo) error

	GetBattleEvents(ctx context.Context, battleID int64) ([]BattleEvent, error)
	GetBattleEventsBatch(ctx context.Context, battleIDs []int64) (map[int64][]BattleEvent, error)
	SaveBattleEvents(ctx context.Context, battleID int64, events []BattleEvent) error

	GetPlayerMonitor(ctx context.Context, playerName string) (*PlayerMonitor, error)
	SavePlayerMonitor(ctx context.Context, monitor *PlayerMonitor) error

	SavePlayerBattleIndex(ctx context.Context, index *PlayerBattleIndex) error
	GetPlayerBattleIndexes(ctx context.Context, playerName string, filter *PlayerBattlesFilter) ([]*PlayerBattleIndex, error)
}

// CollectorService defines the business logic interface.
type CollectorService interface {
	// CollectBattle fetches battle info and events. It first checks the repository,
	// and if not found, it fetches from the API and saves to the repository.
	// It should support concurrent fetching based on configuration.
	// Returns: info, events, isNew(whether the data was newly fetched from API), error
	CollectBattle(ctx context.Context, battleID int64) (*BattleInfo, []BattleEvent, bool, error)

	// GetPlayerBattles queries a player's battle records according to filters and config.
	// It handles API fetching and repository caching internally.
	GetPlayerBattles(ctx context.Context, playerName string, filter *PlayerBattlesFilter, config *PlayerBattlesQueryConfig) ([]*BattleInfo, map[int64][]BattleEvent, error)
}
