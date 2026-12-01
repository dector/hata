package webui

import (
	"time"

	"github.com/a-h/templ"
)

// GalleryComponentExamples lists the isolated states available for a component.
func GalleryComponentExamples(componentID string) []ComponentGalleryExample {
	var examples []ComponentGalleryExample
	add := func(id, name, description string) {
		examples = append(examples, ComponentGalleryExample{ID: id, Name: name, Description: description})
	}
	switch componentID {
	case "sidebar":
		add("expanded", "Expanded", "Desktop sidebar with Home active. Collapse and expand locally.")
		add("collapsed", "Collapsed", "Icon-only desktop sidebar; expand to reveal labels.")
		add("shopping", "Shopping active", "Shopping List is the current page.")
		add("settings", "Settings active", "House settings is the current page.")
		add("no-house", "No house selected", "Only Home and account settings are available.")
		add("mobile", "Mobile", "Compact brand and settings link; desktop navigation is hidden.")
	case "topbar":
		add("desktop", "Desktop", "House selector, section navigation, and account link together.")
		add("mobile", "Mobile", "House and account controls above the section navigation.")
		add("long-names", "Long names", "Long house and account names in the desktop layout.")
		add("mobile-long-names", "Mobile · long names", "Long labels in a phone-width viewport.")
		add("no-navigation", "Without section navigation", "House and account controls without center tabs.")
	case "screen-header":
		add("title-subtitle", "Title and subtitle", "Page heading and supporting text using the shared production header.")
		add("title-only", "Title only", "An empty subtitle preserves the production header markup.")
		add("long-text", "Long title and subtitle", "Long page heading and supporting text wrapping without truncation.")
		add("narrow", "Narrow", "Long title and subtitle in a compact container and phone-width viewport.")
	case "device-card":
		add("on", "Light on", "Online light with brightness controls.")
		add("off", "Light off", "Online light switched off.")
		add("offline", "Offline", "Unavailable light with disabled brightness.")
		add("unknown", "Unknown state", "Online light without a known state.")
		add("error", "Toggle error", "A failed toggle leaves the previous state visible.")
		add("long-name", "Long name", "A long device label in a compact card.")
	case "management-device-card":
		add("on", "Light on", "Online light with local power, brightness, and color controls.")
		add("off", "Light off", "Online light switched off.")
		add("offline", "Offline", "Unavailable light with disabled controls.")
		add("non-light", "Non-light device", "Device without supported controls.")
		add("long-name", "Long name", "Long device and integration labels wrapping in the card.")
		add("actions", "Admin actions", "Open action menu with Info, Rename, and Remove; actions stay local.")
		add("member", "Member permissions", "Info only in the action menu; device controls retain current member behavior.")
		add("narrow", "Narrow", "Management card in a compact container.")
	case "device-status-filters":
		add("mixed", "Mixed devices", "All devices, including an online light on, a light off, an offline light, and an unknown-state sensor.")
		add("on", "On selected", "Only online devices switched on are shown.")
		add("offline", "Offline selected", "Only offline devices are shown, even when their last state was on.")
		add("no-matches", "No matching results", "On selected with only off and offline devices; switch to All to recover.")
		add("empty", "Empty device list", "Zero counts and the house empty message.")
		add("narrow", "Narrow", "Wrapping filters and a local device list in a compact container.")
	case "device-details-panel":
		add("online", "Online light", "Identity, current light state, and formatted integration metadata.")
		add("off", "Light off", "Online light switched off.")
		add("offline", "Offline", "Unavailable light retains its last known readings.")
		add("missing", "Missing optional values", "Unknown state, IP, brightness, and color preset; no stored metadata.")
		add("non-light", "Non-light device", "Unsupported light omits brightness and color facts; raw integration metadata is preserved.")
		add("long-text", "Long text", "Long identity, integration, and metadata values wrap without truncation.")
		add("narrow", "Narrow", "Long values in a compact container.")
	case "discovery-results":
		add("scanning", "Scanning", "Live scan status with a device found so far.")
		add("found", "Found devices", "Add, rename, reset, update an IP, and already-added states; actions stay local.")
		add("empty", "Completed · empty", "A completed scan with no devices found.")
		add("error", "Interrupted scan", "An interrupted scan retains devices found so far.")
		add("member", "Read-only results", "Discovery payload without add or update URLs offers no management forms.")
		add("long-text", "Long labels", "Long device names, integration labels, and changed-IP messages wrap.")
		add("narrow", "Narrow", "Long discovery labels and the name editor in a compact container.")
	case "discovery-networks":
		add("built-in", "Built-in networks", "Configured built-in ranges with no custom networks; expand the panel to inspect them.")
		add("server-local", "Server-local fallback", "No built-in ranges configured; discovery uses server local networks, even with custom ranges present.")
		add("custom", "Custom networks", "Labeled and unlabeled custom ranges; add and remove demo networks locally.")
		add("empty", "Empty custom list", "Server-local fallback and no custom ranges; adding a demo network stays local.")
		add("member", "Read-only member", "Built-in and custom ranges without add or remove controls.")
		add("long-text", "Long text", "Long custom labels and IPv6 ranges wrapping in the panel.")
		add("narrow", "Narrow", "Long labels, ranges, and the add form in a compact container.")
	case "weather-card":
		add("full", "Full weather", "All supported readings, including high, low and air quality.")
		add("missing", "Missing readings", "Unavailable location and optional readings.")
		add("stale", "Stale weather", "Previously fetched readings with an old update time.")
		add("long-location", "Long location", "A long location label wrapping in the card.")
	case "shopping-list-header":
		add("empty", "Empty", "Zero items and no clear action.")
		add("mixed", "Mixed progress", "Items to buy and completed items; clearing stays local.")
		add("all-completed", "All completed", "Nothing left to buy; completed items can be cleared locally.")
		add("read-only", "Read only", "Progress remains visible without a clear action.")
		add("long-text", "Long text", "Long list and household names wrap without truncation.")
		add("narrow", "Narrow", "Long names and progress in a phone-width viewport.")
	case "shopping-add-item-form":
		add("empty", "Empty", "Blank item name and quantity one; native validation and local-only submission.")
		add("long-text", "Long text", "Long grocery item name in the real text input.")
		add("narrow", "Narrow", "Long item name and add controls in a phone-width viewport.")
		add("read-only", "Read only", "Members without management permission have no add-item form.")
	case "shopping-item-row":
		add("unchecked", "Unchecked", "Editable item with local quantity, check, rename, and remove actions.")
		add("checked", "Checked", "Completed item with local check and Undo actions.")
		add("read-only", "Read only", "Unchecked item without management forms.")
		add("read-only-checked", "Read only · checked", "Completed item without management forms.")
		add("long-name", "Long name", "Long item name wrapping without changing the controls.")
		add("narrow", "Narrow", "Long item name and actions in a phone-width viewport.")
		add("error", "Quantity save error", "Simulated failed quantity save restores the previous quantity and reports the production message.")
		add("unconfirmed", "Quantity recovery error", "Unconfirmed quantity leaves quantity controls blocked until reload.")
	case "shopping-list-card":
		add("empty", "Empty", "Editable list with no items.")
		add("mixed", "Mixed items", "Checked and unchecked items; changes stay local.")
		add("read-only", "Read only", "No add or clear controls; checkboxes are disabled.")
		add("long-items", "Long items", "Long item names wrapping across lines.")
		add("view-all", "View all", "Four visible items from a larger list.")
	case "account-link":
		add("short", "Short name", "Compact account label.")
		add("long", "Long name", "Account name truncation at desktop widths.")
		add("narrow", "Narrow", "Constrained account link; mobile viewports show the icon only.")
	case "section-navigation":
		add("overview", "Overview active", "Overview is the current tab.")
		add("devices", "Devices active", "Devices is the current tab.")
		add("mobile", "Mobile visible", "Navigation remains visible on small viewports.")
		add("narrow", "Narrow", "Navigation in a constrained, horizontally scrollable area.")
	case "light-dialog":
		add("brightness", "Brightness", "Native modal with local brightness and state controls.")
		add("presets", "Color presets", "Preset selection stays inside the preview.")
		add("long-name", "Long name", "Modal title wrapping and scrolling in a short frame.")
	case "profile-card":
		add("normal", "Normal", "Account identity with the active home's role and disabled Edit Profile action.")
		add("long-text", "Long text", "Long display name, username, and role wrapping in the card.")
		add("no-role", "No active house or role", "Account identity without an active home role badge.")
		add("narrow", "Narrow", "Long account labels in a compact container; Edit Profile remains disabled.")
	case "home-memberships-card":
		add("empty", "Empty", "No linked homes; Invite Member remains disabled.")
		add("active", "Active membership", "Linked homes with owner and member roles and the active home badge.")
		add("long-text", "Long text", "Long home names and role labels wrapping in the card.")
		add("narrow", "Narrow", "Long membership labels in a compact container; links stay local.")
	case "status-message":
		add("success", "Success", "Device reload confirmation with the production status role and banner styling.")
		add("error", "Error", "Device reload failure with the production alert role and plain error styling.")
		add("long-text", "Long text", "Long status and error messages wrap without truncation.")
		add("narrow", "Narrow", "Long status and error messages in a compact container.")
	case "settings-card":
		add("security", "Security", "Account protection card with unavailable switches and password action.")
		add("notifications", "Notifications", "Notification preferences card with disabled switches and report frequency.")
		add("appearance", "Appearance", "Display preferences card with disabled selects and the current app theme.")
		add("long-heading", "Long heading", "Long heading and description wrap independently of the account page.")
		add("narrow", "Narrow", "Long heading and disabled security preferences in a compact container.")
	case "preference-row":
		add("switch", "Unavailable switch", "Unknown security preference with a disabled switch.")
		add("select", "Unavailable select", "Unknown display preference with a disabled select.")
		add("action", "Unavailable action", "Password management action remains disabled.")
		add("long-text", "Long text", "Long preference labels and descriptions wrap; values remain unknown.")
		add("narrow", "Narrow", "Long text and a disabled action in a compact container.")
	case "rooms-card":
		add("normal", "Empty rooms", "The current real Rooms card is an empty placeholder.")
		add("narrow", "Narrow empty rooms", "The same placeholder at a narrow width.")
	}
	return examples
}

// GalleryComponentPreview returns a complete demo document, or nil for unknown IDs.
func GalleryComponentPreview(componentID, exampleID string) templ.Component {
	for _, example := range GalleryComponentExamples(componentID) {
		if example.ID == exampleID {
			return galleryComponentPreview(componentID, example)
		}
	}
	return nil
}

func galleryDemoShell(exampleID string) AppLayoutData {
	data := AppLayoutData{
		DisplayName: "Alex", ActiveHouseID: "demo-home",
		HeaderHouses: []AppHouseData{
			{ID: "demo-home", DisplayName: "Home", Role: "owner"},
			{ID: "demo-cabin", DisplayName: "Cabin", Role: "member"},
		},
		SelectorReturnPath: "#demo-house", ActiveNavigation: AppLayoutNavigationApp,
		SectionNavigation: appSectionNavigation(galleryDemoSections("overview"), true),
	}
	switch exampleID {
	case "shopping":
		data.ActiveNavigation = AppLayoutNavigationShopping
	case "settings":
		data.ActiveNavigation = AppLayoutNavigationSettings
	case "no-house":
		data.ActiveHouseID = ""
		data.HeaderHouses = nil
	case "long-names", "mobile-long-names":
		data.DisplayName = "Alexandra Montgomery-Wellington"
		data.HeaderHouses[0].DisplayName = "Our family home with a very long household name"
	case "no-navigation":
		data.SectionNavigation = nil
	}
	return data
}

func galleryDemoDevice(exampleID string) AppDeviceData {
	brightness, preset := 65, "warm"
	device := AppDeviceData{
		HouseID: "demo", ID: "light", Name: "Reading light", State: "on", Availability: "online", IsLight: true,
		DetailsURL: "#demo-device", ToggleURL: "#demo-toggle", StateURL: "#demo-state", LightURL: "#demo-light",
		LightBrightness: &brightness, LightColorPreset: &preset,
		LightPresets: []LightPresetData{{ID: "warm", Label: "Warm white", Hex: "#ffd39a"}, {ID: "cool", Label: "Cool white", Hex: "#d8ecff"}, {ID: "rose", Label: "Rose", Hex: "#f19aad"}, {ID: "blue", Label: "Blue", Hex: "#8ab4f8"}},
	}
	switch exampleID {
	case "brightness":
		brightness = 20
	case "presets":
		preset = "cool"
	case "off":
		device.State = "off"
	case "offline":
		device.Availability = "offline"
	case "unknown":
		device.State = "unknown"
	case "error":
		device.ToggleError = "The light did not respond. Try again."
	case "long-name":
		device.Name = "Living room reading light beside the very long bookcase and the upstairs landing"
	}
	return device
}

func galleryDemoDeviceDetails(exampleID string) (AppDeviceData, AppHouseData) {
	device := galleryDemoManagementDevice(exampleID)
	house := AppHouseData{ID: "demo", DisplayName: "Family home", Role: "owner"}
	device.IntegrationData = `{"mac":"00:00:5e:00:53:01","model":"Demo light","firmware":"1.2.3"}`
	switch exampleID {
	case "missing":
		device.State = "unknown"
		device.IntegrationIP = ""
		device.IntegrationData = ""
		device.LightBrightness = nil
		device.LightColorPreset = nil
	case "non-light":
		device.IntegrationData = "Unstructured integration information"
	case "long-text", "narrow":
		device.Name = "Family room reading light beside the upstairs garden workshop window <WiZ>"
		device.ID = "device-with-a-very-long-unbroken-identifier-for-the-upstairs-garden-workshop"
		device.IntegrationID = "local-network-integration-with-a-very-long-unbroken-identifier"
		device.IntegrationIP = "2001:db8:1234:5678:90ab:cdef:1234:5678"
		device.IntegrationData = `{"model":"Light-with-a-very-long-unbroken-model-identifier-for-the-garden-workshop","description":"Family room reading light beside the upstairs garden workshop window <WiZ>"}`
		house.DisplayName = "Family home and upstairs garden workshop overlooking the neighborhood"
	}
	return device, house
}

func galleryDemoManagementDevice(exampleID string) AppDeviceData {
	device := galleryDemoDevice(exampleID)
	device.IntegrationID = "wiz"
	device.IntegrationIP = "192.0.2.42"
	if exampleID == "non-light" {
		device.Name = "Living room sensor"
		device.IsLight = false
		device.State = "unknown"
	}
	if exampleID == "long-name" {
		device.IntegrationID = "integration-with-a-very-long-identifier-for-the-upstairs-landing"
	}
	return device
}

func galleryDemoStatusDevices(exampleID string) []AppDeviceData {
	if exampleID == "empty" {
		return nil
	}
	states := []string{"on", "off", "offline", "non-light"}
	if exampleID == "no-matches" {
		states = []string{"off", "offline"}
	}
	devices := make([]AppDeviceData, 0, len(states))
	for _, state := range states {
		device := galleryDemoManagementDevice(state)
		device.ID = state
		switch state {
		case "on":
			device.Name = "Reading light · on"
		case "off":
			device.Name = "Desk light · off"
		case "offline":
			device.Name = "Porch light · offline (last on)"
		}
		devices = append(devices, device)
	}
	return devices
}

func galleryDemoStatusFilter(exampleID string) string {
	switch exampleID {
	case "on", "no-matches":
		return "on"
	case "offline":
		return "offline"
	default:
		return "all"
	}
}

func galleryDemoWeather(exampleID string) AppWeatherData {
	now := time.Now()
	feels, high, low, humidity, wind, aqi := 20.0, 24.0, 14.0, 62.0, 12.0, 18.0
	sunrise, sunset := "06:12", "20:34"
	weather := AppWeatherData{
		HouseID: "demo", RefreshURL: "#demo-refresh", Status: "ok", LocationLabel: "Kyiv", Temperature: 22,
		TemperatureUnit: "°C", ConditionText: "Partly cloudy", ConditionIcon: "partly_cloudy",
		FeelsLike: &feels, TemperatureHigh: &high, TemperatureLow: &low, HumidityPercent: &humidity,
		WindSpeed: &wind, WindSpeedUnit: "km/h", EuropeanAQI: &aqi, Sunrise: &sunrise, Sunset: &sunset, UpdatedAt: now,
	}
	switch exampleID {
	case "missing":
		weather = AppWeatherData{HouseID: "demo", RefreshURL: "#demo-refresh", Status: "unavailable", TemperatureUnit: "°C"}
	case "stale":
		weather.Status = "stale"
		weather.UpdatedAt = now.Add(-48 * time.Hour)
	case "long-location":
		weather.LocationLabel = "Saint-Rémy-en-Bouzemont-Saint-Genest-et-Isson, Grand Est, France"
	}
	return weather
}

func galleryDemoShoppingHeader(exampleID string) ShoppingListHeaderData {
	data := ShoppingListHeaderData{
		Name: "Shopping List", HouseName: "Home", HouseID: "demo-home",
		PageURL: "#demo-shopping-list", ToBuyCount: 3, CompletedCount: 2, CanManageHouse: true,
	}
	switch exampleID {
	case "empty":
		data.ToBuyCount, data.CompletedCount = 0, 0
	case "all-completed":
		data.ToBuyCount = 0
	case "read-only":
		data.CanManageHouse = false
	case "long-text", "narrow":
		data.Name = "Family picnic and upstairs-garden-workshop-with-a-very-long-unbroken-shopping-list-name"
		data.HouseName = "Montgomery-Wellington family home and upstairs-garden-workshop-with-a-very-long-household-name"
	}
	return data
}

func galleryDemoShopping(exampleID string) AppShoppingListData {
	list := AppShoppingListData{ID: "demo-list", HouseID: "demo", CanManageHouse: exampleID != "read-only"}
	if exampleID == "empty" {
		return list
	}
	list.Items = []ShoppingItemData{{ID: "milk", Name: "Milk"}, {ID: "bread", Name: "Bread", Checked: true}, {ID: "apples", Name: "Apples"}, {ID: "tea", Name: "Tea", Checked: true}}
	list.Total, list.Completed = 4, 2
	if exampleID == "long-items" {
		list.Items[0].Name = "Unsweetened oat milk with extra calcium for everyone's morning coffee"
		list.Items[1].Name = "Fresh wholegrain sourdough bread from the little bakery around the corner"
	}
	if exampleID == "view-all" {
		list.Total = 9
	}
	return list
}

func galleryDemoProfile(exampleID string) ProfileCardData {
	profile := ProfileCardData{DisplayName: "Alex Morgan", Username: "alex", Role: "owner"}
	switch exampleID {
	case "long-text", "narrow":
		profile.DisplayName = "Alexandra Montgomery-Wellington"
		profile.Username = "alexandra.montgomery.wellington.with.a.long.account.name"
		profile.Role = "Household administrator with a long role label"
	case "no-role":
		profile.Role = ""
	}
	return profile
}

func galleryDemoHomeMemberships(exampleID string) HomeMembershipsCardData {
	if exampleID == "empty" {
		return HomeMembershipsCardData{}
	}
	card := HomeMembershipsCardData{Memberships: []HomeMembershipData{
		{DisplayName: "Home", Role: "owner", ManageURL: "#demo-home", Active: true},
		{DisplayName: "Cabin", Role: "member", ManageURL: "#demo-cabin"},
	}}
	if exampleID == "long-text" || exampleID == "narrow" {
		card.Memberships[0].DisplayName = "Our family home with a very long household name and upstairs apartment"
		card.Memberships[0].Role = "Household administrator with a long role label"
		card.Memberships[1].DisplayName = "A-very-long-unbroken-household-name-for-the-countryside-cabin"
	}
	return card
}

func galleryDemoDiscoveryNetworks(exampleID string) DiscoveryNetworksData {
	data := DiscoveryNetworksData{
		HouseID:                  "demo-home",
		DefaultDiscoveryNetworks: []string{"192.0.2.0/24", "198.51.100.0/24"},
		DiscoveryNetworks: []HouseDiscoveryNetworkData{
			{ID: 1, CIDR: "203.0.113.0/24", Label: "Garden WiFi"},
			{ID: 2, CIDR: "2001:db8:1::/64"},
		},
		CanManageHouse: exampleID != "member",
	}
	switch exampleID {
	case "built-in":
		data.DiscoveryNetworks = nil
	case "server-local":
		data.DefaultDiscoveryNetworks = nil
	case "empty":
		data.DefaultDiscoveryNetworks = nil
		data.DiscoveryNetworks = nil
	case "long-text", "narrow":
		data.DiscoveryNetworks[0].Label = "Upstairs family apartment and garden workshop wireless network"
		data.DiscoveryNetworks[1].Label = "A-very-long-unbroken-custom-network-label-for-the-countryside-cabin"
		data.DiscoveryNetworks[1].CIDR = "2001:db8:1234:5678:abcd:ef01:2345:6789/128"
	}
	return data
}

func galleryDemoSections(exampleID string) []appSectionLink {
	return []appSectionLink{
		{Label: "Overview", Path: "#overview", Active: exampleID != "devices"},
		{Label: "Devices", Path: "#devices", Active: exampleID == "devices"},
	}
}
