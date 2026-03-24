package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"albion_battle_collector/internal/domain"
	"albion_battle_collector/internal/util"

	"github.com/bytedance/gg/gmap"
	"github.com/bytedance/gg/gslice"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
	"golang.org/x/sync/errgroup"
)

type collectorService struct {
	client     domain.APIClient
	repository domain.Repository
}

// NewCollectorService creates a new CollectorService with the specified concurrency limit.
func NewCollectorService(client domain.APIClient, repo domain.Repository, config domain.Config) domain.CollectorService {
	return &collectorService{
		client:     client,
		repository: repo,
	}
}

func (s *collectorService) CollectBattle(ctx context.Context, battleID int64) (*domain.BattleInfo, []domain.BattleEvent, bool, error) {
	var info *domain.BattleInfo
	var events []domain.BattleEvent
	var isNewInfo bool
	var isNewEvents bool
	var g errgroup.Group

	// Task 1: Fetch Battle Info
	g.Go(func() error {
		// 1. Try to get from repository
		cachedInfo, err := s.repository.GetBattleInfo(ctx, battleID)
		if err != nil {
			return err
		}
		if cachedInfo != nil {
			info = cachedInfo
			return nil
		}

		// 2. Not in repo, fetch from API with concurrency control
		apiInfo, err := s.client.GetBattleInfo(ctx, battleID)
		if err != nil {
			return err
		}

		// 3. Save to repository
		if err := s.repository.SaveBattleInfo(ctx, apiInfo); err != nil {
			return err
		}

		// 4. Save PlayerBattleIndex
		players := gmap.ToSlice(apiInfo.Players, func(id string, playerInfo domain.SimplePlayerInfo) string {
			return playerInfo.Name
		})
		players = gslice.Map(players, func(player string) string {
			return strings.ToLower(player)
		})
		gslice.Sort(players)

		index := &domain.PlayerBattleIndex{
			BattleID:  apiInfo.ID,
			Players:   players,
			StartTime: apiInfo.StartTime,
		}
		if err := s.repository.SavePlayerBattleIndex(ctx, index); err != nil {
			return err
		}

		info = apiInfo
		isNewInfo = true
		return nil
	})

	// Task 2: Fetch Battle Events
	g.Go(func() error {
		// 1. Try to get from repository
		cachedEvents, err := s.repository.GetBattleEvents(ctx, battleID)
		if err != nil {
			return err
		}
		if len(cachedEvents) > 0 {
			events = cachedEvents
			return nil
		}

		// 2. Not in repo, fetch from API with concurrency control
		apiEvents, err := s.client.GetBattleEvents(ctx, battleID)
		if err != nil {
			return err
		}

		// 3. Save to repository
		if err := s.repository.SaveBattleEvents(ctx, battleID, apiEvents); err != nil {
			return err
		}
		events = apiEvents
		isNewEvents = true
		return nil
	})

	// Wait for both to finish
	if err := g.Wait(); err != nil {
		return nil, nil, false, err
	}

	// Consider it new if either info or events were newly fetched
	return info, events, isNewInfo || isNewEvents, nil
}

func (s *collectorService) GetPlayerBattles(ctx context.Context, playerName string, filter *domain.PlayerBattlesFilter, config *domain.PlayerBattlesQueryConfig) ([]*domain.BattleInfo, map[int64][]domain.BattleEvent, error) {
	if config == nil {
		config = &domain.PlayerBattlesQueryConfig{}
	}
	if !config.DisableAPI {
		err := s.syncPlayerBattlesFromAPI(ctx, playerName, config)
		if err != nil {
			if err = s.syncPlayerBattlesFromAPI(ctx, playerName, config); err != nil {
				log.Fatalf("Player: %s Failed to sync player battles from API: %v", playerName, err)
			}
			// We log but do not fail immediately, maybe we can still return local data
			// (In a real app, you might want to use a proper logger here)
		}
	}

	// Step 2: Query the local PlayerBattleIndex collection to find matching battle IDs
	indexes, err := s.repository.GetPlayerBattleIndexes(ctx, strings.ToLower(playerName), filter)
	if err != nil {
		return nil, nil, err
	}

	if len(indexes) == 0 {
		return nil, nil, nil
	}

	// Extract BattleIDs
	var battleIDs []int64
	for _, idx := range indexes {
		battleIDs = append(battleIDs, idx.BattleID)
	}

	// Step 3: Fetch the full BattleInfo and BattleEvents for each ID in batch
	var g errgroup.Group
	var battles []*domain.BattleInfo
	var eventsMap map[int64][]domain.BattleEvent

	g.Go(func() error {
		var err error
		battles, err = s.repository.GetBattleInfos(ctx, battleIDs)
		return err
	})

	g.Go(func() error {
		var err error
		eventsMap, err = s.repository.GetBattleEventsBatch(ctx, battleIDs)
		return err
	})

	if err := g.Wait(); err != nil {
		return nil, nil, err
	}

	return battles, eventsMap, nil
}

// syncPlayerBattlesFromAPI encapsulates the logic previously in cmd/player_monitor/main.go
func (s *collectorService) syncPlayerBattlesFromAPI(ctx context.Context, playerName string, config *domain.PlayerBattlesQueryConfig) error {
	var waterMarkBattleID int64
	hasMonitorRecord := false
	if config == nil {
		config = &domain.PlayerBattlesQueryConfig{}
	}
	if !config.ForceRefresh {
		monitor, err := s.repository.GetPlayerMonitor(ctx, playerName)
		if err == nil && monitor != nil {
			hasMonitorRecord = true
			waterMarkBattleID = monitor.LatestBattleID
		}
	}

	page := 1
	var firstPageFirstBattleID int64
	reachedWaterMark := false
	var battlesToProcess []int64

	var bar1 *mpb.Bar
	if config.Progress != nil {
		bar1, _ = config.Progress.Add(0,
			mpb.SpinnerStyle(" ").Build(),
			mpb.BarRemoveOnComplete(),
			mpb.PrependDecorators(
				decor.Name(fmt.Sprintf("[拉取战斗历史][%s] ", playerName)),
				decor.Any(func(s decor.Statistics) string {
					return fmt.Sprintf("当前页: %d", s.Current)
				}),
			))
	}
	for {
		if bar1 != nil {
			bar1.SetCurrent(int64(page))
		}
		battleIDs, err := s.client.SearchPlayerBattles(ctx, playerName, page)
		if err != nil {
			return err
		}

		if len(battleIDs) == 0 {
			break
		}

		if page == 1 && len(battleIDs) > 0 {
			firstPageFirstBattleID = battleIDs[0]
		}

		for _, bid := range battleIDs {
			if hasMonitorRecord {
				if bid <= waterMarkBattleID {
					reachedWaterMark = true
					break
				}
			}
			battlesToProcess = append(battlesToProcess, bid)
		}
		if len(battlesToProcess) == 0 {
			break
		}
		if reachedWaterMark {
			break
		}
		page++
		// A small sleep to prevent hitting rate limits
		// In a service method, this might be better handled by a rate limiter, but we'll keep it simple
	}
	if bar1 != nil {
		bar1.SetTotal(int64(page), true)
	}

	var bar2 *mpb.Bar
	if config.Progress != nil && bar1 != nil {
		bar2, _ = config.Progress.Add(int64(len(battlesToProcess)),
			util.CustomBarStyle.Build(),
			mpb.BarQueueAfter(bar1),
			mpb.BarFillerClearOnComplete(),
			mpb.PrependDecorators(
				decor.Name(fmt.Sprintf("[加载战斗详情][%s] ", playerName)),
				decor.CountersNoUnit("%d / %d", decor.WCSyncSpace),
			))
	}

	runner := util.NewConcurrentRunner(fmt.Sprintf("[BattleDetail][%s]", playerName), 10, func(ctx context.Context, item int64) error {
		_, _, _, _ = s.CollectBattle(ctx, item)
		if bar2 != nil {
			bar2.Increment()
		}

		return nil
	})
	runner.Run(ctx, battlesToProcess)

	if firstPageFirstBattleID > 0 {
		newMonitor := &domain.PlayerMonitor{
			PlayerName:     playerName,
			LatestBattleID: firstPageFirstBattleID,
			UpdatedAt:      time.Now(), // time package needs to be imported if not already
		}
		_ = s.repository.SavePlayerMonitor(ctx, newMonitor)
	}

	return nil
}
