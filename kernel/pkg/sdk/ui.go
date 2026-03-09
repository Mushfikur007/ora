package sdk

// UIManager allows modules to declare UI extensions that the frontend
// renders in the main ERP interface.
//
// All extensions are collected during Init() and exposed via a REST endpoint
// that the frontend queries to build the navigation, pages, and dashboards.
//
// Usage:
//
//	ctx.UI().AddMenuItem(sdk.MenuItem{Label: "Inventory", Icon: "package", Path: "/inventory"})
//	ctx.UI().AddPage(sdk.Page{Path: "/inventory/products", Component: "ProductList", Title: "Products"})
type UIManager struct {
	menuItems  []MenuItem
	pages      []Page
	dashboards []Dashboard
	settings   []SettingsPage
	widgets    []Widget
}

func newUIManager() *UIManager {
	return &UIManager{}
}

// AddMenuItem registers a sidebar/navigation menu entry.
func (u *UIManager) AddMenuItem(item MenuItem) {
	u.menuItems = append(u.menuItems, item)
}

// AddPage registers a full-page UI component.
func (u *UIManager) AddPage(page Page) {
	u.pages = append(u.pages, page)
}

// AddDashboard registers a dashboard view.
func (u *UIManager) AddDashboard(dash Dashboard) {
	u.dashboards = append(u.dashboards, dash)
}

// AddSettingsPage registers a module settings page.
func (u *UIManager) AddSettingsPage(page SettingsPage) {
	u.settings = append(u.settings, page)
}

// AddWidget registers a reusable UI widget.
func (u *UIManager) AddWidget(widget Widget) {
	u.widgets = append(u.widgets, widget)
}

// Extensions returns all declared UI extensions as a single UIDef.
// This is serialized and served via /ui/extensions endpoint.
func (u *UIManager) Extensions() UIDef {
	return UIDef{
		MenuItems:  u.menuItems,
		Pages:      u.pages,
		Dashboards: u.dashboards,
		Settings:   u.settings,
		Widgets:    u.widgets,
	}
}
