package main

import (
	"bufio"
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"albion_battle_collector/internal/client"
	"albion_battle_collector/internal/domain"
	"albion_battle_collector/internal/repository/mongodb"
	"albion_battle_collector/internal/service"
	"albion_battle_collector/internal/util"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

// 监控的用户名单，如果没有提供文件，则使用默认的硬编码名单
var defaultPlayerNames = []string{
	"Kootain",
	"0linglin",
	"BaoZzzz",
}

const (
	mongoURI          = "mongodb://192.168.31.44:27017"
	dbName            = "albion_collector"
	pollInterval      = 5 * time.Minute // 每一轮轮询的间隔时间
	playerConcurrency = 10              // 同时处理的玩家数量
	forceRefresh      = false           // 是否强制刷新

)

var (
	bar *mpb.Progress
)

func init() {
	bar = mpb.New(mpb.WithWidth(64))
	log.SetOutput(bar)
}

func main() {
	playerFile := flag.String("file", "", "Path to the file containing player names (one per line)")
	flag.Parse()

	var playerNames []string
	if *playerFile != "" {
		names, err := readPlayerNamesFromFile(*playerFile)
		if err != nil {
			log.Fatalf("Failed to read player names from file: %v", err)
		}
		playerNames = names
	} else {
		playerNames = defaultPlayerNames
		log.Println("No player file provided. Using default player list.")
	}

	if len(playerNames) == 0 {
		log.Fatal("Player list is empty. Exiting.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. 初始化 MongoDB 连接
	log.Printf("Connecting to MongoDB at %s...", mongoURI)
	db, err := mongodb.Connect(ctx, mongoURI, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	log.Println("Successfully connected to MongoDB.")

	// 2. 初始化各个组件
	repo := mongodb.NewRepository(db)
	apiClient := client.NewAlbionAPIClient()

	config := domain.Config{}
	collectorSvc := service.NewCollectorService(apiClient, repo, config)

	// 3. 处理优雅退出
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigChan
		log.Printf("Received signal %v, shutting down...", sig)
		cancel()
	}()

	// 4. 开始持续轮询任务
	log.Println("Starting player monitor app...")
	runMonitor(ctx, collectorSvc, playerNames)
}

func runMonitor(ctx context.Context, svc domain.CollectorService, players []string) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	// 启动时立即执行一次
	processPlayers(ctx, svc, players)

	for {
		select {
		case <-ctx.Done():
			log.Println("Monitor stopped.")
			return
		case <-ticker.C:
			processPlayers(ctx, svc, players)
		}
	}
}

func processPlayers(ctx context.Context, svc domain.CollectorService, players []string) {
	log.Println("--- Starting a new polling cycle ---")

	barPlayerCh, _ := bar.Add(int64(len(players)),
		util.CustomBarStyle.Build(),
		mpb.BarPriority(999),
		mpb.PrependDecorators(
			decor.Name("Players: "),
			decor.CountersNoUnit("%d / %d", decor.WCSyncSpace),
		),
		mpb.AppendDecorators(
			decor.Percentage(decor.WCSyncSpace),
			decor.Name(" | 剩余: "),
			// 2. 添加预估剩余时间 (ETA)
			decor.AverageETA(decor.ET_STYLE_GO),
		),
	)

	config := &domain.PlayerBattlesQueryConfig{
		DisableAPI:   false,
		ForceRefresh: forceRefresh,
		Progress:     bar,
	}

	playerCh := make(chan string, len(players))
	for _, player := range players {
		playerCh <- player
	}
	close(playerCh)

	var wg sync.WaitGroup

	for i := 0; i < playerConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for player := range playerCh {
				if ctx.Err() != nil {
					return
				}
				processSinglePlayer(ctx, svc, player, config)
				barPlayerCh.Increment()
			}
		}()
	}

	wg.Wait()

	log.Println("--- Finished polling cycle ---")
}

func processSinglePlayer(ctx context.Context, svc domain.CollectorService, player string, config *domain.PlayerBattlesQueryConfig) {
	// Setup filter and config (defaults)
	filter := domain.PlayerBattlesFilter{}

	// Call the new service method which encapsulates all the fetching and sync logic
	_, _, err := svc.GetPlayerBattles(ctx, player, &filter, config)

	if err != nil {
		log.Printf("[Error] Failed to process battles for player %s: %v", player, err)
	}

}

// readPlayerNamesFromFile reads a file and returns a slice of player names.
// It ignores empty lines and lines starting with '#'.
func readPlayerNamesFromFile(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var names []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		names = append(names, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return names, nil
}
