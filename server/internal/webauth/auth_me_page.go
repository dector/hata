package webauth

import (
	"hata/internal/webui"
	"net/http"
)

func (h *Handler) MePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	auth, ok := AuthFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if h.repos == nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	memberships, err := h.repos.HouseRole().ListByUser(r.Context(), auth.UserID)
	if err != nil {
		http.Error(w, "failed to load houses", http.StatusInternalServerError)
		return
	}
	sortMemberships(memberships)
	headerHouses := make([]webui.AppHouseData, 0, len(memberships))
	for _, membership := range memberships {
		headerHouses = append(headerHouses, webui.AppHouseData{
			ID:          membership.HouseID,
			DisplayName: membership.DisplayName,
			Role:        membership.Role,
		})
	}
	activeHouseID := ""
	if membership := activeHouseFromRequest(r, memberships); membership != nil {
		activeHouseID = membership.HouseID
		setActiveHouseCookie(w, activeHouseID)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := webui.MePage(webui.MePageData{
		UserID:          auth.UserID,
		Username:        auth.Username,
		DisplayName:     displayNameFromAuth(auth),
		HasSessionToken: auth.Token != "",
		HeaderHouses:    headerHouses,
		ActiveHouseID:   activeHouseID,
	}).Render(r.Context(), w); err != nil {
		http.Error(w, "failed to render me page", http.StatusInternalServerError)
		return
	}
}
