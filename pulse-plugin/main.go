package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/extism/go-pdk"
)

// Data structures for Navidrome scrobble events
type TrackInfo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	Album       string `json:"album"`
	Duration    int    `json:"duration"`
	Genre       string `json:"genre"`
	ArtistID    string `json:"artistId"`
}

type UserInfo struct {
	Username string `json:"username"`
}

type ScrobbleInput struct {
	Track     TrackInfo `json:"track"`
	User      UserInfo  `json:"user"`
	Timestamp string    `json:"timestamp"`
	Source    string    `json:"source"`
}

// Internal log entry format for KVStore
type PlayLogEntry struct {
	Timestamp string `json:"t"`
	TrackID   string `json:"tid"`
	TrackName string `json:"tn,omitempty"` // Added track name for obsession reporting
	Artist    string `json:"a"`
	Duration  int    `json:"d"`
	Genre     string `json:"g"`
	Source    string `json:"s"`
}

// Data structures for the Snapshot JSON
type Snapshot struct {
	Period     string            `json:"period"` // e.g., "2026-05", "2026-W21", "2026"
	TotalTime  int               `json:"total_minutes"`
	TopArtists []RankedItem      `json:"top_artists"`
	TopGenres  []RankedItem      `json:"top_genres"`
	Sources    map[string]int    `json:"sources"`
	Obsession  *ObsessionStat    `json:"obsession,omitempty"`
}

type ObsessionStat struct {
	TrackName string `json:"track_name"`
	Artist    string `json:"artist"`
	PlayCount int    `json:"play_count"`
	Date      string `json:"date"` // The day the obsession happened
}

type RankedItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Metadata Agent Input
type MetadataInput struct {
	ID   string `json:"id"`
	Type string `json:"type"` // "artist" or "album"
}

type MetadataOutput struct {
	Biography string `json:"biography,omitempty"`
}

// Plugin Configuration
type PluginConfig struct {
	EnableWeekly  bool `json:"enableWeekly"`
	EnableMonthly bool `json:"enableMonthly"`
	EnableYearly  bool `json:"enableYearly"`
}

// Internal helper for aggregation
type aggState struct {
	TotalDuration int
	ArtistCounts  map[string]int
	GenreCounts   map[string]int
	SourceCounts  map[string]int
	// Daily counts for obsession: [date][trackID]count
	DailyTrackCounts map[string]map[string]int
	TrackMetadata    map[string]PlayLogEntry // To look up names later
}

// rankMap converts a map of counts to a sorted slice of RankedItems
func rankMap(m map[string]int, limit int) []RankedItem {
	items := make([]RankedItem, 0, len(m))
	for k, v := range m {
		items = append(items, RankedItem{Name: k, Count: v})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})

	if len(items) > limit {
		return items[:limit]
	}
	return items
}

func getConfig() PluginConfig {
	var config PluginConfig
	confStr, err := pdk.GetConfig("config")
	if err != nil {
		return PluginConfig{EnableMonthly: true, EnableYearly: true}
	}
	json.Unmarshal([]byte(confStr), &config)
	return config
}

// generateSnapshot iterates through logs for a specific period and aggregates stats
func generateSnapshot(username string, period string) {
	state := aggState{
		ArtistCounts:     make(map[string]int),
		GenreCounts:      make(map[string]int),
		SourceCounts:     make(map[string]int),
		DailyTrackCounts: make(map[string]map[string]int),
		TrackMetadata:    make(map[string]PlayLogEntry),
	}

	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: Generating snapshot for %s - %s", username, period))

	// [Placeholder for host.KVStoreList loop]
	// Within the loop, we would do:
	// dateKey := entry.Timestamp[:10] // YYYY-MM-DD
	// if _, ok := state.DailyTrackCounts[dateKey]; !ok {
	//     state.DailyTrackCounts[dateKey] = make(map[string]int)
	// }
	// state.DailyTrackCounts[dateKey][entry.TrackID]++
	// state.TrackMetadata[entry.TrackID] = entry

	// Calculate Obsession
	var topObsession *ObsessionStat
	maxPlays := 0
	for date, tracks := range state.DailyTrackCounts {
		for trackID, count := range tracks {
			if count > maxPlays && count > 3 { // Threshold of 3 plays to be an obsession
				maxPlays = count
				metadata := state.TrackMetadata[trackID]
				topObsession = &ObsessionStat{
					TrackName: metadata.TrackName,
					Artist:    metadata.Artist,
					PlayCount: count,
					Date:      date,
				}
			}
		}
	}

	snapshot := Snapshot{
		Period:     period,
		TotalTime:  state.TotalDuration / 60,
		TopArtists: rankMap(state.ArtistCounts, 5),
		TopGenres:  rankMap(state.GenreCounts, 5),
		Sources:    state.SourceCounts,
		Obsession:  topObsession,
	}

	snapshotJSON, _ := json.Marshal(snapshot)
	snapshotKey := fmt.Sprintf("snapshot:%s:%s", username, period)
	pdk.SetVar(snapshotKey, snapshotJSON)
}

//go:wasmexport nd_metadata_get_artist_info
func ndGetArtistInfo() int32 {
	var input MetadataInput
	if err := pdk.InputJSON(&input); err != nil {
		return 0
	}

	if len(input.ID) > 6 && input.ID[:6] == "PULSE:" {
		username := "admin"
		snapshotKey := fmt.Sprintf("snapshot:%s:%s", username, input.ID[6:])
		
		snapshotData, err := pdk.GetVar(snapshotKey)
		if err != nil {
			output := MetadataOutput{Biography: "{\"error\": \"No data for this period yet.\"}"}
			pdk.OutputJSON(output)
			return 0
		}

		output := MetadataOutput{Biography: string(snapshotData)}
		pdk.OutputJSON(output)
		return 0
	}

	return 0
}

//go:wasmexport nd_scheduler_run
func ndSchedulerRun() int32 {
	config := getConfig()
	now := time.Now()

	if config.EnableWeekly && now.Weekday() == time.Monday {
		_, week := now.ISOWeek()
		period := fmt.Sprintf("%d-W%02d", now.Year(), week-1)
		generateSnapshot("admin", period)
	}

	if config.EnableMonthly && now.Day() == 1 {
		lastMonth := now.AddDate(0, -1, 0).Format("2006-01")
		generateSnapshot("admin", lastMonth)
	}

	if config.EnableYearly && now.Month() == time.January && now.Day() == 1 {
		lastYear := fmt.Sprintf("%d", now.Year()-1)
		generateSnapshot("admin", lastYear)
	}
	
	return 0
}

//go:wasmexport nd_scrobbler_scrobble
func ndScrobble() int32 {
	var input ScrobbleInput
	if err := pdk.InputJSON(&input); err != nil {
		pdk.SetError(err)
		return 1
	}

	entry := PlayLogEntry{
		Timestamp: input.Timestamp,
		TrackID:   input.Track.ID,
		TrackName: input.Track.Title, // Capturing title for reports
		Artist:    input.Track.Artist,
		Duration:  input.Track.Duration,
		Genre:     input.Track.Genre,
		Source:    input.Source,
	}

	entryJSON, _ := json.Marshal(entry)
	key := fmt.Sprintf("logs:%s:%d", input.User.Username, time.Now().UnixNano())
	
	err := pdk.SetVar(key, entryJSON)
	if err != nil {
		pdk.Log(pdk.LogError, "Failed to save play log: " + err.Error())
		return 1
	}

	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse logged: %s by %s (%s)", input.Track.Title, input.Track.Artist, input.Source))
	
	return 0
}

func main() {}
