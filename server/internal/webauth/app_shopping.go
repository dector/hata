package webauth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"hata/internal/webui"
)

func (h *Handler) appShoppingListData(ctx context.Context, houseID, listID string, canManage bool) (webui.AppShoppingListData, error) {
	items, err := h.repos.ShoppingItem().ListByHouseAndListUID(ctx, houseID, listID, false)
	data := webui.AppShoppingListData{ID: listID, HouseID: houseID, Total: len(items), CanManageHouse: canManage}
	if err != nil {
		return data, err
	}
	// Keep repository ordering within each group. Completed items remain until cleared.
	for _, checked := range []bool{false, true} {
		for _, item := range items {
			if (item.CheckedAt != nil) != checked {
				continue
			}
			if checked {
				data.Completed++
			}
			if len(data.Items) < 4 {
				data.Items = append(data.Items, webui.ShoppingItemData{ID: item.UID, Name: item.Name, Quantity: item.Quantity, Checked: checked})
			}
		}
	}
	return data, nil
}

// AppShoppingAction never resolves a shared list UID through the active-house cookie.
// A stale dashboard can only mutate the house explicitly named in its URL.
func (h *Handler) AppShoppingAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.repos == nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	auth, ok := AuthFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	houseID, listID := chi.URLParam(r, "houseId"), chi.URLParam(r, "listId")
	memberships, err := h.repos.HouseRole().ListByUser(r.Context(), auth.UserID)
	if err != nil {
		http.Error(w, "failed to load houses", http.StatusInternalServerError)
		return
	}
	membership := findMembership(memberships, houseID)
	if membership == nil {
		http.NotFound(w, r)
		return
	}
	if !canManageHouse(membership.Role) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	list, err := h.repos.ShoppingList().GetByHouseAndUID(r.Context(), houseID, listID)
	if err != nil {
		http.Error(w, "failed to load shopping list", http.StatusInternalServerError)
		return
	}
	if list == nil {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	switch chi.URLParam(r, "action") {
	case "add":
		if name := strings.TrimSpace(r.FormValue("name")); name != "" {
			var uid string
			uid, err = generateShoppingItemUID()
			if err == nil {
				_, err = h.repos.ShoppingItem().Create(r.Context(), houseID, listID, uid, name)
			}
		}
	case "check":
		itemID := strings.TrimSpace(r.FormValue("itemId"))
		if itemID == "" {
			http.Error(w, "item id is required", http.StatusBadRequest)
			return
		}
		var checkedAt *time.Time
		var checkedBy *int
		if r.FormValue("checked") == "true" {
			now := time.Now()
			checkedAt = &now
			checkedBy = &auth.UserID
		}
		err = h.repos.ShoppingItem().SetChecked(r.Context(), houseID, listID, itemID, checkedAt, checkedBy)
	case "clear":
		err = h.repos.ShoppingItem().ClearChecked(r.Context(), houseID, listID, time.Now())
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to update shopping list", http.StatusInternalServerError)
		return
	}
	if !isPartialRequest(r) {
		setActiveHouseCookie(w, houseID)
		redirectAfterPost(w, r, "/app")
		return
	}
	data, err := h.appShoppingListData(r.Context(), houseID, listID, true)
	if err != nil {
		http.Error(w, "failed to load shopping list items", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := webui.AppShoppingListCard(data).Render(r.Context(), w); err != nil {
		http.Error(w, "failed to render shopping list", http.StatusInternalServerError)
	}
}
