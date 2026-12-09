// Package crisp renders the Crisp live chat for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same crisp group as the PHP package.
// [Render] returns the HTML for your layout.
package crisp

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the crisp settings group.
type Settings struct {
	// WebsiteID is the Crisp website ID (a UUID). Anything else = no script.
	WebsiteID *string `json:"website_id"`
	// IdentifyUsers sends the signed-in user's name and email to the chat.
	IdentifyUsers bool `json:"identify_users"`
	// OnlyWhenOpen is kept for the PHP app (laravel-open-hours); the Go module always renders.
	OnlyWhenOpen bool `json:"only_when_open"`
}

// Group is the settings group, shared with the PHP package.
func (Settings) Group() string { return "crisp" }

// IsConfigured reports whether the website ID is a UUID.
func (s Settings) IsConfigured() bool {
	if s.WebsiteID == nil {
		return false
	}
	parts := strings.Split(*s.WebsiteID, "-")
	sizes := []int{8, 4, 4, 4, 12}
	if len(parts) != len(sizes) {
		return false
	}
	for i, part := range parts {
		if len(part) != sizes[i] || strings.Trim(part, "0123456789abcdefABCDEF") != "" {
			return false
		}
	}
	return true
}

// Visitor is the signed-in user sent to the chat when IdentifyUsers is on.
type Visitor struct {
	Name  string
	Email string
}

// Script returns the Crisp chat loader, or "" without a valid website ID. nonce "" = no nonce.
func Script(s Settings, visitor *Visitor, nonce string) template.HTML {
	if !s.IsConfigured() {
		return ""
	}
	identify := ""
	if visitor != nil && s.IdentifyUsers {
		for _, field := range [][2]string{{"user:email", visitor.Email}, {"user:nickname", visitor.Name}} {
			if strings.TrimSpace(field[1]) != "" {
				identify += fmt.Sprintf("\n    window.$crisp.push([\"set\", \"%s\", [%s]]);", field[0], js(field[1]))
			}
		}
	}
	return template.HTML(fmt.Sprintf(`<script%s>
    window.$crisp = [];
    window.CRISP_WEBSITE_ID = %s;%s
    (function () {
        var d = document, s = d.createElement("script");
        s.src = "https://client.crisp.chat/l.js";
        s.async = 1;
        d.getElementsByTagName("head")[0].appendChild(s);
    })();
</script>`, nonceAttribute(nonce), js(*s.WebsiteID), identify))
}

// Render returns [Script] with the stored settings and the request's CSP nonce. Pass the
// signed-in user, or nil. It fails when the settings can't be read.
func Render(ctx context.Context, visitor *Visitor) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, visitor, vite.CSPNonce(ctx)), nil
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + escaper.Replace(nonce) + `"`
}

// js returns value as JSON safe inside a <script>, like Laravel's Js::from.
func js(value any) string {
	var b strings.Builder
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
	var out strings.Builder
	for _, r := range strings.TrimSuffix(b.String(), "\n") {
		if strings.ContainsRune("<>&'", r) {
			fmt.Fprintf(&out, `\u%04X`, r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}
