package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/andreev012789-hash/likes-matches/internal/event"
	"github.com/andreev012789-hash/likes-matches/internal/model"
)

type ProfileStore interface {
	CreateProfile(ctx context.Context, name string, age int, city string) (model.Profile, error)
	GetProfile(ctx context.Context, id int64) (model.Profile, error)
}

type LikeStore interface {
	Like(ctx context.Context, fromID, toID int64) (model.LikeResult, error)
	Matches(ctx context.Context, userID int64) ([]model.Profile, error)
}

type Limiter interface {
	Allow(ctx context.Context, userID int64) (bool, error)
}

type Publisher interface {
	Publish(ctx context.Context, e event.Event) error
}

type Handler struct {
	profiles  ProfileStore
	likes     LikeStore
	limiter   Limiter
	publisher Publisher
}

func New(profiles ProfileStore, likes LikeStore, limiter Limiter, publisher Publisher) *Handler {
	return &Handler{profiles: profiles, likes: likes, limiter: limiter, publisher: publisher}
}

func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(requestID)
	r.Use(logging)
	r.Get("/health", health)
	r.Post("/profiles", h.CreateProfile)
	r.Get("/profiles/{id}", h.GetProfile)
	r.Post("/likes", h.createLike)
	r.Get("/profiles/{id}/matches", h.getMatches)
	return r
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
