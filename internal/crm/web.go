package crm

import (
	"context"
	"net/url"
	"strings"

	"github.com/eigen-hq/eigen-kit/site"
)

type page = site.Page

// reads reads one page; the example and the tests have their own.
type reads func(ctx context.Context, address string) (page, error)

// about reads what a company says about itself: its first page, and those that say who they are.
func about(ctx context.Context, read reads, address string) ([]page, error) {
	home, err := read(ctx, address)
	if err != nil {
		return nil, err
	}
	out, seen := []page{home}, map[string]bool{home.URL: true}
	for _, words := range [][]string{{"impressum", "imprint", "legal-notice"}, {"ueber-uns", "über-uns", "uber-uns", "about", "unternehmen", "wir-ueber"}} {
	next:
		for _, l := range home.Links {
			u, err := url.Parse(l)
			if err != nil || seen[l] {
				continue
			}
			for _, w := range words {
				if strings.Contains(strings.ToLower(u.Path), w) {
					seen[l] = true
					if p, err := read(ctx, l); err == nil {
						out = append(out, p)
					}
					break next
				}
			}
		}
	}
	return out, nil
}

func together(ps []page, each int) string {
	var b strings.Builder
	for _, p := range ps {
		b.WriteString("\n--- " + p.URL + " (" + p.Title + ")\n" + cut(p.Text, each) + "\n")
	}
	return b.String()
}
