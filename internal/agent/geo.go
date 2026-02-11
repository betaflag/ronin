package agent

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

type GeoInfo struct {
	PublicIP string
	City     string
	Country  string
}

type GeoCache struct {
	mu   sync.RWMutex
	info GeoInfo
}

func (g *GeoCache) Get() GeoInfo {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.info
}

func (g *GeoCache) update(info GeoInfo) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.info = info
}

func NewGeoCache(ctx context.Context) *GeoCache {
	gc := &GeoCache{}
	if info, err := LookupGeo(); err == nil {
		gc.info = info
		log.Printf("geo: %s (%s, %s)", info.PublicIP, info.City, info.Country)
	} else {
		log.Printf("geo lookup failed: %v", err)
	}
	go gc.refreshLoop(ctx)
	return gc
}

func (g *GeoCache) refreshLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if info, err := LookupGeo(); err == nil {
				g.update(info)
			}
		}
	}
}

type ipAPIResponse struct {
	Query       string `json:"query"`
	City        string `json:"city"`
	CountryCode string `json:"countryCode"`
	Status      string `json:"status"`
}

func LookupGeo() (GeoInfo, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://ip-api.com/json/")
	if err != nil {
		return GeoInfo{}, err
	}
	defer resp.Body.Close()

	var result ipAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return GeoInfo{}, err
	}

	return GeoInfo{
		PublicIP: result.Query,
		City:    result.City,
		Country: result.CountryCode,
	}, nil
}
