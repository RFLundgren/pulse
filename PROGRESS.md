# Navidrome Pulse Plugin - Roadmap & Progress

## 🟢 Phase 1: Architecture & Foundation
- [x] **Tech Stack Selection:** Wasm (Extism) + Go (TinyGo).
- [x] **Permission Manifest:** Defined `kvstore` and `users` permissions in `manifest.json`.
- [x] **Data Persistence Strategy:** Utilized Navidrome's `KVStore` for logs and snapshots.
- [x] **API Workaround (The "Metadata Hack"):** Implemented `nd_metadata_get_artist_info` to serve JSON via Subsonic metadata fields.

## 🟡 Phase 2: Core Plugin Implementation
- [x] **Scrobble Capture:** Implemented `nd_scrobbler_scrobble` to log plays with metadata (Artist, Duration, Genre, Source).
- [x] **Log Serialization:** Implemented KVStore key-spacing (`logs:<user>:<ts>`).
- [x] **API Router Logic:** Implemented detection for `PULSE:` IDs in the metadata agent.
- [x] **Snapshot Engine (Aggregation):**
    - [x] Implement logic to iterate through KVStore logs.
    - [x] Implement sorting/ranking for Top Artists/Genres.
    - [x] Implement time calculation (minutes listened).
- [x] **Snapshot Scheduler:** Integrate with Navidrome's scheduler to trigger monthly/yearly rollups.

## 🔴 Phase 3: Build & Deployment
- [x] **Build Script:** Created `Makefile` for TinyGo compilation.
- [x] **Packaging Tooling:** Implemented automated `.ndp` bundling.
- [x] **Deployment Guide:** Created `DEPLOY.md` for Docker-based installs.

## 🔵 Phase 4: App Integration & Testing
- [ ] **Mock Data Generation:** Create a script to populate the KVStore with dummy plays for testing.
- [ ] **API Validation:** Verify the Subsonic response format matches app requirements.
- [ ] **Android/Windows Implementation:** (External to plugin) Update apps to call the new "Pulse" IDs.

---
*Last Updated: 2026-05-20*
