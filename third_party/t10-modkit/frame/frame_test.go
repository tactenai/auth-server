package frame

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func homes() Homes {
	h := Homes{Console: &Link{URL: "http://console"}, Account: Link{URL: "http://auth/v1/account"}}
	h.Workbench = &struct {
		Tenants []Tenant `json:"tenants"`
	}{Tenants: []Tenant{
		{ID: "a", Name: "Acme", URL: "http://wb/t/a/", Apps: []App{{ID: "deals", Label: "Deals", LabelZH: "交易", URL: "http://deals/t/a/"}}},
		{ID: "b", Name: "Beta", URL: "http://wb/t/b/"},
	}}
	return h
}

func ids(places []Place) string {
	out := []string{}
	for _, p := range places {
		out = append(out, p.ID+"="+p.Label)
	}
	return strings.Join(out, ",")
}

func TestPlacesInEveryAppsOrder(t *testing.T) {
	h := homes()
	if got := ids(Places(h, "a", Console, true)); got != "workbench=Workbench,deals=交易,console=Platform console" {
		t.Errorf("one tenant: %s", got)
	}
	if got := ids(Places(h, "", Account, false)); got != "workbench:a=Acme,workbench:b=Beta,console=Platform console" {
		t.Errorf("no tenant, several: %s", got)
	}
	h.Console = nil
	h.Workbench.Tenants = h.Workbench.Tenants[:1]
	if got := ids(Places(h, "", Account, false)); got != "workbench=Workbench,deals=Deals" {
		t.Errorf("no tenant, one, no console: %s", got)
	}
	if got := Places(Homes{}, "", Account, false); len(got) != 0 {
		t.Errorf("nowhere: %v", got)
	}
}

func render(t *testing.T, name string, data any) string {
	t.Helper()
	set := template.Must(template.New("").Funcs(template.FuncMap{"t": func(s string) string { return s }}).Parse(Templates))
	var out strings.Builder
	if err := set.ExecuteTemplate(&out, name, data); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSwitcherOpensOtherPlaces(t *testing.T) {
	brand := Brand{Label: "Platform console", Href: "/"}
	got := render(t, "frame-switcher", Switcher{Brand: brand, Places: Places(homes(), "a", Console, false)})
	for _, want := range []string{
		`<a class="brand-logo" href="/" data-testid="rail-logo"><img class="logo" src="/frame/logo.png"`,
		`data-testid="app-switcher"`,
		`aria-label="Switch app: Platform console" title="Platform console"`,
		`href="http://wb/t/a/" data-testid="app-workbench"`,
		`href="http://deals/t/a/" data-testid="app-deals"`,
		`href="http://console" aria-current="page" data-testid="app-console"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("switcher lacks %s: %s", want, got)
		}
	}
	// Workbench, then the tenant's apps, then the console.
	if w, d, c := strings.Index(got, "app-workbench"), strings.Index(got, "app-deals"), strings.Index(got, "app-console"); !(w < d && d < c) {
		t.Errorf("order: %s", got)
	}
	if strings.Contains(got, "rail-apps") {
		t.Errorf("an Apps block: %s", got)
	}
}

func TestSwitcherListsEachTenantsWorkbench(t *testing.T) {
	got := render(t, "frame-switcher", Switcher{Brand: Brand{Label: "Account", Href: "/v1/account"}, Places: Places(homes(), "", Account, false)})
	for _, want := range []string{`data-testid="app-workbench:a"`, ">Acme<", `data-testid="app-workbench:b"`, ">Beta<", `data-testid="app-console"`} {
		if !strings.Contains(got, want) {
			t.Errorf("switcher lacks %s: %s", want, got)
		}
	}
}

func TestSwitcherDrawsAnInlineLogoWhenGivenOne(t *testing.T) {
	got := render(t, "frame-switcher", Switcher{Brand: Brand{Label: "Account", Href: "/v1/account"}, LogoURL: LogoDataURL})
	if !strings.Contains(got, `<img class="logo" src="data:image/png;base64,`) {
		t.Errorf("logo: %.200s", got)
	}
}

func TestSwitcherWithNowhereElseIsAPlainName(t *testing.T) {
	h := Homes{Console: &Link{URL: "http://console"}}
	got := render(t, "frame-switcher", Switcher{Brand: Brand{Label: "Platform console", Href: "/"}, Places: Places(h, "", Console, false)})
	if strings.Contains(got, "<details") || strings.Contains(got, "app-switcher") {
		t.Errorf("a menu with nowhere else to go: %s", got)
	}
	if !strings.Contains(got, `<span class="switcher plain" title="Platform console" data-testid="rail-name"><span class="switcher-name">Platform console</span></span>`) {
		t.Errorf("name: %s", got)
	}
}

func TestLogoHandlerServesTheLogo(t *testing.T) {
	rec := httptest.NewRecorder()
	LogoHandler(rec, httptest.NewRequest(http.MethodGet, LogoPath, nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), Logo) {
		t.Errorf("logo: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !bytes.HasPrefix(Logo, []byte("\x89PNG")) {
		t.Error("Logo isn't a PNG")
	}
	// The web kit draws the same mark, so moving between a React app and a page drawn here keeps it.
	web, err := os.ReadFile("../web/logo.png")
	if err != nil || !bytes.Equal(web, Logo) {
		t.Errorf("web/logo.png differs from frame/logo.png: %v", err)
	}
}

// The rail's top and its menus look the same in a React app and on a page drawn here,
// because both use the web kit's rail.css.
func TestRailCSSIsTheWebKits(t *testing.T) {
	web, err := os.ReadFile("../web/rail.css")
	if err != nil || !bytes.Equal(web, railCSS) {
		t.Errorf("web/rail.css differs from frame/rail.css (copy it over): %v", err)
	}
	if !bytes.HasPrefix(CSS, railCSS) || !bytes.HasSuffix(CSS, frameCSS) {
		t.Error("CSS isn't rail.css then frame.css")
	}
}

func TestAccountMenuRenders(t *testing.T) {
	set := template.Must(template.New("").Funcs(template.FuncMap{"t": func(s string) string { return s }}).Parse(Templates))
	var out strings.Builder
	menu := Menu{Name: "wei", Detail: "Acme", Theme: "dark", AccountURL: "http://auth/v1/account", SignOutAction: "/auth/logout"}
	if err := set.ExecuteTemplate(&out, "frame-account", menu); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="http://auth/v1/account"`, `action="/auth/logout"`, ">W<"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("menu lacks %s: %s", want, out.String())
		}
	}
	// Language and theme are chosen on the account page alone.
	for _, unwanted := range []string{`name="lang"`, `name="theme"`} {
		if strings.Contains(out.String(), unwanted) {
			t.Errorf("menu has %s: %s", unwanted, out.String())
		}
	}
}

func TestAccountLinkCarriesThePageToComeBackTo(t *testing.T) {
	if got := AccountLink("http://auth/v1/account", "http://console/tenants"); got != "http://auth/v1/account?return_to=http%3A%2F%2Fconsole%2Ftenants" {
		t.Error(got)
	}
	if got := AccountLink("http://auth/v1/account", ""); got != "http://auth/v1/account" {
		t.Error(got)
	}
}
