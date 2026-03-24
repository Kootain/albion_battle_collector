package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"albion_battle_collector/internal/domain"
	"albion_battle_collector/internal/util"

	"github.com/PuerkitoBio/goquery"
)

const (
	baseURL      = "https://gameinfo-sgp.albiononline.com/api/gameinfo"
	searchAPIURL = "https://east.albionbb.com"
)

type albionAPIClient struct {
	client        *http.Client
	battleLimiter util.RateLimiter
	eventsLimiter util.RateLimiter
	searchLimiter util.RateLimiter
}

// NewAlbionAPIClient creates a new APIClient for Albion Online.
func NewAlbionAPIClient() domain.APIClient {
	return &albionAPIClient{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		// Battle Info API: Allow 5 requests per second, burst of 2
		battleLimiter: util.NewRateLimiter(50.0, 10),
		// Battle Events API: Allow 3 requests per second, burst of 2
		eventsLimiter: util.NewRateLimiter(50.0, 10),
		// Search API: Allow 1 request per second, burst of 1
		searchLimiter: util.NewRateLimiter(10.0, 5),
	}
}

func (c *albionAPIClient) GetBattleInfo(ctx context.Context, battleID int64) (*domain.BattleInfo, error) {
	if err := c.battleLimiter.Wait(ctx); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/battles/%d", baseURL, battleID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get battle info: status %d", resp.StatusCode)
	}

	var info domain.BattleInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return &info, nil
}

func (c *albionAPIClient) GetBattleEvents(ctx context.Context, battleID int64) ([]domain.BattleEvent, error) {
	var allEvents []domain.BattleEvent
	limit := 51
	offset := 0

	for {
		if err := c.eventsLimiter.Wait(ctx); err != nil {
			return nil, err
		}

		url := fmt.Sprintf("%s/events/battle/%d?offset=%d&limit=%d", baseURL, battleID, offset, limit)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		resp, err := c.client.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to get battle events: status %d", resp.StatusCode)
		}

		var events []domain.BattleEvent
		err = json.NewDecoder(resp.Body).Decode(&events)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if len(events) == 0 {
			break
		}

		allEvents = append(allEvents, events...)

		if len(events) < limit {
			break
		}
		offset += limit
	}

	return allEvents, nil
}

func (c *albionAPIClient) SearchPlayerBattles(ctx context.Context, playerName string, page int) ([]int64, error) {
	if err := c.searchLimiter.Wait(ctx); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/?search=%s&page=%d", searchAPIURL, playerName, page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to search player battles: status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var battleIDs []int64
	re := regexp.MustCompile(`battles/(\d+)`)

	doc.Find("tbody tr td.underline a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists {
			// Extract digits from the href (format: battles/${battleID})
			matches := re.FindStringSubmatch(href)
			if len(matches) > 1 {
				id, err := strconv.ParseInt(matches[1], 10, 64)
				if err == nil {
					battleIDs = append(battleIDs, id)
				}
			}
		}
	})
	return battleIDs, nil
}
