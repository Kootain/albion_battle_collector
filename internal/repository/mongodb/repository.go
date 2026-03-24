package mongodb

import (
	"context"
	"time"

	"albion_battle_collector/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type repository struct {
	db                    *mongo.Database
	battleInfoColl        *mongo.Collection
	battleEventsColl      *mongo.Collection
	playerMonitorColl     *mongo.Collection
	playerBattleIndexColl *mongo.Collection
}

// NewRepository creates a new MongoDB repository instance.
func NewRepository(db *mongo.Database) domain.Repository {
	return &repository{
		db:                    db,
		battleInfoColl:        db.Collection("battle_infos"),
		battleEventsColl:      db.Collection("battle_events"),
		playerMonitorColl:     db.Collection("player_monitors"),
		playerBattleIndexColl: db.Collection("player_battle_indexes"),
	}
}

func (r *repository) GetBattleInfo(ctx context.Context, battleID int64) (*domain.BattleInfo, error) {
	var info domain.BattleInfo
	filter := bson.M{"_id": battleID}
	err := r.battleInfoColl.FindOne(ctx, filter).Decode(&info)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // Return nil if not found
		}
		return nil, err
	}
	return &info, nil
}

func (r *repository) GetBattleInfos(ctx context.Context, battleIDs []int64) ([]*domain.BattleInfo, error) {
	if len(battleIDs) == 0 {
		return nil, nil
	}

	filter := bson.M{"_id": bson.M{"$in": battleIDs}}
	cursor, err := r.battleInfoColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var infos []*domain.BattleInfo
	if err := cursor.All(ctx, &infos); err != nil {
		return nil, err
	}

	return infos, nil
}

func (r *repository) SaveBattleInfo(ctx context.Context, info *domain.BattleInfo) error {
	opts := options.Replace().SetUpsert(true)
	filter := bson.M{"_id": info.ID}
	_, err := r.battleInfoColl.ReplaceOne(ctx, filter, info, opts)
	return err
}

func (r *repository) GetBattleEvents(ctx context.Context, battleID int64) ([]domain.BattleEvent, error) {
	filter := bson.M{"BattleId": battleID}
	opts := options.Find().SetSort(bson.D{{Key: "TimeStamp", Value: 1}}) // Sort by TimeStamp ascending
	cursor, err := r.battleEventsColl.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []domain.BattleEvent
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, nil
	}
	return events, nil
}

func (r *repository) GetBattleEventsBatch(ctx context.Context, battleIDs []int64) (map[int64][]domain.BattleEvent, error) {
	if len(battleIDs) == 0 {
		return nil, nil
	}

	filter := bson.M{"BattleId": bson.M{"$in": battleIDs}}
	opts := options.Find().SetSort(bson.D{{Key: "TimeStamp", Value: 1}})

	cursor, err := r.battleEventsColl.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var allEvents []domain.BattleEvent
	if err := cursor.All(ctx, &allEvents); err != nil {
		return nil, err
	}

	result := make(map[int64][]domain.BattleEvent)
	for _, event := range allEvents {
		result[event.BattleId] = append(result[event.BattleId], event)
	}

	return result, nil
}

func (r *repository) SaveBattleEvents(ctx context.Context, battleID int64, events []domain.BattleEvent) error {
	if len(events) == 0 {
		return nil
	}

	// We can use bulk write to update/insert events
	var models []mongo.WriteModel
	for _, event := range events {
		filter := bson.M{"_id": event.EventId}
		update := bson.M{"$set": event}
		model := mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(update).SetUpsert(true)
		models = append(models, model)
	}

	opts := options.BulkWrite().SetOrdered(false)
	_, err := r.battleEventsColl.BulkWrite(ctx, models, opts)
	return err
}

func (r *repository) GetPlayerMonitor(ctx context.Context, playerName string) (*domain.PlayerMonitor, error) {
	var monitor domain.PlayerMonitor
	filter := bson.M{"_id": playerName}
	err := r.playerMonitorColl.FindOne(ctx, filter).Decode(&monitor)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &monitor, nil
}

func (r *repository) SavePlayerMonitor(ctx context.Context, monitor *domain.PlayerMonitor) error {
	opts := options.Replace().SetUpsert(true)
	filter := bson.M{"_id": monitor.PlayerName}
	_, err := r.playerMonitorColl.ReplaceOne(ctx, filter, monitor, opts)
	return err
}

func (r *repository) SavePlayerBattleIndex(ctx context.Context, index *domain.PlayerBattleIndex) error {
	opts := options.Replace().SetUpsert(true)
	filter := bson.M{"_id": index.BattleID}
	_, err := r.playerBattleIndexColl.ReplaceOne(ctx, filter, index, opts)
	return err
}

func (r *repository) GetPlayerBattleIndexes(ctx context.Context, playerName string, filter *domain.PlayerBattlesFilter) ([]*domain.PlayerBattleIndex, error) {
	query := bson.M{"players": playerName}
	if filter == nil {
		filter = &domain.PlayerBattlesFilter{}
	}
	if filter.Duration != nil {
		cutoffTime := time.Now().Add(-*filter.Duration)
		query["startTime"] = bson.M{"$gte": cutoffTime}
	}

	opts := options.Find().SetSort(bson.D{{Key: "startTime", Value: -1}}) // Sort by StartTime descending (newest first)
	if filter.Limit != nil && *filter.Limit > 0 {
		opts.SetLimit(int64(*filter.Limit))
	}

	cursor, err := r.playerBattleIndexColl.Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var indexes []*domain.PlayerBattleIndex
	if err := cursor.All(ctx, &indexes); err != nil {
		return nil, err
	}

	return indexes, nil
}
