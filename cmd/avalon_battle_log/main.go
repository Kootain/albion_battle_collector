package main

import (
	"context"
	"log"
	"net/http"

	"albion_battle_collector/internal/client"
	"albion_battle_collector/internal/domain"
	"albion_battle_collector/internal/game"
	"albion_battle_collector/internal/repository/mongodb"
	"albion_battle_collector/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

const (
	mongoURI       = "mongodb://192.168.31.44:27017"
	dbName         = "albion_collector"
	concurrencyNum = 40
)

func main() {
	ctx := context.Background()
	log.Printf("Connecting to MongoDB at %s...", mongoURI)
	db, err := mongodb.Connect(ctx, mongoURI, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	log.Println("Successfully connected to MongoDB.")

	repo := mongodb.NewRepository(db)
	apiClient := client.NewAlbionAPIClient()

	config := domain.Config{
		ConcurrencyLimit: concurrencyNum,
	}
	collectorSvc := service.NewCollectorService(apiClient, repo, config)

	// 设置 Gin 路由
	r := gin.Default()

	// 启用 CORS 中间件，允许所有来源的跨域请求
	r.Use(cors.Default())

	r.GET("/api/v1/performance", func(c *gin.Context) {
		playerName := c.Query("player")
		if playerName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "player parameter is required"})
			return
		}

		// 这里创建临时的进度条容器，避免在后台服务中刷屏，如果不需要进度条也可以传nil

		battleInfos, battleDetail, err := collectorSvc.GetPlayerBattles(c.Request.Context(), playerName, &domain.PlayerBattlesFilter{}, &domain.PlayerBattlesQueryConfig{
			Progress: nil,
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		rs := []*game.BattleAnalyzeResult{}
		for _, battleInfo := range battleInfos {
			r := game.AnalyzeAvalonBattle(battleInfo, battleDetail[battleInfo.ID])
			if r == nil {
				continue
			}
			rs = append(rs, r)
		}

		p_perf := game.AnalyzePlayerAvalonPerformance(playerName, rs)

		// 将分析结果以 JSON 格式返回
		c.JSON(http.StatusOK, p_perf)
	})

	log.Println("Starting API server on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
