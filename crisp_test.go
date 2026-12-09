package crisp_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	crisp "github.com/jeffersongoncalves/laravel-go-crisp"
)

const id = "0f0e0d0c-1234-5678-9abc-def012345678"

func configured(identifyUsers bool) crisp.Settings {
	websiteID := id
	return crisp.Settings{WebsiteID: &websiteID, IdentifyUsers: identifyUsers}
}

func TestRendersTheLoaderAndIdentifiesTheVisitor(t *testing.T) {
	visitor := &crisp.Visitor{Name: "Ana </script>", Email: "ana@example.com"}
	html := string(crisp.Script(configured(true), visitor, "n"))
	for _, want := range []string{
		`window.CRISP_WEBSITE_ID = "` + id + `";`,
		`["set", "user:email", ["ana@example.com"]]`,
		`["set", "user:nickname", ["Ana `,
		"u003C/script",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
	if !strings.HasPrefix(html, `<script nonce="n">`) || strings.Contains(html, "Ana </script>") {
		t.Fatalf("unexpected html:\n%s", html)
	}

	if strings.Contains(string(crisp.Script(configured(false), visitor, "")), "user:email") {
		t.Fatal("identified with identify_users off")
	}
}

func TestRendersNothingWithoutAValidWebsiteID(t *testing.T) {
	if got := crisp.Script(crisp.Settings{}, nil, ""); got != "" {
		t.Fatalf("Script = %q", got)
	}
	bad := "not-a-uuid"
	if got := crisp.Script(crisp.Settings{WebsiteID: &bad}, nil, ""); got != "" {
		t.Fatalf("Script = %q", got)
	}
}

func TestRenderReadsTheStoredSettings(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()

	if html, err := crisp.Render(ctx, nil); err != nil || html != "" {
		t.Fatalf("Render = %q, %v", html, err)
	}
	if err := settings.Save(ctx, configured(false)); err != nil {
		t.Fatal(err)
	}
	html, err := crisp.Render(ctx, nil)
	if err != nil || !strings.Contains(string(html), id) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
