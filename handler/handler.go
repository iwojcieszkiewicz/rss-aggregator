package handler

import (
	"encoding/json"
	"net/http"
	"rss-aggregator/store"
)

type Handler struct {
	store *store.Store
}

func New(s *store.Store) *Handler {
	return &Handler{store: s}
}

func (h *Handler) AddFeed(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "nieprawidłowy JSON", http.StatusBadRequest)
		return
	}

	h.store.AddFeed(body.URL)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) GetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds := h.store.GetFeeds()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(feeds)

}

func (h *Handler) GetArticles(w http.ResponseWriter, r *http.Request) {
	articles := h.store.GetArticles()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(articles)

}