package webauth

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) SetShoppingItemQuantity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	list, membership, ok := h.userShoppingListForRequest(w, r)
	if !ok {
		return
	}
	itemUID := strings.TrimSpace(chi.URLParam(r, "itemId"))
	writeQuantity := func() {
		item, err := h.repos.ShoppingItem().GetByHouseAndListAndUID(r.Context(), membership.HouseID, list.UID, itemUID)
		if err != nil {
			http.Error(w, "failed to load quantity", http.StatusInternalServerError)
			return
		}
		if item == nil || item.DeletedAt != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(struct {
			Quantity int `json:"quantity"`
		}{Quantity: item.Quantity})
	}
	if r.Method == http.MethodGet {
		writeQuantity()
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	delta, err := strconv.Atoi(r.FormValue("delta"))
	if err != nil || (delta != -1 && delta != 1) || itemUID == "" {
		http.Error(w, "quantity adjustment must be -1 or 1", http.StatusBadRequest)
		return
	}
	if err := h.repos.ShoppingItem().AdjustQuantity(r.Context(), membership.HouseID, list.UID, itemUID, delta); err != nil {
		http.Error(w, "failed to update quantity", http.StatusInternalServerError)
		return
	}
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		writeQuantity()
		return
	}
	redirectAfterPost(w, r, shoppingListRedirectPath(list.UID, r))
}

func (h *Handler) ClearCompletedShoppingItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	list, membership, ok := h.userShoppingListForRequest(w, r)
	if !ok {
		return
	}
	if err := h.repos.ShoppingItem().ClearChecked(r.Context(), membership.HouseID, list.UID, time.Now()); err != nil {
		http.Error(w, "failed to clear completed items", http.StatusInternalServerError)
		return
	}
	redirectAfterPost(w, r, shoppingListRedirectPath(list.UID, r))
}
