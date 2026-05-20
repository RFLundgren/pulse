package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/extism/go-pdk"
)

// ── Navidrome API types (field names must match capabilities YAML exactly) ──

type ArtistRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	MBID string `json:"mbid,omitempty"`
}

type ArtistBiographyResponse struct {
	Biography string `json:"biography"`
}

type TrackInfo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	AlbumArtist string  `json:"albumArtist"`
	Album       string  `json:"album"`
	Duration    float64 `json:"duration"`
	Genre       string  `json:"genre"`
}

// ScrobbleRequest matches nd_scrobbler_scrobble input schema.
type ScrobbleRequest struct {
	Username  string    `json:"username"`
	Track     TrackInfo `json:"track"`
	Timestamp int64     `json:"timestamp"` // Unix seconds
}

// ── Internal storage types ──

type PlayLogEntry struct {
	Timestamp string  `json:"t"`
	TrackID   string  `json:"tid"`
	TrackName string  `json:"tn,omitempty"`
	Artist    string  `json:"a"`
	Duration  float64 `json:"d"`
	Genre     string  `json:"g"`
}

// ── Snapshot output types ──

// Snapshot holds aggregated listening stats for one period.
type Snapshot struct {
	Period     string         `json:"period"`
	TotalTime  int            `json:"total_minutes"`
	TopArtists []RankedItem   `json:"top_artists"`
	TopGenres  []RankedItem   `json:"top_genres"`
	Obsession  *ObsessionStat `json:"obsession,omitempty"`
	Persona    *PersonaStat   `json:"persona,omitempty"`
	Summary    string         `json:"summary"`
}

type PersonaStat struct {
	DiscoveryScore int      `json:"discovery_score"`
	NewArtists     []string `json:"new_artists,omitempty"`
	Style          string   `json:"style"`
}

type ObsessionStat struct {
	TrackName string `json:"track_name"`
	Artist    string `json:"artist"`
	PlayCount int    `json:"play_count"`
	Date      string `json:"date"`
}

type RankedItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// PulseData is the full payload returned in the biography field.
type PulseData struct {
	Weekly  map[string]Snapshot `json:"weekly"`
	Monthly map[string]Snapshot `json:"monthly"`
	Yearly  map[string]Snapshot `json:"yearly"`
}

type PluginConfig struct {
	EnableWeekly  bool `json:"enableWeekly"`
	EnableMonthly bool `json:"enableMonthly"`
	EnableYearly  bool `json:"enableYearly"`
	RetentionDays int  `json:"retentionDays"`
	SeedMockData  bool `json:"seedMockData"`
}

type aggState struct {
	TotalDuration    float64
	ArtistCounts     map[string]int
	GenreCounts      map[string]int
	DailyTrackCounts map[string]map[string]int
	TrackMetadata    map[string]PlayLogEntry
}

// ── Config ──

func getConfig() PluginConfig {
	var config PluginConfig
	confStr, ok := pdk.GetConfig("config")
	if !ok {
		return PluginConfig{EnableMonthly: true, EnableYearly: true, RetentionDays: 90}
	}
	json.Unmarshal([]byte(confStr), &config)
	return config
}

// ── KVStore index helpers ──

func addToLogIndex(username, key string) {
	indexKey := fmt.Sprintf("log_index:%s", username)
	var keys []string
	if data := pdk.GetVar(indexKey); data != nil {
		json.Unmarshal(data, &keys)
	}
	keys = append(keys, key)
	data, _ := json.Marshal(keys)
	pdk.SetVar(indexKey, data)
}

func addToSnapshotIndex(username, period string) {
	indexKey := fmt.Sprintf("snapshot_index:%s", username)
	var periods []string
	if data := pdk.GetVar(indexKey); data != nil {
		json.Unmarshal(data, &periods)
	}
	for _, p := range periods {
		if p == period {
			return
		}
	}
	periods = append(periods, period)
	data, _ := json.Marshal(periods)
	pdk.SetVar(indexKey, data)
}

// ── Aggregation helpers ──

func rankMap(m map[string]int, limit int) []RankedItem {
	items := make([]RankedItem, 0, len(m))
	for k, v := range m {
		items = append(items, RankedItem{Name: k, Count: v})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Count > items[j].Count })
	if len(items) > limit {
		return items[:limit]
	}
	return items
}

// entryMatchesPeriod returns true if the log entry falls within the given period.
// Period formats: "2026-05" (monthly), "2026" (yearly), "2026-W20" (weekly).
func entryMatchesPeriod(entry PlayLogEntry, period string) bool {
	if strings.Contains(period, "-W") {
		parts := strings.Split(period, "-W")
		if len(parts) != 2 {
			return false
		}
		year, week := 0, 0
		fmt.Sscanf(parts[0], "%d", &year)
		fmt.Sscanf(parts[1], "%d", &week)
		t, err := time.Parse(time.RFC3339, entry.Timestamp)
		if err != nil {
			return false
		}
		y, w := t.ISOWeek()
		return y == year && w == week
	}
	return strings.HasPrefix(entry.Timestamp, period)
}

// ── Core snapshot generation ──

func generateSnapshot(username, period string) {
	state := aggState{
		ArtistCounts:     make(map[string]int),
		GenreCounts:      make(map[string]int),
		DailyTrackCounts: make(map[string]map[string]int),
		TrackMetadata:    make(map[string]PlayLogEntry),
	}

	var logKeys []string
	if data := pdk.GetVar(fmt.Sprintf("log_index:%s", username)); data != nil {
		json.Unmarshal(data, &logKeys)
	}

	for _, key := range logKeys {
		data := pdk.GetVar(key)
		if data == nil {
			continue
		}
		var entry PlayLogEntry
		if err := json.Unmarshal(data, &entry); err != nil {
			continue
		}
		if !entryMatchesPeriod(entry, period) {
			continue
		}
		state.TotalDuration += entry.Duration
		state.ArtistCounts[entry.Artist]++
		state.GenreCounts[entry.Genre]++
		if len(entry.Timestamp) >= 10 {
			date := entry.Timestamp[:10]
			if state.DailyTrackCounts[date] == nil {
				state.DailyTrackCounts[date] = make(map[string]int)
			}
			state.DailyTrackCounts[date][entry.TrackID]++
			state.TrackMetadata[entry.TrackID] = entry
		}
	}

	// Discovery / persona tracking
	knownMap := make(map[string]bool)
	if data := pdk.GetVar(fmt.Sprintf("known_artists:%s", username)); data != nil {
		json.Unmarshal(data, &knownMap)
	}
	discoveryCount := 0
	newArtists := []string{}
	for artist := range state.ArtistCounts {
		if !knownMap[artist] {
			discoveryCount++
			newArtists = append(newArtists, artist)
			knownMap[artist] = true
		}
	}
	updatedKnown, _ := json.Marshal(knownMap)
	pdk.SetVar(fmt.Sprintf("known_artists:%s", username), updatedKnown)

	totalArtists := len(state.ArtistCounts)
	discoveryScore := 0
	if totalArtists > 0 {
		discoveryScore = (discoveryCount * 100) / totalArtists
	}
	style := "Loyalist"
	if discoveryScore > 50 {
		style = "Explorer"
	} else if discoveryScore > 20 {
		style = "Tastemaker"
	}
	persona := &PersonaStat{DiscoveryScore: discoveryScore, NewArtists: newArtists, Style: style}

	// Obsession: track played >3 times in one day
	var topObsession *ObsessionStat
	maxPlays := 0
	for date, tracks := range state.DailyTrackCounts {
		for trackID, count := range tracks {
			if count > maxPlays && count > 3 {
				maxPlays = count
				meta := state.TrackMetadata[trackID]
				topObsession = &ObsessionStat{TrackName: meta.TrackName, Artist: meta.Artist, PlayCount: count, Date: date}
			}
		}
	}

	topArtists := rankMap(state.ArtistCounts, 5)
	totalMinutes := int(state.TotalDuration / 60)
	topArtistName := "nobody"
	if len(topArtists) > 0 {
		topArtistName = topArtists[0].Name
	}
	summary := fmt.Sprintf("In %s, you listened to %d minutes of music. Your top artist was %s, and you were a %s with %d discoveries!",
		period, totalMinutes, topArtistName, style, discoveryCount)

	snapshot := Snapshot{
		Period:     period,
		TotalTime:  totalMinutes,
		TopArtists: topArtists,
		TopGenres:  rankMap(state.GenreCounts, 5),
		Obsession:  topObsession,
		Persona:    persona,
		Summary:    summary,
	}

	snapshotJSON, _ := json.Marshal(snapshot)
	pdk.SetVar(fmt.Sprintf("snapshot:%s:%s", username, period), snapshotJSON)
	addToSnapshotIndex(username, period)
}

// generatePendingSnapshots checks today's date and generates any snapshots that are due.
// Skips generation if the snapshot already exists in KVStore.
func generatePendingSnapshots(username string, config PluginConfig) {
	now := time.Now()

	if config.EnableWeekly && now.Weekday() == time.Monday {
		lastWeek := now.AddDate(0, 0, -7)
		year, week := lastWeek.ISOWeek()
		period := fmt.Sprintf("%d-W%02d", year, week)
		if pdk.GetVar(fmt.Sprintf("snapshot:%s:%s", username, period)) == nil {
			generateSnapshot(username, period)
		}
	}

	if config.EnableMonthly && now.Day() == 1 {
		period := now.AddDate(0, -1, 0).Format("2006-01")
		if pdk.GetVar(fmt.Sprintf("snapshot:%s:%s", username, period)) == nil {
			generateSnapshot(username, period)
		}
	}

	if config.EnableYearly && now.Month() == time.January && now.Day() == 1 {
		period := fmt.Sprintf("%d", now.Year()-1)
		if pdk.GetVar(fmt.Sprintf("snapshot:%s:%s", username, period)) == nil {
			generateSnapshot(username, period)
		}
	}
}

// loadAllSnapshots reads every stored snapshot and organises them by type.
func loadAllSnapshots(username string) PulseData {
	result := PulseData{
		Weekly:  make(map[string]Snapshot),
		Monthly: make(map[string]Snapshot),
		Yearly:  make(map[string]Snapshot),
	}

	var periods []string
	if data := pdk.GetVar(fmt.Sprintf("snapshot_index:%s", username)); data != nil {
		json.Unmarshal(data, &periods)
	}

	for _, period := range periods {
		data := pdk.GetVar(fmt.Sprintf("snapshot:%s:%s", username, period))
		if data == nil {
			continue
		}
		var snap Snapshot
		if err := json.Unmarshal(data, &snap); err != nil {
			continue
		}
		switch {
		case strings.Contains(period, "-W"):
			result.Weekly[period] = snap
		case len(period) == 4: // "2026" → yearly
			result.Yearly[period] = snap
		default: // "2026-05" → monthly
			result.Monthly[period] = snap
		}
	}

	return result
}

func generateMockData(username string) {
	now := time.Now()
	for i := 0; i < 30; i++ {
		day := now.AddDate(0, 0, -i)
		entry := PlayLogEntry{
			Timestamp: day.Format(time.RFC3339),
			TrackID:   "mock_1",
			TrackName: "Mock Song",
			Artist:    "Mock Artist",
			Duration:  180,
			Genre:     "Mock Genre",
		}
		data, _ := json.Marshal(entry)
		key := fmt.Sprintf("logs:%s:%d", username, day.UnixNano())
		pdk.SetVar(key, data)
		addToLogIndex(username, key)
	}
}

// ── Plugin exports ──

// nd_on_init is called once after the plugin loads.
// It seeds mock data (if configured) and generates any snapshots due today.
//
//go:wasmexport nd_on_init
func nd_on_init() int32 {
	config := getConfig()

	if config.SeedMockData {
		if pdk.GetVar(fmt.Sprintf("log_index:%s", "admin")) == nil {
			generateMockData("admin")
		}
	}

	generatePendingSnapshots("admin", config)
	return 0
}

// nd_get_artist_biography intercepts requests for artist "PULSE" and returns
// all stored weekly, monthly, and yearly snapshots as JSON in the biography field.
// For any other artist it returns ErrNotFound so Navidrome tries other agents.
//
//go:wasmexport nd_get_artist_biography
func nd_get_artist_biography() int32 {
	var input ArtistRequest
	if err := pdk.InputJSON(&input); err != nil {
		pdk.SetError(err)
		return -1
	}

	if strings.ToUpper(input.Name) != "PULSE" {
		pdk.SetError(errors.New("not found"))
		return -1
	}

	config := getConfig()

	// Auto-seed if the library has never had any plays
	if pdk.GetVar(fmt.Sprintf("log_index:%s", "admin")) == nil {
		generateMockData("admin")
		now := time.Now()
		generateSnapshot("admin", now.Format("2006-01"))
		generateSnapshot("admin", fmt.Sprintf("%d", now.Year()))
	}

	// Generate any snapshots that are due today
	generatePendingSnapshots("admin", config)

	pulseData := loadAllSnapshots("admin")
	pulseJSON, _ := json.Marshal(pulseData)

	pdk.OutputJSON(ArtistBiographyResponse{Biography: string(pulseJSON)})
	return 0
}

// nd_scrobbler_scrobble records a completed play to KVStore.
//
//go:wasmexport nd_scrobbler_scrobble
func nd_scrobbler_scrobble() int32 {
	var input ScrobbleRequest
	if err := pdk.InputJSON(&input); err != nil {
		return 1
	}
	entry := PlayLogEntry{
		Timestamp: time.Unix(input.Timestamp, 0).UTC().Format(time.RFC3339),
		TrackID:   input.Track.ID,
		TrackName: input.Track.Title,
		Artist:    input.Track.Artist,
		Duration:  input.Track.Duration,
		Genre:     input.Track.Genre,
	}
	entryJSON, _ := json.Marshal(entry)
	key := fmt.Sprintf("logs:%s:%d", input.Username, time.Now().UnixNano())
	pdk.SetVar(key, entryJSON)
	addToLogIndex(input.Username, key)
	return 0
}

func main() {}
