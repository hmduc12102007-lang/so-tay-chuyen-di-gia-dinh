package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const tripStateKey = "quy-nhon-family-2027"

type tripStore struct {
	db *sql.DB
}

type tripStateRecord struct {
	State    json.RawMessage `json:"state"`
	Revision int64           `json:"revision"`
	Updated  time.Time       `json:"updatedAt"`
	Merged   bool            `json:"merged,omitempty"`
}

type saveTripStateRequest struct {
	State        json.RawMessage `json:"state"`
	BaseRevision int64           `json:"baseRevision"`
}

func openTripStore(ctx context.Context, databaseURL string) (*tripStore, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, errors.New("DATABASE_URL chưa được cấu hình")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("mở kết nối PostgreSQL: %w", err)
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("kết nối PostgreSQL: %w", err)
	}
	if err := initializeTripStore(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &tripStore{db: db}, nil
}

func initializeTripStore(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS family_trip_state (
	trip_key text PRIMARY KEY,
	state jsonb NOT NULL DEFAULT '{}'::jsonb,
	revision bigint NOT NULL DEFAULT 0,
	updated_at timestamptz NOT NULL DEFAULT now()
	);`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("khởi tạo bảng PostgreSQL: %w", err)
	}
	if _, err := db.ExecContext(ctx, `
INSERT INTO family_trip_state (trip_key, state)
VALUES ($1, '{}'::jsonb)
ON CONFLICT (trip_key) DO NOTHING`, tripStateKey); err != nil {
		return fmt.Errorf("khởi tạo dữ liệu chuyến đi: %w", err)
	}
	return nil
}

func (s *tripStore) load(ctx context.Context) (tripStateRecord, error) {
	var record tripStateRecord
	if err := s.db.QueryRowContext(ctx, `
SELECT state, revision, updated_at
FROM family_trip_state
WHERE trip_key = $1`, tripStateKey).Scan(&record.State, &record.Revision, &record.Updated); err != nil {
		return tripStateRecord{}, fmt.Errorf("đọc dữ liệu chuyến đi: %w", err)
	}
	if len(record.State) == 0 {
		record.State = json.RawMessage(`{}`)
	}
	return record, nil
}

func (s *tripStore) save(ctx context.Context, request saveTripStateRequest) (tripStateRecord, error) {
	if len(request.State) == 0 || !json.Valid(request.State) {
		return tripStateRecord{}, errors.New("nội dung state không phải JSON hợp lệ")
	}
	var stateObject map[string]json.RawMessage
	if err := json.Unmarshal(request.State, &stateObject); err != nil || stateObject == nil {
		return tripStateRecord{}, errors.New("state phải là một object JSON")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return tripStateRecord{}, fmt.Errorf("bắt đầu lưu dữ liệu: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var currentRaw []byte
	var currentRevision int64
	if err := tx.QueryRowContext(ctx, `
SELECT state, revision
FROM family_trip_state
WHERE trip_key = $1
FOR UPDATE`, tripStateKey).Scan(&currentRaw, &currentRevision); err != nil {
		return tripStateRecord{}, fmt.Errorf("khóa dữ liệu chuyến đi: %w", err)
	}

	nextState := request.State
	merged := false
	if request.BaseRevision != currentRevision {
		nextState, err = mergeTripStates(currentRaw, request.State)
		if err != nil {
			return tripStateRecord{}, fmt.Errorf("gộp thay đổi đồng thời: %w", err)
		}
		merged = true
	}

	var record tripStateRecord
	if err := tx.QueryRowContext(ctx, `
UPDATE family_trip_state
SET state = $2::jsonb,
	revision = revision + 1,
	updated_at = now()
WHERE trip_key = $1
RETURNING state, revision, updated_at`, tripStateKey, []byte(nextState)).Scan(&record.State, &record.Revision, &record.Updated); err != nil {
		return tripStateRecord{}, fmt.Errorf("ghi dữ liệu chuyến đi: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return tripStateRecord{}, fmt.Errorf("hoàn tất lưu dữ liệu: %w", err)
	}
	record.Merged = merged
	return record, nil
}

func (s *tripStore) getStateHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	record, err := s.load(ctx)
	if err != nil {
		http.Error(w, "Không đọc được dữ liệu PostgreSQL.", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (s *tripStore) saveStateHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request saveTripStateRequest
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Dữ liệu gửi lên không hợp lệ.", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	record, err := s.save(ctx, request)
	if err != nil {
		http.Error(w, "Không lưu được dữ liệu PostgreSQL.", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func mergeTripStates(currentRaw, incomingRaw []byte) ([]byte, error) {
	var current any
	var incoming any
	if err := json.Unmarshal(currentRaw, &current); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(incomingRaw, &incoming); err != nil {
		return nil, err
	}
	merged := mergeJSONValue(current, incoming, "")
	return json.Marshal(merged)
}

func mergeJSONValue(current, incoming any, path string) any {
	if incomingMap, ok := incoming.(map[string]any); ok {
		currentMap, _ := current.(map[string]any)
		merged := make(map[string]any, len(currentMap)+len(incomingMap))
		for key, value := range currentMap {
			merged[key] = value
		}
		for key, value := range incomingMap {
			childPath := key
			if path != "" {
				childPath = path + "." + key
			}
			if previous, exists := currentMap[key]; exists {
				merged[key] = mergeJSONValue(previous, value, childPath)
			} else {
				merged[key] = value
			}
		}
		return merged
	}

	if incomingItems, ok := incoming.([]any); ok && isSharedCollection(path) {
		currentItems, _ := current.([]any)
		return mergeJSONCollection(currentItems, incomingItems, path)
	}
	return incoming
}

func isSharedCollection(path string) bool {
	switch path {
	case "days", "restaurants", "expenses", "packing", "contacts":
		return true
	default:
		return strings.HasSuffix(path, ".items")
	}
}

func mergeJSONCollection(current, incoming []any, path string) []any {
	merged := append([]any(nil), current...)
	indexByID := make(map[string]int, len(merged))
	for index, item := range merged {
		if id := objectID(item); id != "" {
			indexByID[id] = index
		}
	}

	for _, item := range incoming {
		id := objectID(item)
		if id != "" {
			if index, exists := indexByID[id]; exists {
				merged[index] = mergeJSONValue(merged[index], item, path+"[]")
				continue
			}
			indexByID[id] = len(merged)
		}
		merged = append(merged, item)
	}
	return merged
}

func objectID(value any) string {
	object, ok := value.(map[string]any)
	if !ok {
		return ""
	}
	id, _ := object["id"].(string)
	return id
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
