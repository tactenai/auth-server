// Package frame is the frame of every t10 web page that's drawn on the server, such as
// the platform console and the account page: the rail's top (the logo, and the app's
// name, which opens the app switcher) and the account menu. React apps draw the same
// from the web kit's frame.tsx. Both take the switcher's places from the auth service's
// homes, so a person finds the same places on every page, and neither names a
// business app.
//
// A page parses Templates into its own template set, which must have a `t` function
// that translates English, serves CSS (after its own tokens), serves LogoHandler at
// LogoPath (or gives the switcher LogoDataURL), and sets data-theme on <html> from
// Menu.Theme.
package frame

import (
	_ "embed"
	"encoding/base64"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Templates defines "frame-switcher", "frame-account" and "frame-icon".
//
//go:embed frame.html
var Templates string

// CSS is the rail's top, the app switcher and the account menu, in the web kit's tokens:
// rail.css, the web kit's own rules for the rail's top and its menus (a copy of
// web/rail.css, which a test holds equal), then frame.css, what a page drawn on the
// server adds for its markup.
var CSS = append(append(append([]byte{}, railCSS...), '\n'), frameCSS...)

//go:embed rail.css
var railCSS []byte

//go:embed frame.css
var frameCSS []byte

// Logo is the t10 mark every app shows, the same file as the web kit's logo.png.
//
//go:embed logo.png
var Logo []byte

// LogoPath is where every page drawn with the frame serves Logo. The switcher's
// template names it, so a page mounts LogoHandler there.
const LogoPath = "/frame/logo.png"

// LogoDataURL is Logo inline, for a page whose policy allows images only as data:
// URLs, such as auth-server's. Give it as Switcher.LogoURL there.
var LogoDataURL = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(Logo))

// LogoHandler serves Logo, cached for a day: it changes only with a new release.
func LogoHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(Logo)
}

// IDs of the places that aren't business apps.
const (
	Workbench = "workbench"
	Console   = "console"
	Account   = "account"
)

// Homes is the auth service's GET /v1/me/homes: everywhere this person can go.
type Homes struct {
	Workbench *struct {
		Tenants []Tenant `json:"tenants"`
	} `json:"workbench,omitempty"`
	Console *Link `json:"console,omitempty"`
	Account Link  `json:"account"`
}

// Tenant is one of this person's workspaces, with its Workbench and its apps.
type Tenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
	URL  string `json:"url"`
	Apps []App  `json:"apps"`
}

// App is a business app this person can use in a tenant.
type App struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	LabelZH string `json:"label_zh"`
	URL     string `json:"url"`
}

// Link is an address.
type Link struct {
	URL string `json:"url"`
}

// Place is one entry in the app switcher.
type Place struct {
	ID, Label, Href string
	// Icon is "workbench", "app" or "console".
	Icon    string
	Current bool
}

// Places is the app switcher's list, in the order every app shows it: Workbench, the tenant's
// apps, then the platform console for a platform admin. On a page that belongs to no
// tenant, a person in one sees that tenant's places; a person in several sees each
// tenant's Workbench, named by the tenant, where their apps are one step away.
// current marks the page's own entry.
func Places(h Homes, tenant, current string, zh bool) []Place {
	places := []Place{}
	var tenants []Tenant
	if h.Workbench != nil {
		tenants = h.Workbench.Tenants
	}
	if tenant != "" {
		var here []Tenant
		for _, t := range tenants {
			if t.ID == tenant {
				here = append(here, t)
			}
		}
		tenants = here
	}
	switch {
	case len(tenants) == 1:
		t := tenants[0]
		places = append(places, Place{ID: Workbench, Label: "Workbench", Href: t.URL, Icon: "workbench", Current: current == Workbench})
		for _, a := range t.Apps {
			label := a.Label
			if zh && a.LabelZH != "" {
				label = a.LabelZH
			}
			places = append(places, Place{ID: a.ID, Label: label, Href: a.URL, Icon: "app", Current: current == a.ID})
		}
	case len(tenants) > 1:
		for _, t := range tenants {
			places = append(places, Place{ID: Workbench + ":" + t.ID, Label: t.Name, Href: t.URL, Icon: "workbench"})
		}
	}
	if h.Console != nil && h.Console.URL != "" {
		places = append(places, Place{ID: Console, Label: "Platform console", Href: h.Console.URL, Icon: "console", Current: current == Console})
	}
	return places
}

// Brand is the app a page belongs to: its name, in English (the template translates
// it), and its home, where the logo links.
type Brand struct {
	Label, Href string
}

// Switcher is the top of the rail: the logo, then the app's name, which opens a menu
// of Places when there is somewhere else to go.
type Switcher struct {
	Brand  Brand
	Places []Place
	// LogoURL is where the logo is drawn from, LogoPath when empty.
	LogoURL template.URL
}

// LogoSrc is the logo's address for the template.
func (s Switcher) LogoSrc() template.URL {
	if s.LogoURL != "" {
		return s.LogoURL
	}
	return LogoPath
}

// Others reports whether there is a place besides the current one, so the name opens
// a menu. With none, the name is plain.
func (s Switcher) Others() bool {
	for _, p := range s.Places {
		if !p.Current {
			return true
		}
	}
	return false
}

// Menu is what the account menu shows and where its forms go. Every action is a
// path on the page's own site. Language and theme are chosen on the account page
// alone, so the menu offers neither.
type Menu struct {
	// Name is who's signed in, and Detail where: a tenant, or the platform.
	Name, Detail string
	// Theme is "system", "light" or "dark", the page's data-theme.
	Theme string
	// AccountURL is the account page; empty on the account page itself.
	AccountURL string
	// SignOutAction ends every t10 app in this browser.
	SignOutAction string
}

// Initial is the letter on the avatar.
func (m Menu) Initial() string {
	r, _ := utf8.DecodeRuneInString(strings.TrimSpace(m.Name))
	if r == utf8.RuneError {
		return "?"
	}
	return strings.ToUpper(string(r))
}

// ValidTheme is a theme the frame knows.
func ValidTheme(theme string) bool {
	return theme == "system" || theme == "light" || theme == "dark"
}

// AccountLink is the account page with the page to come back to, so it can offer
// "Back to" the app it was opened from. The account page checks the address.
func AccountLink(account, back string) string {
	if account == "" || back == "" {
		return account
	}
	u, err := url.Parse(account)
	if err != nil {
		return account
	}
	q := u.Query()
	q.Set("return_to", back)
	u.RawQuery = q.Encode()
	return u.String()
}
