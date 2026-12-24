package crm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/eigen-hq/eigen-kit/mail"
)

// page is a website's page as text.
type page struct {
	URL, Title, Text string
	Links            []string
}

// outside connects to public addresses only: a page we are told to read may
// not lead us into the cell or the office.
var outside = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{Timeout: 8 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
			a, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			if ip := a.Addr().Unmap(); !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) {
				return fmt.Errorf("%s is not on the internet", ip)
			}
			return nil
		}}).DialContext,
		TLSHandshakeTimeout: 8 * time.Second, MaxIdleConnsPerHost: 2, IdleConnTimeout: 30 * time.Second,
	},
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || r.URL.Scheme != "https" && r.URL.Scheme != "http" {
			return errors.New("too many redirects")
		}
		return nil
	},
}

var (
	titles = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	hrefs  = regexp.MustCompile(`(?i)<a\s[^>]*href=["']([^"'#]+)`)
)

func fetch(ctx context.Context, address string) (page, error) {
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return page{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; crm/1.0)")
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Accept-Language", "de,en;q=0.8")
	res, err := outside.Do(req)
	if err != nil {
		return page{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Type"), "html") {
		return page{}, fmt.Errorf("%s: HTTP %d, %s", address, res.StatusCode, res.Header.Get("Content-Type"))
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return page{}, err
	}
	p := page{URL: res.Request.URL.String(), Text: mail.Plain(string(raw))}
	if m := titles.FindStringSubmatch(string(raw)); m != nil {
		p.Title = strings.TrimSpace(mail.Plain(m[1]))
	}
	for _, m := range hrefs.FindAllStringSubmatch(string(raw), 400) {
		if u, err := res.Request.URL.Parse(m[1]); err == nil && u.Host == res.Request.URL.Host {
			p.Links = append(p.Links, u.String())
		}
	}
	return p, nil
}

// site reads what a company says about itself: its first page, and those that say who they are.
func (c *CRM) site(ctx context.Context, address string) ([]page, error) {
	home, err := c.fetch(ctx, address)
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
					if p, err := c.fetch(ctx, l); err == nil {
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
