package handlers

import (
	"fmt"
	"net/http"

	"hw1/infra/cache"
)

type Handlers struct {
	cache *cache.Cache
}

func NewHandlers(cache *cache.Cache) *Handlers {
	return &Handlers{cache: cache}
}

func (h *Handlers) Inc(w http.ResponseWriter, r *http.Request) {
	val, err := h.cache.Increment(r.Context(), "counter")
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to increment: %v", err), http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "counter: %d\n", val)
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok\n"))
}
