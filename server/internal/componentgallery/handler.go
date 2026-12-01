// Package componentgallery serves development-only component previews with demo data.
package componentgallery

import (
	"log"
	"net/http"

	"hata/internal/webui"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
)

type houseSelectorExample struct {
	description webui.ComponentGalleryExample
	houses      []webui.AppHouseData
	narrow      bool
}

var navigationGroups = []webui.ComponentGalleryNavigationGroup{
	{
		Name: "App shell",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "sidebar", Name: "Sidebar", Path: "/dev/components/sidebar"},
			{ID: "topbar", Name: "Topbar", Path: "/dev/components/topbar"},
			{ID: "screen-header", Name: "ScreenHeader", Path: "/dev/components/screen-header"},
		},
	},
	{
		Name: "Navigation",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "house-selector", Name: "HouseSelector", Path: "/dev/components/house-selector"},
			{ID: "account-link", Name: "AccountLink", Path: "/dev/components/account-link"},
			{ID: "section-navigation", Name: "SectionNavigation", Path: "/dev/components/section-navigation"},
		},
	},
	{
		Name: "Devices",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "device-card", Name: "DeviceCard", Path: "/dev/components/device-card"},
			{ID: "light-dialog", Name: "LightDialog", Path: "/dev/components/light-dialog"},
		},
	},
	{
		Name: "Management",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "management-device-card", Name: "ManagementDeviceCard", Path: "/dev/components/management-device-card"},
			{ID: "device-details-panel", Name: "DeviceDetailsPanel", Path: "/dev/components/device-details-panel"},
			{ID: "device-status-filters", Name: "DeviceStatusFilters", Path: "/dev/components/device-status-filters"},
			{ID: "discovery-networks", Name: "DiscoveryNetworks", Path: "/dev/components/discovery-networks"},
			{ID: "discovery-results", Name: "DiscoveryResults", Path: "/dev/components/discovery-results"},
		},
	},
	{
		Name: "Feedback",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "status-message", Name: "StatusMessage", Path: "/dev/components/status-message"},
		},
	},
	{
		Name: "Account",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "profile-card", Name: "ProfileCard", Path: "/dev/components/profile-card"},
			{ID: "home-memberships-card", Name: "HomeMembershipsCard", Path: "/dev/components/home-memberships-card"},
			{ID: "preference-row", Name: "PreferenceRow", Path: "/dev/components/preference-row"},
			{ID: "settings-card", Name: "SettingsCard", Path: "/dev/components/settings-card"},
		},
	},
	{
		Name: "Shopping",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "shopping-list-header", Name: "ShoppingListHeader", Path: "/dev/components/shopping-list-header"},
			{ID: "shopping-add-item-form", Name: "ShoppingAddItemForm", Path: "/dev/components/shopping-add-item-form"},
			{ID: "shopping-item-row", Name: "ShoppingItemRow", Path: "/dev/components/shopping-item-row"},
		},
	},
	{
		Name: "Dashboard",
		Items: []webui.ComponentGalleryNavigationItem{
			{ID: "weather-card", Name: "WeatherCard", Path: "/dev/components/weather-card"},
			{ID: "shopping-list-card", Name: "ShoppingListCard", Path: "/dev/components/shopping-list-card"},
			{ID: "rooms-card", Name: "RoomsCard", Path: "/dev/components/rooms-card"},
		},
	},
}

var houseSelectorExamples = []houseSelectorExample{
	{
		description: webui.ComponentGalleryExample{ID: "single", Name: "One house", Description: "A single home, with its current selection and management link."},
		houses: []webui.AppHouseData{
			{ID: "demo-home", DisplayName: "Home", Role: "owner"},
		},
	},
	{
		description: webui.ComponentGalleryExample{ID: "multiple", Name: "Multiple houses", Description: "Switch between demo homes. The checkmark follows the active selection."},
		houses: []webui.AppHouseData{
			{ID: "demo-home", DisplayName: "Home", Role: "owner"},
			{ID: "demo-cabin", DisplayName: "Cabin", Role: "member"},
			{ID: "demo-studio", DisplayName: "Studio", Role: "owner"},
		},
	},
	{
		description: webui.ComponentGalleryExample{ID: "long-names", Name: "Long names · narrow container", Description: "An 11.25rem trigger with long labels: truncation, wrapping, and dropdown positioning."},
		houses: []webui.AppHouseData{
			{ID: "demo-long-home", DisplayName: "Our family home with a very long household name", Role: "owner"},
			{ID: "demo-long-cabin", DisplayName: "The countryside cabin shared with friends and family", Role: "member"},
		},
		narrow: true,
	},
}

// RegisterRoutes must only be called inside the server's development-mode gate.
func RegisterRoutes(r chi.Router) {
	r.Get("/dev/components", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dev/components/house-selector", http.StatusFound)
	})
	r.Get("/dev/components/{component}", componentPage)
	r.Get("/dev/components/{component}/{example}", componentPreview)
}

func componentPage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "component")
	for _, group := range navigationGroups {
		for _, item := range group.Items {
			if item.ID != id {
				continue
			}
			examples := webui.GalleryComponentExamples(id)
			if id == "house-selector" {
				for _, example := range houseSelectorExamples {
					examples = append(examples, example.description)
				}
			}
			render(w, r, webui.ComponentGalleryPage(id, item.Name, examples, navigationGroups))
			return
		}
	}
	http.NotFound(w, r)
}

func componentPreview(w http.ResponseWriter, r *http.Request) {
	// Apply isolation even when a preview is opened outside its sandboxed iframe.
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts; form-action 'none'; base-uri 'none'; connect-src 'none'")
	id := chi.URLParam(r, "component")
	if id == "house-selector" {
		houseSelectorPreview(w, r)
		return
	}
	component := webui.GalleryComponentPreview(id, chi.URLParam(r, "example"))
	if component == nil {
		http.NotFound(w, r)
		return
	}
	render(w, r, component)
}

func houseSelectorPreview(w http.ResponseWriter, r *http.Request) {
	for _, example := range houseSelectorExamples {
		if example.description.ID != chi.URLParam(r, "example") {
			continue
		}
		activeHouseID := example.houses[0].ID
		for _, house := range example.houses {
			if house.ID == r.URL.Query().Get("house") {
				activeHouseID = house.ID
				break
			}
		}
		render(w, r, webui.HouseSelectorPreview(webui.HouseSelectorPreviewData{
			Example:       example.description,
			Houses:        example.houses,
			ActiveHouseID: activeHouseID,
			Narrow:        example.narrow,
		}))
		return
	}
	http.NotFound(w, r)
}

func render(w http.ResponseWriter, r *http.Request, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := component.Render(r.Context(), w); err != nil {
		log.Printf("rendering component gallery: %v", err)
	}
}
