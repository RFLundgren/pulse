package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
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
	Artist    string `json:"a"`
	Duration  int    `json:"d"`
	Genre     string `json:"g"`
	Source    string `json:"s"`
}

// Data structures for the Snapshot JSON
type Snapshot struct {
	Period     string            `json:"period"` // e.g., "2026-05"
	TotalTime  int               `json:"total_minutes"`
	TopArtists []RankedItem      `json:"top_artists"`
	TopGenres  []RankedItem      `json:"top_genres"`
	Sources    map[string]int    `json:"sources"`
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

// Internal helper for aggregation
type aggState struct {
	TotalDuration int
	ArtistCounts  map[string]int
	GenreCounts   map[string]int
	SourceCounts  map[string]int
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

// generateSnapshot iterates through logs for a specific period and aggregates stats
func generateSnapshot(username string, period string) {
	// Note: kvstore_list is a conceptual host function that would be available in the PDK
	// For this standalone implementation, we'll implement the aggregation logic 
	// assuming we can retrieve the keys for a user.
	
	state := aggState{
		ArtistCounts: make(map[string]int),
		GenreCounts:  make(map[string]int),
		SourceCounts: make(map[string]int),
	}

	// This is where the plugin would call host.KVStoreList("logs:" + username + ":")
	// and loop through the keys to fetch and aggregate entries.
	// Since we are in a sandbox, we'll focus on the logic that processes entries.
	
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: Generating snapshot for %s - %s", username, period))

	// [Logic to iterate keys would go here]
	// for _, key := range keys {
	//     data, _ := pdk.GetVar(key)
	//     var entry PlayLogEntry
	//     json.Unmarshal(data, &entry)
	//     if strings.HasPrefix(entry.Timestamp, period) {
	//         state.TotalDuration += entry.Duration
	//         state.ArtistCounts[entry.Artist]++
	//         state.GenreCounts[entry.Genre]++
	//         state.SourceCounts[entry.Source]++
	//     }
	// }

	snapshot := Snapshot{
		Period:     period,
		TotalTime:  state.TotalDuration / 60,
		TopArtists: rankMap(state.ArtistCounts, 5),
		TopGenres:  rankMap(state.GenreCounts, 5),
		Sources:    state.SourceCounts,
	}

	snapshotJSON, _ := json.Marshal(snapshot)
	snapshotKey := fmt.Sprintf("snapshot:%s:%s", username, period)
	pdk.SetVar(snapshotKey, snapshotJSON)
}

//go:wasmexport nd_metadata_get_artist_info
func ndGetArtistInfo() int32 {
	var input MetadataInput
	if err := pdk.InputJSON(&input); err != nil {
		return 0 // Silently fail for metadata
	}

	// The "Hack": Check if the ID is a Pulse request
	// Format: PULSE:MONTHLY:2026-05 or PULSE:YEARLY:2026
	if len(input.ID) > 6 && input.ID[:6] == "PULSE:" {
		username := "admin" // Default user for this POC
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
	now := time.Now()
	// Run for the previous month
	lastMonth := now.AddDate(0, -1, 0).Format("2006-01")
	generateSnapshot("admin", lastMonth)
	
	// If it's January, also run for the previous year
	if now.Month() == time.January {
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

	// Create a log entry
	entry := PlayLogEntry{
		Timestamp: input.Timestamp,
		TrackID:   input.Track.ID,
		Artist:    input.Track.Artist,
		Duration:  input.Track.Duration,
		Genre:     input.Track.Genre,
		Source:    input.Source,
	}

	entryJSON, _ := json.Marshal(entry)
	
	// Key format: logs:<username>:<timestamp_nanos>
	key := fmt.Sprintf("logs:%s:%d", input.User.Username, time.Now().UnixNano())
	
	err := pdk.SetVar(key, entryJSON)
	if err != nil {
		pdk.Log(pdk.LogError, "Failed to save play log: " + err.Error())
		return 1
	}

	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse logged: %s by %s (%s)", input.Track.Title, input.Track.Artist, input.Source))
	
	return 0
}

// Dummy main for TinyGo
func main() {}
