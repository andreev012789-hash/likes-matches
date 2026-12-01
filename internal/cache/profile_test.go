package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andreev012789-hash/likes-matches/internal/model"
)

type fakeStore struct {
	err   error
	calls int
}

func (f *fakeStore) CreateProfile(ctx context.Context, name string, age int, city string) (model.Profile, error) {
	return model.Profile{}, nil
}

func (f *fakeStore) GetProfile(ctx context.Context, id int64) (model.Profile, error) {
	f.calls++
	return model.Profile{ID: id, Name: "Anna"}, f.err
}

type fakeKV struct {
	data   map[string][]byte
	ttl    time.Duration
	getErr error
	setErr error
}

func (f *fakeKV) Get(ctx context.Context, key string) ([]byte, bool, error) {
	value, found := f.data[key]
	return value, found, f.getErr
}

func (f *fakeKV) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.data[key] = value
	f.ttl = ttl
	return nil
}

func TestProfileCacheGetProfile(t *testing.T) {
	errRedis := errors.New("redis is down")
	errStore := errors.New("store failed")

	tests := []struct {
		name       string
		cached     string
		storeErr   error
		getErr     error
		setErr     error
		wantCalls  int
		wantCached bool
	}{
		{name: "second read from cache", wantCalls: 1, wantCached: true},
		{name: "broken copy", cached: "{bad", wantCalls: 1, wantCached: true},
		{name: "get fails", getErr: errRedis, wantCalls: 2, wantCached: true},
		{name: "set fails", setErr: errRedis, wantCalls: 2, wantCached: false},
		{name: "store error not cached", storeErr: errStore, wantCalls: 2, wantCached: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{err: tt.storeErr}
			kv := &fakeKV{data: map[string][]byte{}, getErr: tt.getErr, setErr: tt.setErr}
			if tt.cached != "" {
				kv.data["profile:1"] = []byte(tt.cached)
			}
			c := NewProfileCache(store, kv)

			for i := 0; i < 2; i++ {
				p, err := c.GetProfile(context.Background(), 1)
				if !errors.Is(err, tt.storeErr) {
					t.Fatalf("err = %v, want %v", err, tt.storeErr)
				}
				if tt.storeErr == nil && p.Name != "Anna" {
					t.Errorf("name = %q, want %q", p.Name, "Anna")
				}
			}

			if store.calls != tt.wantCalls {
				t.Errorf("store calls = %d, want %d", store.calls, tt.wantCalls)
			}
			if _, cached := kv.data["profile:1"]; cached != tt.wantCached {
				t.Errorf("cached = %v, want %v", cached, tt.wantCached)
			}
			if tt.wantCached && kv.ttl != 5*time.Minute {
				t.Errorf("ttl = %v, want %v", kv.ttl, 5*time.Minute)
			}
		})
	}
}
