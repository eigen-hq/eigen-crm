package site

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
)

var (
	// ErrPage says that a web page is where a file should be: most often one that wants people to sign in.
	ErrPage = errors.New("a page, not a file")
	// ErrBig says that the file is larger than asked for.
	ErrBig = errors.New("larger than asked for")
)

// Fetch brings a file from the internet, with the name it has there. An address without https:// will do.
func Fetch(ctx context.Context, address string, most int64) (data []byte, name string, err error) {
	return web.Fetch(ctx, address, most)
}

// Fetch is Fetch by this reader.
func (r *Reader) Fetch(ctx context.Context, address string, most int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, withScheme(address), nil)
	if err != nil {
		return nil, "", err
	}
	if req.URL.Scheme != "https" && req.URL.Scheme != "http" {
		return nil, "", fmt.Errorf("no web address: %s", address)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; reader/1.0)")
	res, err := r.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if res.StatusCode != http.StatusOK {
		return nil, "", answered{res.StatusCode, kind}
	}
	_, says, _ := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	name := says["filename"]
	if name == "" && (kind == "text/html" || kind == "application/xhtml+xml") {
		return nil, "", ErrPage
	}
	if name == "" {
		if name, err = url.PathUnescape(path.Base(res.Request.URL.EscapedPath())); err != nil || name == "/" || name == "." {
			name = res.Request.URL.Hostname()
		}
	}
	if path.Ext(name) == "" {
		if e, _ := mime.ExtensionsByType(kind); len(e) > 0 && kind != "application/octet-stream" {
			name += e[0]
		}
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, most+1))
	if err == nil && int64(len(data)) > most {
		return nil, "", ErrBig
	}
	return data, strings.TrimSpace(name), err
}
