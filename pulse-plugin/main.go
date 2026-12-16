//go:build wasip1

package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embedded IANA zones: the wasm sandbox has no system zoneinfo

	"github.com/navidrome/navidrome/plugins/pdk/go/host"
	"github.com/navidrome/navidrome/plugins/pdk/go/lifecycle"
	"github.com/navidrome/navidrome/plugins/pdk/go/pdk"
	"github.com/navidrome/navidrome/plugins/pdk/go/podcast_scrobbler"
	"github.com/navidrome/navidrome/plugins/pdk/go/scheduler"
	"github.com/navidrome/navidrome/plugins/pdk/go/scrobbler"
)

// Storage types

type PlayLogEntry struct {
	UnixTS    int64   `json:"ts"`
	TrackID   string  `json:"tid"`
	TrackName string  `json:"tn"`
	Artist    string  `json:"a"`
	ArtistID  string  `json:"aid,omitempty"`
	Album     string  `json:"al,omitempty"`
	Duration  float32 `json:"d"`
	Username  string  `json:"u,omitempty"`
}

type PodcastLogEntry struct {
	UnixTS       int64   `json:"ts"`
	EpisodeID    string  `json:"eid"`
	EpisodeTitle string  `json:"et"`
	ChannelID    string  `json:"cid"`
	ChannelTitle string  `json:"ct"`
	Duration     float32 `json:"d,omitempty"`
	Username     string  `json:"u,omitempty"`
	PlayerName   string  `json:"pn,omitempty"`
}

type EnhancedEventEntry struct {
	SchemaVersion int    `json:"schema_version"`
	EventID       string `json:"event_id"`
	Timestamp     string `json:"timestamp"`
	Username      string `json:"username"`
	TrackID       string `json:"track_id"`
	Source        string `json:"source"`
	Origin        string `json:"origin"`
	PlaybackMode  string `json:"playback_mode"`
}

// Snapshot types

type GroupedRankedItems struct {
	Group string       `json:"group"`
	Items []RankedItem `json:"items,omitempty"`
}

type RankedItem struct {
	Name     string `json:"name"`
	Count    int    `json:"count"`
	ImageURL string `json:"image_url,omitempty"`
}

type RankedTrack struct {
	TrackName string `json:"track_name"`
	Artist    string `json:"artist"`
	Count     int    `json:"count"`
}

type ObsessionStat struct {
	TrackName string `json:"track_name"`
	Artist    string `json:"artist"`
	PlayCount int    `json:"play_count"`
	Date      string `json:"date,omitempty"`
}

type Persona struct {
	DiscoveryScore int    `json:"discovery_score"`
	Style          string `json:"style,omitempty"`
}

type PodcastEpisodeDetail struct {
	Title   string `json:"title"`
	Channel string `json:"channel,omitempty"`
	Date    string `json:"date"`
}

type SourceOriginItem struct {
	Source string `json:"source"`
	Origin string `json:"origin"`
	Count  int    `json:"count"`
}

type ListeningSession struct {
	StartTS   int64
	EndTS     int64
	PlayCount int
}

type Snapshot struct {
	Period                  string                 `json:"period"`
	TotalMins               int                    `json:"total_minutes"`
	TotalPlays              int                    `json:"total_plays"`
	UniqueArtists           int                    `json:"unique_artists"`
	UniqueTracks            int                    `json:"unique_tracks"`
	UniqueAlbums            int                    `json:"unique_albums,omitempty"`
	DailyAvgMins            int                    `json:"daily_avg_minutes"`
	PeakDay                 string                 `json:"peak_day,omitempty"`
	TimeOfDay               string                 `json:"time_of_day,omitempty"`
	ListeningStreak         int                    `json:"listening_streak,omitempty"`
	WeekdayWeekendBreakdown []RankedItem           `json:"weekday_weekend_breakdown,omitempty"`
	DaypartBreakdown        []RankedItem           `json:"daypart_breakdown,omitempty"`
	HourlyBreakdown         []RankedItem           `json:"hourly_breakdown,omitempty"`
	VarietyScore            int                    `json:"variety_score,omitempty"`
	RepeatRatio             int                    `json:"repeat_ratio,omitempty"`
	ArtistConcentration     int                    `json:"artist_concentration,omitempty"`
	AlbumConcentration      int                    `json:"album_concentration,omitempty"`
	GenreConcentration      int                    `json:"genre_concentration,omitempty"`
	LibraryRecencyBreakdown []RankedItem           `json:"library_recency_breakdown,omitempty"`
	RecentAdditionsRatio    int                    `json:"recent_additions_ratio,omitempty"`
	SessionCount            int                    `json:"session_count,omitempty"`
	AvgSessionMins          int                    `json:"avg_session_mins,omitempty"`
	LongestSessionMins      int                    `json:"longest_session_mins,omitempty"`
	LongestSessionDay       string                 `json:"longest_session_day,omitempty"`
	LongestSessionPart      string                 `json:"longest_session_part,omitempty"`
	DaysListened            int                    `json:"days_listened,omitempty"`
	TotalDays               int                    `json:"total_days,omitempty"`
	SourceBreakdown         []RankedItem           `json:"source_breakdown,omitempty"`
	OriginBreakdown         []RankedItem           `json:"origin_breakdown,omitempty"`
	PlaybackModeBreakdown   []RankedItem           `json:"playback_mode_breakdown,omitempty"`
	TopSource               string                 `json:"top_source,omitempty"`
	TopOrigin               string                 `json:"top_origin,omitempty"`
	TopPlaybackMode         string                 `json:"top_playback_mode,omitempty"`
	SourceOriginMatrix      []SourceOriginItem     `json:"source_origin_matrix,omitempty"`
	SourceByContentType     []GroupedRankedItems   `json:"source_by_content_type,omitempty"`
	Summary                 string                 `json:"summary"`
	TopArtists              []RankedItem           `json:"top_artists"`
	TopTracks               []RankedTrack          `json:"top_tracks,omitempty"`
	TopAlbums               []RankedItem           `json:"top_albums,omitempty"`
	TopGenres               []RankedItem           `json:"top_genres,omitempty"`
	MoodBreakdown           []RankedItem           `json:"mood_breakdown,omitempty"`
	Obsession               *ObsessionStat         `json:"obsession,omitempty"`
	Persona                 *Persona               `json:"persona,omitempty"`
	PodcastEpisodes         int                    `json:"podcast_episodes,omitempty"`
	PodcastMins             int                    `json:"podcast_mins,omitempty"`
	TopPodcastChannels      []RankedItem           `json:"top_podcast_channels,omitempty"`
	AITagBreakdown          []RankedItem           `json:"ai_tag_breakdown,omitempty"`
	MyTagBreakdown          []RankedItem           `json:"my_tag_breakdown,omitempty"`
	PodcastByDaypart        []RankedItem           `json:"podcast_by_daypart,omitempty"`
	PodcastByPlayer         []RankedItem           `json:"podcast_by_player,omitempty"`
	PodcastEpisodeDetails   []PodcastEpisodeDetail `json:"podcast_episode_details,omitempty"`
	MoodByDaypart           []GroupedRankedItems   `json:"mood_by_daypart,omitempty"`
	AITagByDaypart          []GroupedRankedItems   `json:"ai_tag_by_daypart,omitempty"`
	MyTagByDaypart          []GroupedRankedItems   `json:"my_tag_by_daypart,omitempty"`
}

type PulsePayload struct {
	Weekly  map[string]Snapshot `json:"weekly,omitempty"`
	Monthly map[string]Snapshot `json:"monthly,omitempty"`
	Yearly  map[string]Snapshot `json:"yearly,omitempty"`
}

var (
	validEnhancedSources = map[string]bool{
		"android_phone":   true,
		"android_tablet":  true,
		"android_auto":    true,
		"android_tv":      true,
		"windows_desktop": true,
		"unknown":         true,
	}
	validEnhancedOrigins = map[string]bool{
		"album":     true,
		"artist":    true,
		"playlist":  true,
		"smart_mix": true,
		"queue":     true,
		"search":    true,
		"radio":     true,
		"library":   true,
		"folder":    true,
		"downloads": true,
		"unknown":   true,
	}
	validEnhancedPlaybackModes = map[string]bool{
		"streamed":   true,
		"downloaded": true,
		"unknown":    true,
	}
)

// KV helpers

func kvGet(key string) ([]byte, bool) {
	data, ok, _ := host.KVStoreGet(key)
	return data, ok
}

func kvSet(key string, data []byte) {
	host.KVStoreSet(key, data) //nolint
}

func normalizeEnhancedValue(raw string, valid map[string]bool) string {
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "" {
		return "unknown"
	}
	if valid[value] {
		return value
	}
	return "unknown"
}

func normalizeEnhancedEvent(e EnhancedEventEntry) (EnhancedEventEntry, bool) {
	if e.SchemaVersion != 1 {
		return EnhancedEventEntry{}, false
	}
	if strings.TrimSpace(e.EventID) == "" || strings.TrimSpace(e.Timestamp) == "" || strings.TrimSpace(e.Username) == "" || strings.TrimSpace(e.TrackID) == "" {
		return EnhancedEventEntry{}, false
	}
	ts, ok := parseSubsonicTimestamp(e.Timestamp)
	if !ok {
		return EnhancedEventEntry{}, false
	}
	e.EventID = strings.TrimSpace(e.EventID)
	e.Timestamp = ts.UTC().Format(time.RFC3339)
	e.Username = strings.TrimSpace(e.Username)
	e.TrackID = strings.TrimSpace(e.TrackID)
	e.Source = normalizeEnhancedValue(e.Source, validEnhancedSources)
	e.Origin = normalizeEnhancedValue(e.Origin, validEnhancedOrigins)
	e.PlaybackMode = normalizeEnhancedValue(e.PlaybackMode, validEnhancedPlaybackModes)
	return e, true
}

// Play log storage

func logKeyPrefix(username string) string {
	return "pulse:log:" + username + ":"
}

func enhancedKeyPrefix(username string) string {
	return "pulse:enhanced:" + username + ":"
}

func writePlayLog(username string, entry PlayLogEntry) {
	key := logKeyPrefix(username) + time.Unix(entry.UnixTS, 0).UTC().Format(time.RFC3339)
	data, _ := json.Marshal(entry)
	kvSet(key, data)
}

func writeEnhancedEvent(username string, entry EnhancedEventEntry) {
	key := enhancedKeyPrefix(username) + entry.EventID
	data, _ := json.Marshal(entry)
	kvSet(key, data)
}

func podcastKeyPrefix(username string) string {
	return "pulse:podcast:" + username + ":"
}

func writePodcastLog(username string, entry PodcastLogEntry) {
	key := podcastKeyPrefix(username) + time.Unix(entry.UnixTS, 0).UTC().Format(time.RFC3339) + ":" + entry.EpisodeID
	data, _ := json.Marshal(entry)
	kvSet(key, data)
}

// kvListByMonths batches KVStoreList calls by calendar month to work around
// per-call size limits in the plugin SDK. Keys must use a RFC3339 timestamp
// suffix (format "2006-01-...") immediately after the prefix.
func kvListByMonths(prefix string, since, until time.Time) []string {
	var all []string
	for t := time.Date(since.Year(), since.Month(), 1, 0, 0, 0, 0, time.UTC); !t.After(until); t = t.AddDate(0, 1, 0) {
		keys, err := host.KVStoreList(prefix + t.Format("2006-01"))
		if err != nil {
			continue
		}
		all = append(all, keys...)
	}
	return all
}

// kvGetManyBatched fetches KV values in chunks to work around per-call size limits.
func kvGetManyBatched(keys []string) (map[string][]byte, error) {
	const chunkSize = 100
	result := make(map[string][]byte, len(keys))
	for i := 0; i < len(keys); i += chunkSize {
		end := i + chunkSize
		if end > len(keys) {
			end = len(keys)
		}
		vals, err := host.KVStoreGetMany(keys[i:end])
		if err != nil {
			return nil, err
		}
		for k, v := range vals {
			result[k] = v
		}
	}
	return result, nil
}

func loadPodcastLogs(username string, since time.Time) []PodcastLogEntry {
	prefix := podcastKeyPrefix(username)
	now := time.Now().UTC()
	keys := kvListByMonths(prefix, since.UTC(), now)
	if len(keys) == 0 {
		return nil
	}
	sinceStr := since.UTC().Format(time.RFC3339)
	var filtered []string
	for _, k := range keys {
		suffix := strings.TrimPrefix(k, prefix)
		if len(suffix) >= len(sinceStr) && suffix[:len(sinceStr)] >= sinceStr {
			filtered = append(filtered, k)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	valMap, err := kvGetManyBatched(filtered)
	if err != nil {
		return nil
	}
	var entries []PodcastLogEntry
	for _, data := range valMap {
		var e PodcastLogEntry
		if json.Unmarshal(data, &e) == nil {
			entries = append(entries, e)
		}
	}
	return entries
}

func loadPlayLogs(username string, since time.Time) []PlayLogEntry {
	prefix := logKeyPrefix(username)
	now := time.Now().UTC()
	keys := kvListByMonths(prefix, since.UTC(), now)
	if len(keys) == 0 {
		return nil
	}
	sinceStr := since.UTC().Format(time.RFC3339)
	var filtered []string
	for _, k := range keys {
		if strings.TrimPrefix(k, prefix) >= sinceStr {
			filtered = append(filtered, k)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	valMap, err := kvGetManyBatched(filtered)
	if err != nil {
		return nil
	}
	var entries []PlayLogEntry
	for _, data := range valMap {
		var e PlayLogEntry
		if json.Unmarshal(data, &e) == nil {
			entries = append(entries, e)
		}
	}
	return entries
}

func loadEnhancedEvents(username string, since time.Time) []EnhancedEventEntry {
	prefix := enhancedKeyPrefix(username)
	keys, err := host.KVStoreList(prefix)
	if err != nil || len(keys) == 0 {
		return nil
	}
	valMap, err := kvGetManyBatched(keys)
	if err != nil {
		return nil
	}
	sinceUTC := since.UTC()
	seenEventIDs := map[string]bool{}
	var entries []EnhancedEventEntry
	for _, data := range valMap {
		var e EnhancedEventEntry
		if json.Unmarshal(data, &e) != nil {
			continue
		}
		normalized, ok := normalizeEnhancedEvent(e)
		if !ok {
			continue
		}
		if seenEventIDs[normalized.EventID] {
			continue
		}
		ts, ok := parseSubsonicTimestamp(normalized.Timestamp)
		if !ok || ts.Before(sinceUTC) {
			continue
		}
		seenEventIDs[normalized.EventID] = true
		entries = append(entries, normalized)
	}
	return entries
}

func filterByPeriod(entries []PlayLogEntry, start, end time.Time) []PlayLogEntry {
	s, e := start.Unix(), end.Unix()
	var out []PlayLogEntry
	for _, en := range entries {
		if en.UnixTS >= s && en.UnixTS < e {
			out = append(out, en)
		}
	}
	return out
}

func filterPodcastByPeriod(entries []PodcastLogEntry, start, end time.Time) []PodcastLogEntry {
	s, e := start.Unix(), end.Unix()
	var out []PodcastLogEntry
	for _, en := range entries {
		if en.UnixTS >= s && en.UnixTS < e {
			out = append(out, en)
		}
	}
	return out
}

func filterEnhancedByPeriod(entries []EnhancedEventEntry, start, end time.Time) []EnhancedEventEntry {
	var out []EnhancedEventEntry
	for _, en := range entries {
		ts, ok := parseSubsonicTimestamp(en.Timestamp)
		if !ok {
			continue
		}
		if !ts.Before(start) && ts.Before(end) {
			out = append(out, en)
		}
	}
	return out
}

// Snapshot generation

func daysInPeriod(periodKey string) int {
	if strings.Contains(periodKey, "W") {
		return 7
	}
	if t, err := time.Parse("2006-01", periodKey); err == nil {
		return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	}
	if t, err := time.Parse("2006", periodKey); err == nil {
		nextYear := time.Date(t.Year()+1, 1, 1, 0, 0, 0, 0, time.UTC)
		return int(nextYear.Sub(t).Hours() / 24)
	}
	return 30
}

func recentWindowDays(periodKey string) int {
	if strings.Contains(periodKey, "W") {
		return 30
	}
	if _, err := time.Parse("2006-01", periodKey); err == nil {
		return 90
	}
	if _, err := time.Parse("2006", periodKey); err == nil {
		return 365
	}
	return 90
}

func periodEnd(periodKey string) time.Time {
	if strings.Contains(periodKey, "W") {
		var year, week int
		if _, err := fmt.Sscanf(periodKey, "%d-W%d", &year, &week); err == nil {
			jan4 := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)
			start := weekStart(jan4).AddDate(0, 0, (week-1)*7)
			return start.AddDate(0, 0, 7)
		}
	}
	if t, err := time.Parse("2006-01", periodKey); err == nil {
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, 0)
	}
	if t, err := time.Parse("2006", periodKey); err == nil {
		return time.Date(t.Year()+1, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Now().UTC()
}

func parseSubsonicTimestamp(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed.UTC(), true
		}
	}
	return time.Time{}, false
}

func listeningStreak(entries []PlayLogEntry, loc *time.Location) int {
	if len(entries) == 0 {
		return 0
	}
	daySet := map[string]bool{}
	for _, e := range entries {
		daySet[time.Unix(e.UnixTS, 0).In(loc).Format("2006-01-02")] = true
	}
	var days []string
	for d := range daySet {
		days = append(days, d)
	}
	sort.Strings(days)

	maxStreak, cur := 1, 1
	for i := 1; i < len(days); i++ {
		prev, _ := time.Parse("2006-01-02", days[i-1])
		curr, _ := time.Parse("2006-01-02", days[i])
		if curr.Sub(prev) == 24*time.Hour {
			cur++
			if cur > maxStreak {
				maxStreak = cur
			}
		} else {
			cur = 1
		}
	}
	return maxStreak
}

// localLocation resolves the time zone used to bucket plays into dayparts,
// weekdays and weekly/monthly/yearly periods. Preference order: the IANA
// "timezone" config (follows daylight saving), then the fixed
// "utc_offset_hours" config, then UTC.
func localLocation() *time.Location {
	if name, ok := pdk.GetConfig("timezone"); ok && strings.TrimSpace(name) != "" {
		name = strings.TrimSpace(name)
		if loc, err := time.LoadLocation(name); err == nil {
			return loc
		}
		pdk.Log(pdk.LogWarn, fmt.Sprintf("Pulse: unknown timezone %q, falling back to utc_offset_hours", name))
	}
	v, ok := pdk.GetConfig("utc_offset_hours")
	if !ok || strings.TrimSpace(v) == "" {
		return time.UTC
	}
	hours, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil {
		return time.UTC
	}
	return time.FixedZone("Local", int(hours*3600))
}

func detectSessions(entries []PlayLogEntry) []ListeningSession {
	if len(entries) == 0 {
		return nil
	}
	sorted := make([]PlayLogEntry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].UnixTS < sorted[j].UnixTS })

	const gapThreshold = int64(30 * 60) // 30-minute gap = new session

	sessionStart := sorted[0].UnixTS
	sessionEnd := sorted[0].UnixTS + int64(sorted[0].Duration)
	sessionPlays := 1
	var sessions []ListeningSession

	for i := 1; i < len(sorted); i++ {
		e := sorted[i]
		gap := e.UnixTS - sessionEnd
		if gap <= gapThreshold {
			newEnd := e.UnixTS + int64(e.Duration)
			if newEnd > sessionEnd {
				sessionEnd = newEnd
			}
			sessionPlays++
		} else {
			sessions = append(sessions, ListeningSession{StartTS: sessionStart, EndTS: sessionEnd, PlayCount: sessionPlays})
			sessionStart = e.UnixTS
			sessionEnd = e.UnixTS + int64(e.Duration)
			sessionPlays = 1
		}
	}
	sessions = append(sessions, ListeningSession{StartTS: sessionStart, EndTS: sessionEnd, PlayCount: sessionPlays})
	return sessions
}

func generateSnapshot(entries []PlayLogEntry, enhanced []EnhancedEventEntry, podcasts []PodcastLogEntry, periodKey string, trackGenres map[string]string, trackCreated map[string]time.Time, moodTrackSets map[string]map[string]bool, aiTagTrackSets map[string]map[string]bool, myTagTrackSets map[string]map[string]bool, loc *time.Location) Snapshot {
	if len(entries) == 0 && len(podcasts) == 0 {
		return Snapshot{Period: periodKey, Summary: "No listening data for this period."}
	}
	if len(entries) == 0 {
		snap := Snapshot{Period: periodKey, Summary: "No music this period."}
		applyPodcastStats(&snap, podcasts, loc)
		return snap
	}

	artistCount := map[string]int{}
	albumCount := map[string]int{}
	genreCount := map[string]int{}
	moodCount := map[string]int{}
	aiTagCount := map[string]int{}
	myTagCount := map[string]int{}
	moodByDaypart := map[int]map[string]int{}
	aiTagByDaypart := map[int]map[string]int{}
	myTagByDaypart := map[int]map[string]int{}
	sourceCount := map[string]int{}
	originCount := map[string]int{}
	playbackModeCount := map[string]int{}
	sourceOriginCount := map[string]int{}
	type tk struct{ name, artist string }
	trackCount := map[tk]int{}
	totalSecs := float64(0)
	recentlyAddedCount := 0
	longOwnedCount := 0
	cutoff := periodEnd(periodKey).AddDate(0, 0, -recentWindowDays(periodKey))

	dayOfWeekCount := [7]int{} // 0=Sunday ... 6=Saturday
	timeOfDayCount := [4]int{} // 0=Morning 1=Afternoon 2=Evening 3=Night
	hourlyCount := [24]int{}
	weekdayCount := 0
	weekendCount := 0

	for _, e := range entries {
		if e.Artist != "" {
			artistCount[e.Artist]++
		}
		if e.TrackName != "" {
			trackCount[tk{e.TrackName, e.Artist}]++
		}
		if e.Album != "" {
			albumCount[e.Album]++
		}
		if genre := trackGenres[e.TrackID]; genre != "" {
			genreCount[genre]++
		}
		for mood, trackSet := range moodTrackSets {
			if trackSet[e.TrackID] {
				moodCount[mood]++
			}
		}
		for tag, trackSet := range aiTagTrackSets {
			if trackSet[e.TrackID] {
				aiTagCount[tag]++
			}
		}
		for tag, trackSet := range myTagTrackSets {
			if trackSet[e.TrackID] {
				myTagCount[tag]++
			}
		}
		t := time.Unix(e.UnixTS, 0).In(loc)
		h := t.Hour()
		dp := hourToDaypart(h)
		for mood, trackSet := range moodTrackSets {
			if trackSet[e.TrackID] {
				if moodByDaypart[dp] == nil {
					moodByDaypart[dp] = map[string]int{}
				}
				moodByDaypart[dp][mood]++
			}
		}
		for tag, trackSet := range aiTagTrackSets {
			if trackSet[e.TrackID] {
				if aiTagByDaypart[dp] == nil {
					aiTagByDaypart[dp] = map[string]int{}
				}
				aiTagByDaypart[dp][tag]++
			}
		}
		for tag, trackSet := range myTagTrackSets {
			if trackSet[e.TrackID] {
				if myTagByDaypart[dp] == nil {
					myTagByDaypart[dp] = map[string]int{}
				}
				myTagByDaypart[dp][tag]++
			}
		}
		totalSecs += float64(e.Duration)
		if createdAt, ok := trackCreated[e.TrackID]; ok && !createdAt.IsZero() {
			if !createdAt.Before(cutoff) {
				recentlyAddedCount++
			} else {
				longOwnedCount++
			}
		}

		dayOfWeekCount[t.Weekday()]++
		if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
			weekendCount++
		} else {
			weekdayCount++
		}
		if h >= 0 && h < len(hourlyCount) {
			hourlyCount[h]++
		}
		timeOfDayCount[dp]++
	}

	topNItems := func(m map[string]int, n int) []RankedItem {
		type kv struct {
			k string
			v int
		}
		var pairs []kv
		for k, v := range m {
			pairs = append(pairs, kv{k, v})
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].v > pairs[j].v })
		var out []RankedItem
		for i, p := range pairs {
			if i >= n {
				break
			}
			out = append(out, RankedItem{Name: p.k, Count: p.v})
		}
		return out
	}
	topNSourceOrigin := func(m map[string]int, n int) []SourceOriginItem {
		type kv struct {
			k string
			v int
		}
		var pairs []kv
		for k, v := range m {
			pairs = append(pairs, kv{k, v})
		}
		sort.Slice(pairs, func(i, j int) bool {
			// A pair with an unknown source or origin says less than a recorded one, so it ranks
			// below every fully recorded pair whatever its count.
			ui, uj := pairHasUnknown(pairs[i].k), pairHasUnknown(pairs[j].k)
			if ui != uj {
				return uj
			}
			if pairs[i].v != pairs[j].v {
				return pairs[i].v > pairs[j].v
			}
			return pairs[i].k < pairs[j].k
		})
		var out []SourceOriginItem
		for i, p := range pairs {
			if i >= n {
				break
			}
			parts := strings.SplitN(p.k, "|", 2)
			if len(parts) != 2 {
				continue
			}
			out = append(out, SourceOriginItem{Source: parts[0], Origin: parts[1], Count: p.v})
		}
		return out
	}

	shareOf := func(topCount, total int) int {
		if topCount <= 0 || total <= 0 {
			return 0
		}
		return topCount * 100 / total
	}

	type tkv struct {
		k tk
		v int
	}
	var trackPairs []tkv
	for k, v := range trackCount {
		trackPairs = append(trackPairs, tkv{k, v})
	}
	sort.Slice(trackPairs, func(i, j int) bool { return trackPairs[i].v > trackPairs[j].v })
	var topTracks []RankedTrack
	for i, p := range trackPairs {
		if i >= 5 {
			break
		}
		topTracks = append(topTracks, RankedTrack{TrackName: p.k.name, Artist: p.k.artist, Count: p.v})
	}

	var best tk
	var bestCount int
	if len(trackPairs) > 0 && trackPairs[0].v >= 3 {
		best = trackPairs[0].k
		bestCount = trackPairs[0].v
	}

	peakDay := ""
	peakDayCount := 0
	dayNames := [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	for i, c := range dayOfWeekCount {
		if c > peakDayCount {
			peakDayCount = c
			peakDay = dayNames[i]
		}
	}

	timeLabels := [4]string{"Morning", "Afternoon", "Evening", "Night"}
	timeOfDay := ""
	timeOfDayMax := 0
	for i, c := range timeOfDayCount {
		if c > timeOfDayMax {
			timeOfDayMax = c
			timeOfDay = timeLabels[i]
		}
	}

	weekdayWeekend := []RankedItem{}
	if weekdayCount > 0 {
		weekdayWeekend = append(weekdayWeekend, RankedItem{Name: "Weekday", Count: weekdayCount})
	}
	if weekendCount > 0 {
		weekdayWeekend = append(weekdayWeekend, RankedItem{Name: "Weekend", Count: weekendCount})
	}

	daypartBreakdown := []RankedItem{}
	for i, c := range timeOfDayCount {
		if c > 0 {
			daypartBreakdown = append(daypartBreakdown, RankedItem{Name: timeLabels[i], Count: c})
		}
	}

	hourlyBreakdown := []RankedItem{}
	for hour, c := range hourlyCount {
		if c > 0 {
			hourlyBreakdown = append(hourlyBreakdown, RankedItem{Name: fmt.Sprintf("%02d:00", hour), Count: c})
		}
	}

	libraryRecencyBreakdown := []RankedItem{}
	if recentlyAddedCount > 0 {
		libraryRecencyBreakdown = append(libraryRecencyBreakdown, RankedItem{Name: "Recent additions", Count: recentlyAddedCount})
	}
	if longOwnedCount > 0 {
		libraryRecencyBreakdown = append(libraryRecencyBreakdown, RankedItem{Name: "Long-owned", Count: longOwnedCount})
	}
	recentAdditionsRatio := 0
	totalKnownLibraryAge := recentlyAddedCount + longOwnedCount
	if totalKnownLibraryAge > 0 {
		recentAdditionsRatio = recentlyAddedCount * 100 / totalKnownLibraryAge
	}

	// Session detection
	sessions := detectSessions(entries)
	sessionCount := len(sessions)
	avgSessionMins := 0
	longestSessionMins := 0
	longestSessionDay := ""
	longestSessionPart := ""
	if sessionCount > 0 {
		totalSessionSecs := int64(0)
		for _, s := range sessions {
			dur := s.EndTS - s.StartTS
			if dur < 0 {
				dur = 0
			}
			totalSessionSecs += dur
			durMins := int(dur / 60)
			if durMins > longestSessionMins {
				longestSessionMins = durMins
				t := time.Unix(s.StartTS, 0).In(loc)
				longestSessionDay = dayNames[t.Weekday()]
				h := t.Hour()
				switch {
				case h >= 5 && h < 12:
					longestSessionPart = "morning"
				case h >= 12 && h < 17:
					longestSessionPart = "afternoon"
				case h >= 17 && h < 22:
					longestSessionPart = "evening"
				default:
					longestSessionPart = "night"
				}
			}
		}
		if sessionCount > 0 {
			avgSessionMins = int(totalSessionSecs/60) / sessionCount
		}
	}

	// Build day set for daysListened (reuse same logic as listeningStreak)
	daySet := map[string]bool{}
	for _, e := range entries {
		daySet[time.Unix(e.UnixTS, 0).In(loc).Format("2006-01-02")] = true
	}
	daysListened := len(daySet)
	totalDays := daysInPeriod(periodKey)
	for _, e := range enhanced {
		source := strings.TrimSpace(e.Source)
		if source == "" {
			source = "unknown"
		}
		origin := strings.TrimSpace(e.Origin)
		if origin == "" {
			origin = "unknown"
		}
		playbackMode := strings.TrimSpace(e.PlaybackMode)
		if playbackMode == "" {
			playbackMode = "unknown"
		}
		sourceCount[source]++
		originCount[origin]++
		playbackModeCount[playbackMode]++
		sourceOriginCount[source+"|"+origin]++
	}

	totalMins := int(totalSecs / 60)
	periodDays := daysInPeriod(periodKey)
	dailyAvg := totalMins / periodDays
	if dailyAvg == 0 && totalMins > 0 {
		dailyAvg = 1
	}

	topArtistCount := 0
	for _, count := range artistCount {
		if count > topArtistCount {
			topArtistCount = count
		}
	}
	topAlbumCount := 0
	for _, count := range albumCount {
		if count > topAlbumCount {
			topAlbumCount = count
		}
	}
	topGenreCount := 0
	genreTotal := 0
	for _, count := range genreCount {
		genreTotal += count
		if count > topGenreCount {
			topGenreCount = count
		}
	}

	repeatRatio := 0
	repeatedPlays := len(entries) - len(trackCount)
	if repeatedPlays > 0 {
		repeatRatio = repeatedPlays * 100 / len(entries)
	}
	artistConcentration := shareOf(topArtistCount, len(entries))
	albumConcentration := shareOf(topAlbumCount, len(entries))
	genreConcentration := shareOf(topGenreCount, genreTotal)
	weightedConcentration := float64(repeatRatio)*0.4 + float64(artistConcentration)*0.3 + float64(albumConcentration)*0.2 + float64(genreConcentration)*0.1
	varietyScore := 100 - int(weightedConcentration+0.5)
	if varietyScore < 0 {
		varietyScore = 0
	}
	if varietyScore > 100 {
		varietyScore = 100
	}

	snap := Snapshot{
		Period:                  periodKey,
		TotalMins:               totalMins,
		TotalPlays:              len(entries),
		UniqueArtists:           len(artistCount),
		UniqueTracks:            len(trackCount),
		UniqueAlbums:            len(albumCount),
		DailyAvgMins:            dailyAvg,
		PeakDay:                 peakDay,
		TimeOfDay:               timeOfDay,
		ListeningStreak:         listeningStreak(entries, loc),
		WeekdayWeekendBreakdown: weekdayWeekend,
		DaypartBreakdown:        daypartBreakdown,
		HourlyBreakdown:         hourlyBreakdown,
		VarietyScore:            varietyScore,
		RepeatRatio:             repeatRatio,
		ArtistConcentration:     artistConcentration,
		AlbumConcentration:      albumConcentration,
		GenreConcentration:      genreConcentration,
		LibraryRecencyBreakdown: libraryRecencyBreakdown,
		RecentAdditionsRatio:    recentAdditionsRatio,
		SessionCount:            sessionCount,
		AvgSessionMins:          avgSessionMins,
		LongestSessionMins:      longestSessionMins,
		LongestSessionDay:       longestSessionDay,
		LongestSessionPart:      longestSessionPart,
		DaysListened:            daysListened,
		TotalDays:               totalDays,
		SourceBreakdown:         topNAttribution(sourceCount, 8),
		OriginBreakdown:         topNAttribution(originCount, 8),
		PlaybackModeBreakdown:   topNAttribution(playbackModeCount, 4),
		SourceOriginMatrix:      topNSourceOrigin(sourceOriginCount, 8),
		SourceByContentType:     sourceByContent("music", topNAttribution(sourceCount, 8)),
		TopArtists:              topNItems(artistCount, 5),
		TopTracks:               topTracks,
		TopAlbums:               topNItems(albumCount, 5),
		TopGenres:               topNItems(genreCount, 5),
		MoodBreakdown:           topNItems(moodCount, 9),
		AITagBreakdown:          topNItems(aiTagCount, 15),
		MyTagBreakdown:          topNItems(myTagCount, 10),
		MoodByDaypart:           buildGroupedItems(moodByDaypart, 5),
		AITagByDaypart:          buildGroupedItems(aiTagByDaypart, 5),
		MyTagByDaypart:          buildGroupedItems(myTagByDaypart, 5),
	}
	if len(snap.SourceBreakdown) > 0 {
		snap.TopSource = snap.SourceBreakdown[0].Name
	}
	if len(snap.OriginBreakdown) > 0 {
		snap.TopOrigin = snap.OriginBreakdown[0].Name
	}
	if len(snap.PlaybackModeBreakdown) > 0 {
		snap.TopPlaybackMode = snap.PlaybackModeBreakdown[0].Name
	}
	snap.Persona = &Persona{DiscoveryScore: snap.VarietyScore}
	if len(snap.TopArtists) > 0 {
		snap.Persona.Style = snap.TopArtists[0].Name + " " + personaDescriptor(snap.VarietyScore)
	}

	summary := fmt.Sprintf("You listened to %d minutes of music.", snap.TotalMins)
	if snap.UniqueArtists > 0 {
		summary += fmt.Sprintf(" You played music from %d artists.", snap.UniqueArtists)
	}
	if len(snap.TopArtists) > 0 {
		summary += fmt.Sprintf(" Your top artist was %s.", snap.TopArtists[0].Name)
	}
	if bestCount >= 3 {
		snap.Obsession = &ObsessionStat{
			TrackName: best.name,
			Artist:    best.artist,
			PlayCount: bestCount,
		}
		summary += fmt.Sprintf(" You couldn't stop playing %s by %s.", best.name, best.artist)
	}
	if totalKnownLibraryAge > 0 {
		switch {
		case snap.RecentAdditionsRatio >= 60:
			summary += " Recent additions shaped much of this period."
		case snap.RecentAdditionsRatio <= 25:
			summary += " Long-owned library favourites did most of the work this time."
		default:
			summary += " Newer arrivals and long-held favourites stayed fairly balanced."
		}
	}
	switch {
	case snap.VarietyScore >= 70:
		summary += " It was a broad, exploratory listening period."
	case snap.VarietyScore <= 35:
		summary += " A tight rotation of favourites carried most of the period."
	default:
		summary += " You balanced familiar favourites with a decent spread of variety."
	}
	if snap.SessionCount > 1 {
		summary += fmt.Sprintf(" Across %d sessions, you averaged %d minutes per sit-down.", snap.SessionCount, snap.AvgSessionMins)
	} else if snap.SessionCount == 1 {
		summary += fmt.Sprintf(" Everything happened in a single %d-minute session.", snap.LongestSessionMins)
	}
	applyPodcastStats(&snap, podcasts, loc)
	snap.Summary = summary
	return snap
}

// personaDescriptor labels a listening style from variety score, using the
// same >=70/<=35 thresholds as the summary text so the two stay consistent.
func personaDescriptor(varietyScore int) string {
	switch {
	case varietyScore >= 70:
		return "Explorer"
	case varietyScore <= 35:
		return "Loyalist"
	default:
		return "Enthusiast"
	}
}

func applyPodcastStats(snap *Snapshot, podcasts []PodcastLogEntry, loc *time.Location) {
	if len(podcasts) == 0 {
		return
	}
	channelCount := map[string]int{}
	dpCount := map[int]int{}
	playerCount := map[string]int{}
	totalSecs := float32(0)
	latestByEpisode := map[string]PodcastLogEntry{}
	for _, p := range podcasts {
		if p.ChannelTitle != "" {
			channelCount[p.ChannelTitle]++
		} else if p.ChannelID != "" {
			channelCount[p.ChannelID]++
		}
		totalSecs += p.Duration
		dp := hourToDaypart(time.Unix(p.UnixTS, 0).In(loc).Hour())
		dpCount[dp]++
		if p.PlayerName != "" {
			playerCount[p.PlayerName]++
		}
		if existing, ok := latestByEpisode[p.EpisodeID]; !ok || p.UnixTS > existing.UnixTS {
			latestByEpisode[p.EpisodeID] = p
		}
	}
	type kv struct {
		k string
		v int
	}
	var pairs []kv
	for k, v := range channelCount {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].v > pairs[j].v })
	var topChannels []RankedItem
	for i, p := range pairs {
		if i >= 5 {
			break
		}
		topChannels = append(topChannels, RankedItem{Name: p.k, Count: p.v})
	}
	var podcastByDaypart []RankedItem
	for dp := 0; dp < 4; dp++ {
		if c := dpCount[dp]; c > 0 {
			podcastByDaypart = append(podcastByDaypart, RankedItem{Name: daypartNames[dp], Count: c})
		}
	}
	var podcastByPlayer []RankedItem
	if len(playerCount) > 0 {
		type kv struct {
			k string
			v int
		}
		var pp []kv
		for k, v := range playerCount {
			pp = append(pp, kv{k, v})
		}
		sort.Slice(pp, func(i, j int) bool { return pp[i].v > pp[j].v })
		for _, p := range pp {
			podcastByPlayer = append(podcastByPlayer, RankedItem{Name: p.k, Count: p.v})
		}
	}
	var episodeEntries []PodcastLogEntry
	for _, p := range latestByEpisode {
		episodeEntries = append(episodeEntries, p)
	}
	sort.Slice(episodeEntries, func(i, j int) bool { return episodeEntries[i].UnixTS > episodeEntries[j].UnixTS })
	const maxEpisodeDetails = 25
	var episodeDetails []PodcastEpisodeDetail
	for i, p := range episodeEntries {
		if i >= maxEpisodeDetails {
			break
		}
		channel := p.ChannelTitle
		if channel == "" {
			channel = p.ChannelID
		}
		episodeDetails = append(episodeDetails, PodcastEpisodeDetail{
			Title:   p.EpisodeTitle,
			Channel: channel,
			Date:    time.Unix(p.UnixTS, 0).In(loc).Format("2006-01-02"),
		})
	}

	snap.PodcastEpisodes = len(latestByEpisode)
	snap.PodcastMins = int(totalSecs / 60)
	snap.TopPodcastChannels = topChannels
	snap.PodcastByDaypart = podcastByDaypart
	snap.PodcastByPlayer = podcastByPlayer
	snap.PodcastEpisodeDetails = episodeDetails
	// A podcast play only reports the player that streamed it, so that is the
	// "source" shown for podcasts in Source By Content.
	snap.SourceByContentType = append(snap.SourceByContentType, sourceByContent("podcast", podcastByPlayer)...)
}

// sourceByContent wraps one content type's ranked sources as a snapshot group.
// It returns nil when there is nothing to show so the group is left out.
func sourceByContent(contentType string, sources []RankedItem) []GroupedRankedItems {
	if len(sources) == 0 {
		return nil
	}
	return []GroupedRankedItems{{Group: contentType, Items: sources}}
}

const (
	pulsePlaylistName  = "Pulse-Data"
	playlistIDCacheKey = "pulse:playlist_id"
)

func getAdminUsername() string {
	admins, err := host.UsersGetAdmins()
	if err != nil || len(admins) == 0 {
		return ""
	}
	return admins[0].UserName
}

func subsonicCall(endpoint, adminUser string) (string, error) {
	uri := endpoint
	if adminUser != "" {
		if strings.Contains(uri, "?") {
			uri += "&u=" + url.QueryEscape(adminUser)
		} else {
			uri += "?u=" + url.QueryEscape(adminUser)
		}
	}
	return host.SubsonicAPICall(uri)
}

// subsonicCallChecked wraps subsonicCall and also treats a Subsonic-level
// "failed" status (e.g. error 70 "data not found") as an error, since
// host.SubsonicAPICall only reports transport-level failures.
func subsonicCallChecked(endpoint, adminUser string) (string, error) {
	body, err := subsonicCall(endpoint, adminUser)
	if err != nil {
		return body, err
	}
	var resp struct {
		SR struct {
			Status string `json:"status"`
			Error  struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		} `json:"subsonic-response"`
	}
	if json.Unmarshal([]byte(body), &resp) == nil && resp.SR.Status == "failed" {
		return body, fmt.Errorf("subsonic error %d: %s", resp.SR.Error.Code, resp.SR.Error.Message)
	}
	return body, nil
}

func fetchArtistImage(artistID, adminUser string) string {
	cacheKey := "pulse:artist_img:" + artistID
	if cached, ok := kvGet(cacheKey); ok {
		return string(cached)
	}
	body, err := subsonicCall("getArtistInfo2.view?id="+url.QueryEscape(artistID)+"&count=0", adminUser)
	if err == nil {
		var resp struct {
			SR struct {
				ArtistInfo2 struct {
					LargeImageUrl  string `json:"largeImageUrl"`
					MediumImageUrl string `json:"mediumImageUrl"`
				} `json:"artistInfo2"`
			} `json:"subsonic-response"`
		}
		if json.Unmarshal([]byte(body), &resp) == nil {
			imgURL := resp.SR.ArtistInfo2.LargeImageUrl
			if imgURL == "" {
				imgURL = resp.SR.ArtistInfo2.MediumImageUrl
			}
			if imgURL != "" {
				kvSet(cacheKey, []byte(imgURL))
				return imgURL
			}
		}
	}
	// Fall back to Navidrome-hosted cover art; Cirque will append auth params.
	fallback := "rest/getCoverArt.view?id=" + url.QueryEscape(artistID)
	kvSet(cacheKey, []byte(fallback))
	return fallback
}

func enrichArtistImages(payload *PulsePayload, artistIDs map[string]string, adminUser string) {
	imgCache := map[string]string{}
	resolve := func(name string) string {
		id := artistIDs[name]
		if id == "" {
			return ""
		}
		if cached, ok := imgCache[id]; ok {
			return cached
		}
		u := fetchArtistImage(id, adminUser)
		imgCache[id] = u
		return u
	}
	enrich := func(snaps map[string]Snapshot) {
		for key, snap := range snaps {
			for i := range snap.TopArtists {
				snap.TopArtists[i].ImageURL = resolve(snap.TopArtists[i].Name)
			}
			snaps[key] = snap
		}
	}
	enrich(payload.Weekly)
	enrich(payload.Monthly)
	enrich(payload.Yearly)
}

func fetchTrackMetadata(trackID, adminUser string) (string, time.Time) {
	genreKey := "pulse:genre:" + trackID
	createdKey := "pulse:created:" + trackID
	genreCached, hasGenre := kvGet(genreKey)
	createdCached, hasCreated := kvGet(createdKey)
	if hasGenre && hasCreated {
		created, _ := parseSubsonicTimestamp(string(createdCached))
		return string(genreCached), created
	}
	body, err := subsonicCall("getSong.view?id="+url.QueryEscape(trackID), adminUser)
	if err != nil {
		if hasGenre {
			created, _ := parseSubsonicTimestamp(string(createdCached))
			return string(genreCached), created
		}
		return "", time.Time{}
	}
	var resp struct {
		SR struct {
			Song struct {
				Genre     string `json:"genre"`
				Created   string `json:"created"`
				CreatedAt string `json:"createdAt"`
			} `json:"song"`
		} `json:"subsonic-response"`
	}
	genre := ""
	createdRaw := ""
	if json.Unmarshal([]byte(body), &resp) == nil {
		genre = strings.TrimSpace(resp.SR.Song.Genre)
		createdRaw = strings.TrimSpace(resp.SR.Song.Created)
		if createdRaw == "" {
			createdRaw = strings.TrimSpace(resp.SR.Song.CreatedAt)
		}
	}
	kvSet(genreKey, []byte(genre))
	kvSet(createdKey, []byte(createdRaw))
	created, _ := parseSubsonicTimestamp(createdRaw)
	return genre, created
}

// moodPlaylistNames are exact playlist names (case-insensitive) Pulse looks for.
// Playlists whose names start with "AI " are also matched automatically,
// with the "AI " prefix and optional " Mix" suffix stripped to form the label.
var moodPlaylistNames = []string{
	"Happy", "Chill", "Energetic", "Melancholy",
	"Party", "Aggressive", "Study", "Workout", "Sleep",
}

// moodLabelFromPlaylist returns the mood label for a playlist name, or "" if
// the playlist should not be treated as a mood playlist.
func moodLabelFromPlaylist(name string) string {
	// Exact match against the hardcoded list.
	for _, mood := range moodPlaylistNames {
		if strings.EqualFold(name, mood) {
			return mood
		}
	}
	// "AI <Label>" or "AI <Label> Mix" — pick up all AI-generated mood playlists.
	upper := strings.ToUpper(name)
	if strings.HasPrefix(upper, "AI ") {
		label := name[3:] // strip "AI "
		if i := strings.LastIndex(strings.ToUpper(label), " MIX"); i >= 0 && i == len(label)-4 {
			label = label[:i]
		}
		label = strings.TrimSpace(label)
		if label != "" {
			return label
		}
	}
	return ""
}

func fetchPlaylistTrackIDs(playlistID, adminUser string) map[string]bool {
	body, err := subsonicCall("getPlaylist.view?id="+url.QueryEscape(playlistID), adminUser)
	if err != nil {
		return nil
	}
	var resp struct {
		SR struct {
			Playlist struct {
				Entry []struct {
					ID string `json:"id"`
				} `json:"entry"`
			} `json:"playlist"`
		} `json:"subsonic-response"`
	}
	if json.Unmarshal([]byte(body), &resp) != nil {
		return nil
	}
	set := map[string]bool{}
	for _, e := range resp.SR.Playlist.Entry {
		if e.ID != "" {
			set[e.ID] = true
		}
	}
	return set
}

func fetchMoodTrackSets(adminUser string) map[string]map[string]bool {
	body, err := subsonicCall("getPlaylists.view", adminUser)
	if err != nil {
		pdk.Log(pdk.LogWarn, "Pulse: getPlaylists failed while looking for mood playlists: "+err.Error())
		return nil
	}
	var resp struct {
		SR struct {
			Playlists struct {
				Playlist []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"playlist"`
			} `json:"playlists"`
		} `json:"subsonic-response"`
	}
	if json.Unmarshal([]byte(body), &resp) != nil {
		pdk.Log(pdk.LogWarn, "Pulse: could not read the playlist list while looking for mood playlists")
		return nil
	}
	result := map[string]map[string]bool{}
	matched := 0
	for _, pl := range resp.SR.Playlists.Playlist {
		if label := moodLabelFromPlaylist(pl.Name); label != "" {
			matched++
			if ids := fetchPlaylistTrackIDs(pl.ID, adminUser); len(ids) > 0 {
				result[label] = ids
			}
		}
	}
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: %d playlists visible, %d look like mood playlists, %d have tracks",
		len(resp.SR.Playlists.Playlist), matched, len(result)))
	return result
}

// aiTagCacheTTL is how long a played track's AI tags are trusted before they
// are re-fetched. AI Auto-Tagging adds tags in a nightly scan, so a day is
// fresh enough and keeps most runs to zero tag calls.
const aiTagCacheTTL = 24 * time.Hour

type aiTagCacheEntry struct {
	TS   int64    `json:"ts"`
	Tags []string `json:"tags"`
}

func aiTagCacheKey(trackID string) string { return "pulse:aitags:" + trackID }

// fetchTrackAITags asks the server for the AI tags on one track. It is a light
// call (tag names only), unlike getSongsByUserTag which returns every matching
// song with full metadata.
func fetchTrackAITags(trackID, adminUser string) ([]string, bool) {
	body, err := subsonicCall("getUserTags.view?id="+url.QueryEscape(trackID), adminUser)
	if err != nil {
		return nil, false
	}
	var resp struct {
		SR struct {
			Status   string `json:"status"`
			UserTags struct {
				Tag []string `json:"tag"`
			} `json:"userTags"`
		} `json:"subsonic-response"`
	}
	if json.Unmarshal([]byte(body), &resp) != nil || resp.SR.Status != "ok" {
		return nil, false
	}
	var tags []string
	for _, t := range resp.SR.UserTags.Tag {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return tags, true
}

// fetchAITagTrackSets builds tag -> played-track-id sets from per-track AI tags.
// Only tracks that actually appear in the play history are looked up, results
// are cached in the KV store, and fetching stops at the deadline: tracks not
// reached are simply picked up on the next run. This keeps a run inside
// Navidrome's 5 minute scheduler-callback limit however big the tag set grows.
func fetchAITagTrackSets(trackIDs map[string]bool, adminUser string, deadline time.Time) map[string]map[string]bool {
	if len(trackIDs) == 0 {
		return nil
	}
	started := time.Now()
	ids := make([]string, 0, len(trackIDs))
	for id := range trackIDs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = aiTagCacheKey(id)
	}
	cached, err := kvGetManyBatched(keys)
	if err != nil {
		cached = map[string][]byte{}
	}

	entries := make(map[string]aiTagCacheEntry, len(ids))
	var missing, stale []string
	for _, id := range ids {
		var e aiTagCacheEntry
		if data, ok := cached[aiTagCacheKey(id)]; ok && json.Unmarshal(data, &e) == nil {
			entries[id] = e
			if started.Sub(time.Unix(e.TS, 0)) > aiTagCacheTTL {
				stale = append(stale, id)
			}
		} else {
			missing = append(missing, id)
		}
	}

	fetched := 0
	for _, id := range append(missing, stale...) {
		if time.Now().After(deadline) {
			break
		}
		tags, ok := fetchTrackAITags(id, adminUser)
		if !ok {
			continue
		}
		e := aiTagCacheEntry{TS: time.Now().Unix(), Tags: tags}
		entries[id] = e
		data, _ := json.Marshal(e)
		kvSet(aiTagCacheKey(id), data)
		fetched++
	}

	result := map[string]map[string]bool{}
	for id, e := range entries {
		for _, tag := range e.Tags {
			if result[tag] == nil {
				result[tag] = map[string]bool{}
			}
			result[tag][id] = true
		}
	}
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: AI tags for %d tracks (%d fetched, %d still to fetch) in %s",
		len(entries), fetched, len(missing)+len(stale)-fetched, time.Since(started).Round(time.Second)))
	if len(result) == 0 {
		return nil
	}
	return result
}

// fetchMyTagSongIDs returns the ids of the tracks carrying one of the caller's
// hand-applied tags. Only the section we need is decoded: the envelope also
// holds plain string fields (status, version, ...) which a nested-map type
// rejects, and an error here used to discard every result.
func fetchMyTagSongIDs(tag, username string) map[string]bool {
	body, err := subsonicCall("getSongsByMyTag.view?tag="+url.QueryEscape(tag), username)
	if err != nil {
		return nil
	}
	var resp struct {
		SR struct {
			Songs struct {
				Song []struct {
					ID string `json:"id"`
				} `json:"song"`
			} `json:"songsByMyTag"`
		} `json:"subsonic-response"`
	}
	if json.Unmarshal([]byte(body), &resp) != nil {
		return nil
	}
	set := map[string]bool{}
	for _, s := range resp.SR.Songs.Song {
		if s.ID != "" {
			set[s.ID] = true
		}
	}
	return set
}

func fetchMyTagTrackSets(username string, deadline time.Time) map[string]map[string]bool {
	body, err := subsonicCall("getAllMyTags.view", username)
	if err != nil {
		return nil
	}
	var resp struct {
		SR struct {
			MyTags struct {
				Tag []string `json:"tag"`
			} `json:"myTags"`
		} `json:"subsonic-response"`
	}
	if json.Unmarshal([]byte(body), &resp) != nil {
		return nil
	}
	tags := resp.SR.MyTags.Tag
	if len(tags) == 0 {
		return nil
	}
	result := map[string]map[string]bool{}
	for _, tag := range tags {
		if time.Now().After(deadline) {
			pdk.Log(pdk.LogWarn, "Pulse: out of time fetching My Tags, remaining tags skipped this run")
			break
		}
		if ids := fetchMyTagSongIDs(tag, username); len(ids) > 0 {
			result[tag] = ids
		}
	}
	return result
}

// pulsePlaylistKey is where one user's Pulse-Data playlist id is cached.
func pulsePlaylistKey(user string) string {
	return playlistIDCacheKey + ":" + strings.ToLower(strings.TrimSpace(user))
}

// forgetPulsePlaylist drops a user's cached playlist id (including the pre-per-user admin key, which
// would otherwise be picked up again) so the playlist is looked up or recreated.
func forgetPulsePlaylist(user, adminUser string) {
	host.KVStoreDelete(pulsePlaylistKey(user)) //nolint
	if strings.EqualFold(user, adminUser) {
		host.KVStoreDelete(playlistIDCacheKey) //nolint
	}
}

// findOrCreatePulsePlaylist returns the id of the user's own Pulse-Data playlist, creating it as that
// user if it does not exist. Each user gets their own, so every Cirque client finds the right one
// by name through its normal playlist list.
func findOrCreatePulsePlaylist(user, adminUser string) (string, error) {
	key := pulsePlaylistKey(user)
	if cached, ok := kvGet(key); ok && len(cached) > 0 {
		return string(cached), nil
	}
	// Before per-user playlists the admin's id was cached under the bare key; keep using that playlist.
	if strings.EqualFold(user, adminUser) {
		if legacy, ok := kvGet(playlistIDCacheKey); ok && len(legacy) > 0 {
			kvSet(key, legacy)
			return string(legacy), nil
		}
	}
	body, err := subsonicCall("getPlaylists.view", user)
	if err != nil {
		return "", err
	}
	var resp struct {
		SR struct {
			Playlists struct {
				Playlist []struct {
					ID    string `json:"id"`
					Name  string `json:"name"`
					Owner string `json:"owner"`
				} `json:"playlist"`
			} `json:"playlists"`
		} `json:"subsonic-response"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return "", err
	}
	for _, pl := range resp.SR.Playlists.Playlist {
		// Another user's public Pulse-Data playlist is visible here too; only take the user's own.
		if pl.Name == pulsePlaylistName && (pl.Owner == "" || strings.EqualFold(pl.Owner, user)) {
			kvSet(key, []byte(pl.ID))
			return pl.ID, nil
		}
	}
	createBody, err := subsonicCall("createPlaylist.view?name="+url.QueryEscape(pulsePlaylistName), user)
	if err != nil {
		return "", err
	}
	var cr struct {
		SR struct {
			Playlist struct {
				ID string `json:"id"`
			} `json:"playlist"`
		} `json:"subsonic-response"`
	}
	if err := json.Unmarshal([]byte(createBody), &cr); err != nil {
		return "", err
	}
	id := cr.SR.Playlist.ID
	if id == "" {
		return "", fmt.Errorf("createPlaylist returned empty ID")
	}
	kvSet(key, []byte(id))
	return id, nil
}

// writePulsePlaylist stores the snapshot JSON in the user's Pulse-Data playlist comment. A cached id
// that has gone stale (the playlist was deleted) is dropped and the playlist recreated once.
func writePulsePlaylist(user, adminUser string, jsonBytes []byte) (string, error) {
	comment := url.QueryEscape(string(jsonBytes))
	update := func(id string) error {
		_, err := subsonicCallChecked("updatePlaylist.view?playlistId="+id+"&comment="+comment, user)
		return err
	}
	playlistID, err := findOrCreatePulsePlaylist(user, adminUser)
	if err != nil {
		return "", fmt.Errorf("find or create playlist: %w", err)
	}
	if err := update(playlistID); err != nil {
		pdk.Log(pdk.LogError, fmt.Sprintf("Pulse: updatePlaylist failed for %s, recreating playlist: %s", user, err))
		forgetPulsePlaylist(user, adminUser)
		playlistID, err = findOrCreatePulsePlaylist(user, adminUser)
		if err != nil {
			return "", fmt.Errorf("recreate playlist: %w", err)
		}
		if err := update(playlistID); err != nil {
			return "", fmt.Errorf("retry updatePlaylist: %w", err)
		}
	}
	return playlistID, nil
}

// newPulsePayload returns an empty payload with a map for each enabled period type.
func newPulsePayload(weeklyCount, monthlyCount, yearlyCount int) PulsePayload {
	payload := PulsePayload{}
	if weeklyCount > 0 {
		payload.Weekly = map[string]Snapshot{}
	}
	if monthlyCount > 0 {
		payload.Monthly = map[string]Snapshot{}
	}
	if yearlyCount > 0 {
		payload.Yearly = map[string]Snapshot{}
	}
	return payload
}

func configBool(key string, def bool) bool {
	v, ok := pdk.GetConfig(key)
	if !ok || v == "" {
		return def
	}
	return v == "true" || v == "1"
}

func demoPayload(weeklyCount, monthlyCount, yearlyCount int) PulsePayload {
	p := PulsePayload{}
	now := time.Now().UTC()
	artists := []string{"Divinyls", "Radiohead", "Portishead", "Massive Attack", "Bjork", "The Cure", "Depeche Mode", "New Order"}
	obsessionTracks := []struct{ track, artist string }{
		{"Disintegration", "The Cure"},
		{"Exit Music (For a Film)", "Radiohead"},
		{"Sour Times", "Portishead"},
		{"Teardrop", "Massive Attack"},
	}

	demoGenres := []RankedItem{
		{Name: "Alternative Rock", Count: 18},
		{Name: "Trip Hop", Count: 14},
		{Name: "Electronic", Count: 11},
		{Name: "Indie Rock", Count: 8},
		{Name: "Dream Pop", Count: 6},
	}

	demoMoods := []RankedItem{
		{Name: "Chill", Count: 24},
		{Name: "Melancholy", Count: 19},
		{Name: "Energetic", Count: 12},
		{Name: "Happy", Count: 8},
	}

	demoTracks := []RankedTrack{
		{TrackName: "Sour Times", Artist: "Portishead", Count: 6},
		{TrackName: "Exit Music (For a Film)", Artist: "Radiohead", Count: 5},
		{TrackName: "Teardrop", Artist: "Massive Attack", Count: 4},
		{TrackName: "I Touch Myself", Artist: "Divinyls", Count: 3},
		{TrackName: "Running Up That Hill", Artist: "Kate Bush", Count: 3},
	}

	demoAlbums := []RankedItem{
		{Name: "Dummy", Count: 9},
		{Name: "OK Computer", Count: 8},
		{Name: "Mezzanine", Count: 7},
		{Name: "Disintegration", Count: 6},
		{Name: "Debut", Count: 5},
	}

	peakDays := []string{"Saturday", "Sunday", "Friday", "Wednesday", "Thursday"}
	timeOfDays := []string{"Evening", "Night", "Afternoon", "Evening", "Night"}

	makeSnap := func(periodKey string, seed int) Snapshot {
		top := make([]RankedItem, 0, 5)
		for i, a := range artists {
			if i >= 5 {
				break
			}
			top = append(top, RankedItem{Name: a, Count: 20 - seed%3 - i*2})
		}

		obs := obsessionTracks[seed%len(obsessionTracks)]
		mins := 280 + seed*37
		obsCount := 4 + seed%4
		periodDays := daysInPeriod(periodKey)
		dailyAvg := mins / periodDays
		if dailyAvg == 0 {
			dailyAvg = 1
		}

		tracks := make([]RankedTrack, len(demoTracks))
		for i, t := range demoTracks {
			tracks[i] = RankedTrack{TrackName: t.TrackName, Artist: t.Artist, Count: t.Count + seed%2}
		}

		albums := make([]RankedItem, len(demoAlbums))
		for i, a := range demoAlbums {
			albums[i] = RankedItem{Name: a.Name, Count: a.Count + seed%3}
		}

		varietyScore := 52 + (seed*7)%28
		repeatRatio := 28 + (seed*5)%24
		artistConcentration := 22 + (seed*4)%18
		albumConcentration := 18 + (seed*3)%16
		genreConcentration := 24 + (seed*2)%14
		summary := fmt.Sprintf("You listened to %d minutes of music from %d artists. Your top artist was %s. You couldn't stop playing %s by %s.", mins, 6+seed%4, top[0].Name, obs.track, obs.artist)
		switch {
		case varietyScore >= 70:
			summary += " It was a broad, exploratory listening period."
		case varietyScore <= 35:
			summary += " A tight rotation of favourites carried most of the period."
		default:
			summary += " You balanced familiar favourites with a decent spread of variety."
		}
		return Snapshot{
			Period:                  periodKey,
			TotalMins:               mins,
			TotalPlays:              45 + seed*8,
			UniqueArtists:           6 + seed%4,
			UniqueTracks:            22 + seed*3,
			UniqueAlbums:            8 + seed%3,
			DailyAvgMins:            dailyAvg,
			PeakDay:                 peakDays[seed%len(peakDays)],
			TimeOfDay:               timeOfDays[seed%len(timeOfDays)],
			ListeningStreak:         3 + seed%5,
			WeekdayWeekendBreakdown: []RankedItem{{Name: "Weekday", Count: 22 + seed*2}, {Name: "Weekend", Count: 8 + seed}},
			DaypartBreakdown:        []RankedItem{{Name: "Morning", Count: 4 + seed}, {Name: "Afternoon", Count: 7 + seed}, {Name: "Evening", Count: 15 + seed*2}, {Name: "Night", Count: 4 + seed}},
			HourlyBreakdown:         []RankedItem{{Name: "07:00", Count: 2 + seed}, {Name: "12:00", Count: 4 + seed}, {Name: "18:00", Count: 6 + seed}, {Name: "21:00", Count: 8 + seed}},
			VarietyScore:            varietyScore,
			RepeatRatio:             repeatRatio,
			ArtistConcentration:     artistConcentration,
			AlbumConcentration:      albumConcentration,
			GenreConcentration:      genreConcentration,
			Summary:                 summary,
			TopArtists:              top,
			TopTracks:               tracks,
			TopAlbums:               albums,
			TopGenres:               demoGenres,
			MoodBreakdown:           demoMoods,
			Obsession:               &ObsessionStat{TrackName: obs.track, Artist: obs.artist, PlayCount: obsCount},
			Persona:                 &Persona{DiscoveryScore: varietyScore, Style: top[0].Name + " " + personaDescriptor(varietyScore)},
			SessionCount:            12 + seed%8,
			AvgSessionMins:          38 + seed%20,
			LongestSessionMins:      95 + seed%60,
			LongestSessionDay:       peakDays[seed%len(peakDays)],
			LongestSessionPart:      []string{"evening", "night", "afternoon"}[seed%3],
			DaysListened:            periodDays - 2 - seed%5,
			TotalDays:               periodDays,
		}
	}

	if weeklyCount > 0 {
		p.Weekly = map[string]Snapshot{}
		for i := 0; i < weeklyCount; i++ {
			ws := weekStart(now.AddDate(0, 0, -i*7))
			year, week := ws.ISOWeek()
			key := fmt.Sprintf("%d-W%02d", year, week)
			p.Weekly[key] = makeSnap(key, i+1)
		}
	}

	if monthlyCount > 0 {
		p.Monthly = map[string]Snapshot{}
		for i := 0; i < monthlyCount; i++ {
			t := now.AddDate(0, -i, 0)
			key := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
			p.Monthly[key] = makeSnap(key, i+2)
		}
	}

	if yearlyCount > 0 {
		p.Yearly = map[string]Snapshot{}
		for i := 0; i < yearlyCount; i++ {
			key := fmt.Sprintf("%d", now.Year()-i)
			p.Yearly[key] = makeSnap(key, (i+1)*5)
		}
	}

	return p
}

var daypartNames = [4]string{"Morning", "Afternoon", "Evening", "Night"}

func hourToDaypart(h int) int {
	switch {
	case h >= 5 && h < 12:
		return 0
	case h >= 12 && h < 17:
		return 1
	case h >= 17 && h < 22:
		return 2
	default:
		return 3
	}
}

// buildGroupedItems converts a daypart→name→count map to sorted GroupedRankedItems.
// Groups appear in fixed daypart order; items within each group are sorted by count desc, capped at topN.
func buildGroupedItems(byDaypart map[int]map[string]int, topN int) []GroupedRankedItems {
	var out []GroupedRankedItems
	for dp := 0; dp < 4; dp++ {
		counts := byDaypart[dp]
		if len(counts) == 0 {
			continue
		}
		type kv struct {
			k string
			v int
		}
		var pairs []kv
		for k, v := range counts {
			pairs = append(pairs, kv{k, v})
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].v > pairs[j].v })
		var items []RankedItem
		for i, p := range pairs {
			if i >= topN {
				break
			}
			items = append(items, RankedItem{Name: p.k, Count: p.v})
		}
		out = append(out, GroupedRankedItems{Group: daypartNames[dp], Items: items})
	}
	return out
}

// weekStart returns local midnight on the Monday of the ISO week containing t,
// in t's own location.
func weekStart(t time.Time) time.Time {
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	return time.Date(t.Year(), t.Month(), t.Day()-wd+1, 0, 0, 0, 0, t.Location())
}

// tagFetchBudget is how long a run may spend gathering AI/My tag data, measured
// from the start of the run. The rest of the 5 minute scheduler limit is left
// for building and writing the snapshot.
const tagFetchBudget = 150 * time.Second

func runUpdate() {
	runStart := time.Now()
	pdk.Log(pdk.LogInfo, "Pulse: runUpdate called")
	nowT := runStart.UTC()

	weeklyCount := 0
	if configBool("show_weekly", false) {
		weeklyCount = 12
	}
	monthlyCount := 0
	if configBool("show_monthly", true) {
		monthlyCount = 6
	}
	yearlyCount := 0
	if configBool("show_yearly", true) {
		yearlyCount = 3
	}

	adminUser := getAdminUsername()

	if configBool("clear_logs", false) {
		n, _ := host.KVStoreDeleteByPrefix("pulse:log:")
		host.KVStoreDeleteByPrefix("pulse:enhanced:")   //nolint
		host.KVStoreDeleteByPrefix("pulse:podcast:")    //nolint
		host.KVStoreDeleteByPrefix("pulse:playlist_id") //nolint
		pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: cleared %d play log entries", n))
	}

	if configBool("demo_data", false) {
		demo := demoPayload(weeklyCount, monthlyCount, yearlyCount)
		jsonBytes, err := json.Marshal(demo)
		if err != nil {
			return
		}
		playlistID, err := writePulsePlaylist(adminUser, adminUser, jsonBytes)
		if err != nil {
			pdk.Log(pdk.LogError, "Pulse: could not write the demo snapshot: "+err.Error())
			return
		}
		pdk.Log(pdk.LogInfo, "Pulse: demo snapshot written to playlist "+playlistID)
		return
	}
	pdk.Log(pdk.LogInfo, "Pulse: admin user="+adminUser)

	keys, _ := host.KVStoreList("pulse:log:")
	usernames := map[string]bool{}
	for _, k := range keys {
		parts := strings.SplitN(strings.TrimPrefix(k, "pulse:log:"), ":", 2)
		if len(parts) == 2 {
			usernames[parts[0]] = true
		}
	}
	podcastKeys, _ := host.KVStoreList("pulse:podcast:")
	for _, k := range podcastKeys {
		parts := strings.SplitN(strings.TrimPrefix(k, "pulse:podcast:"), ":", 2)
		if len(parts) == 2 {
			usernames[parts[0]] = true
		}
	}
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: found %d users with play logs", len(usernames)))

	// Every user with play logs gets their own Pulse, stored in their own Pulse-Data playlist. A set
	// "username" restricts it to that one user.
	users := snapshotUsers(usernames)
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: building Pulse for %d user(s): %s", len(users), strings.Join(users, ", ")))

	lookbackYears := yearlyCount
	if lookbackYears < 1 {
		lookbackYears = 1
	}

	// Phase 1: load all entries and build lookup maps.
	allEntries := map[string][]PlayLogEntry{}
	allEnhanced := map[string][]EnhancedEventEntry{}
	allPodcasts := map[string][]PodcastLogEntry{}
	artistIDs := map[string]string{}
	uniqueTrackIDs := map[string]bool{}
	enhancedSince := nowT.AddDate(-lookbackYears, 0, 0)

	for _, username := range users {
		entries := loadPlayLogs(username, enhancedSince)
		enhanced := loadEnhancedEvents(username, enhancedSince)
		allEntries[username] = entries
		allEnhanced[username] = enhanced
		allPodcasts[username] = loadPodcastLogs(username, enhancedSince)
		for _, e := range entries {
			if e.ArtistID != "" && e.Artist != "" {
				artistIDs[e.Artist] = e.ArtistID
			}
			if e.TrackID != "" {
				uniqueTrackIDs[e.TrackID] = true
			}
		}
	}

	// Phase 2: fetch track metadata for all unique tracks (cached in KV after first run).
	trackGenres := map[string]string{}
	trackCreated := map[string]time.Time{}
	for id := range uniqueTrackIDs {
		genre, createdAt := fetchTrackMetadata(id, adminUser)
		if genre != "" {
			trackGenres[id] = genre
		}
		if !createdAt.IsZero() {
			trackCreated[id] = createdAt
		}
	}
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: metadata for %d/%d genres and %d/%d created dates", len(trackGenres), len(uniqueTrackIDs), len(trackCreated), len(uniqueTrackIDs)))

	// Phase 2.5: fetch mood playlist track sets (fetched fresh each run; playlists can change).
	moodTrackSets := fetchMoodTrackSets(adminUser)
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: mood playlists found: %d", len(moodTrackSets)))

	// Phase 2.6: fetch AI tag track sets (system-wide, fetched once as admin).
	// Navidrome kills a scheduler callback after 5 minutes, so tag enrichment
	// gets a time budget; whatever is not reached is finished on the next run.
	tagDeadline := runStart.Add(tagFetchBudget)
	aiTagTrackSets := fetchAITagTrackSets(uniqueTrackIDs, adminUser, tagDeadline)
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: AI tags found: %d", len(aiTagTrackSets)))

	// Phase 3: generate snapshots.
	loc := localLocation()
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: bucketing plays in time zone %s", loc))
	// Periods run from local midnight, so a Monday-morning play lands in the
	// week the listener experienced rather than the previous UTC week.
	nowL := nowT.In(loc)
	for _, username := range users {
		entries := allEntries[username]
		enhanced := allEnhanced[username]
		podcasts := allPodcasts[username]
		payload := newPulsePayload(weeklyCount, monthlyCount, yearlyCount)

		// My Tags are per-user.
		myTagTrackSets := fetchMyTagTrackSets(username, tagDeadline)

		for i := 0; i < weeklyCount; i++ {
			ws := weekStart(nowL.AddDate(0, 0, -i*7))
			we := ws.AddDate(0, 0, 7)
			year, week := ws.ISOWeek()
			key := fmt.Sprintf("%d-W%02d", year, week)
			pe := filterByPeriod(entries, ws, we)
			xe := filterEnhancedByPeriod(enhanced, ws, we)
			pp := filterPodcastByPeriod(podcasts, ws, we)
			if len(pe) > 0 || len(pp) > 0 {
				payload.Weekly[key] = generateSnapshot(pe, xe, pp, key, trackGenres, trackCreated, moodTrackSets, aiTagTrackSets, myTagTrackSets, loc)
			}
		}

		for i := 0; i < monthlyCount; i++ {
			start := time.Date(nowL.Year(), nowL.Month()-time.Month(i), 1, 0, 0, 0, 0, loc)
			end := start.AddDate(0, 1, 0)
			key := start.Format("2006-01")
			pe := filterByPeriod(entries, start, end)
			xe := filterEnhancedByPeriod(enhanced, start, end)
			pp := filterPodcastByPeriod(podcasts, start, end)
			if len(pe) > 0 || len(pp) > 0 {
				payload.Monthly[key] = generateSnapshot(pe, xe, pp, key, trackGenres, trackCreated, moodTrackSets, aiTagTrackSets, myTagTrackSets, loc)
			}
		}

		for i := 0; i < yearlyCount; i++ {
			start := time.Date(nowL.Year()-i, 1, 1, 0, 0, 0, 0, loc)
			end := start.AddDate(1, 0, 0)
			key := start.Format("2006")
			pe := filterByPeriod(entries, start, end)
			xe := filterEnhancedByPeriod(enhanced, start, end)
			pp := filterPodcastByPeriod(podcasts, start, end)
			if len(pe) > 0 || len(pp) > 0 {
				payload.Yearly[key] = generateSnapshot(pe, xe, pp, key, trackGenres, trackCreated, moodTrackSets, aiTagTrackSets, myTagTrackSets, loc)
			}
		}

		// Phase 4: enrich top artist artwork, then store this user's snapshot in their own playlist.
		enrichArtistImages(&payload, artistIDs, adminUser)
		jsonBytes, err := json.Marshal(payload)
		if err != nil {
			pdk.Log(pdk.LogError, fmt.Sprintf("Pulse: could not encode the snapshot for %s: %s", username, err))
			continue
		}
		playlistID, err := writePulsePlaylist(username, adminUser, jsonBytes)
		if err != nil {
			pdk.Log(pdk.LogError, fmt.Sprintf("Pulse: could not write the snapshot for %s: %s", username, err))
			continue
		}
		pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: snapshot written for %s to playlist %s", username, playlistID))
	}
}

// Plugin implementation

var lastKnownUser string

type pulsePlugin struct{}

func (p *pulsePlugin) IsAuthorized(req scrobbler.IsAuthorizedRequest) (bool, error) {
	return true, nil
}

func (p *pulsePlugin) NowPlaying(req scrobbler.NowPlayingRequest) error {
	if req.Username != "" {
		lastKnownUser = req.Username
	}
	return nil
}

// topNAttribution ranks device/origin/playback-mode counts, with "unknown" always last. Plays logged
// before attribution worked stay unknown for good and can outnumber real ones, so ranking by count
// alone made "unknown" the headline (and the top_* value) for months. It is still listed, just below
// every recorded value; ties break by name so the order is stable between runs.
func topNAttribution(m map[string]int, n int) []RankedItem {
	type kv struct {
		k string
		v int
	}
	pairs := make([]kv, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		ui, uj := pairs[i].k == "unknown", pairs[j].k == "unknown"
		if ui != uj {
			return uj
		}
		if pairs[i].v != pairs[j].v {
			return pairs[i].v > pairs[j].v
		}
		return pairs[i].k < pairs[j].k
	})
	var out []RankedItem
	for i, p := range pairs {
		if i >= n {
			break
		}
		out = append(out, RankedItem{Name: p.k, Count: p.v})
	}
	return out
}

// pairHasUnknown reports whether a "source|origin" key has an unknown half.
func pairHasUnknown(key string) bool {
	parts := strings.SplitN(key, "|", 2)
	for _, p := range parts {
		if p == "unknown" {
			return true
		}
	}
	return false
}

// snapshotUsers lists the users to build a Pulse for: everyone with play logs, in a stable order, or
// only the configured "username" when one is set (empty if that user has no logs).
func snapshotUsers(known map[string]bool) []string {
	names := make([]string, 0, len(known))
	for name := range known {
		if strings.TrimSpace(name) != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if v, ok := pdk.GetConfig("username"); ok {
		if want := strings.TrimSpace(v); want != "" {
			for _, name := range names {
				if strings.EqualFold(name, want) {
					return []string{name}
				}
			}
			return nil
		}
	}
	return names
}

func resolveUsername(hint string) string {
	if hint != "" {
		return hint
	}
	if v, ok := pdk.GetConfig("username"); ok && v != "" {
		return v
	}
	if lastKnownUser != "" {
		return lastKnownUser
	}
	if users, err := host.UsersGetUsers(); err == nil && len(users) == 1 {
		return users[0].UserName
	}
	return "default"
}

func (p *pulsePlugin) Scrobble(req scrobbler.ScrobbleRequest) error {
	if req.Track.ID == "" {
		return nil
	}
	username := resolveUsername(req.Username)
	artistID := ""
	if len(req.Track.Artists) > 0 {
		artistID = req.Track.Artists[0].ID
	}
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: Scrobble user=%q title=%q album=%q", username, req.Track.Title, req.Track.Album))
	writePlayLog(username, PlayLogEntry{
		UnixTS:    req.Timestamp,
		TrackID:   req.Track.ID,
		TrackName: req.Track.Title,
		Artist:    req.Track.Artist,
		ArtistID:  artistID,
		Album:     req.Track.Album,
		Duration:  req.Track.Duration,
		Username:  req.Username,
	})
	if req.Source != "" || req.Origin != "" || req.PlaybackMode != "" {
		eventID := fmt.Sprintf("%d_%s", req.Timestamp, req.Track.ID)
		ts := time.Unix(req.Timestamp, 0).UTC().Format(time.RFC3339)
		writeEnhancedEvent(username, EnhancedEventEntry{
			SchemaVersion: 1,
			EventID:       eventID,
			Timestamp:     ts,
			Username:      req.Username,
			TrackID:       req.Track.ID,
			Source:        req.Source,
			Origin:        req.Origin,
			PlaybackMode:  req.PlaybackMode,
		})
	}
	return nil
}

// PlaybackReport is a real-time playback-state signal (starting/playing/
// paused/stopped/expired, fired repeatedly as a track plays), not a
// completed-play event - intentionally a no-op here. Pulse's play logs and
// stats are driven entirely by Scrobble, which fires once per qualifying
// play; counting PlaybackReport calls too would massively over-count.
func (p *pulsePlugin) PlaybackReport(_ scrobbler.PlaybackReportRequest) error {
	return nil
}

func (p *pulsePlugin) OnPodcastPlayed(req podcast_scrobbler.PodcastPlayedRequest) error {
	if req.Episode.ID == "" {
		return nil
	}
	username := resolveUsername(req.Username)
	pdk.Log(pdk.LogInfo, fmt.Sprintf("Pulse: PodcastPlayed user=%q episode=%q channel=%q", username, req.Episode.Title, req.Episode.ChannelTitle))
	writePodcastLog(username, PodcastLogEntry{
		UnixTS:       req.Episode.Timestamp,
		EpisodeID:    req.Episode.ID,
		EpisodeTitle: req.Episode.Title,
		ChannelID:    req.Episode.ChannelID,
		ChannelTitle: req.Episode.ChannelTitle,
		Duration:     req.Episode.Duration,
		PlayerName:   req.PlayerName,
		Username:     req.Username,
	})
	return nil
}

func (p *pulsePlugin) OnCallback(req scheduler.SchedulerCallbackRequest) error {
	runUpdate()
	return nil
}

func (p *pulsePlugin) OnInit() error {
	pdk.Log(pdk.LogInfo, "Pulse: OnInit called")
	_, err := host.SchedulerScheduleRecurring("*/5 * * * *", "update", "pulse:update")
	if err != nil {
		pdk.Log(pdk.LogError, "Pulse: scheduler registration failed: "+err.Error())
	} else {
		pdk.Log(pdk.LogInfo, "Pulse: scheduler registered")
	}
	return nil
}

func init() {
	plugin := &pulsePlugin{}
	scrobbler.Register(plugin)
	podcast_scrobbler.Register(plugin)
	scheduler.Register(plugin)
	lifecycle.Register(plugin)
}

func main() {}
