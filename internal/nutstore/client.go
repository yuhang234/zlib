package nutstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

const endpoint = "https://dav.jianguoyun.com/dav/"

type Client struct {
	Email, Password string
	HTTP            *http.Client
	Base            string
}

func (c Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 30 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (c Client) base() string {
	if c.Base != "" {
		return c.Base
	}
	return endpoint
}

func remoteURL(base, folder, filename string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("invalid Nutstore WebDAV endpoint")
	}
	if strings.Contains(folder, "\\") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") || filename == "." || filename == ".." {
		return "", errors.New("invalid remote path")
	}
	parts := strings.Split(strings.Trim(folder, "/"), "/")
	escaped := strings.TrimRight(u.EscapedPath(), "/")
	for _, part := range parts {
		if part == "" {
			continue
		}
		if part == "." || part == ".." {
			return "", errors.New("remote folder must not contain dot segments")
		}
		escaped += "/" + url.PathEscape(part)
	}
	if filename != "" {
		escaped += "/" + url.PathEscape(filename)
	} else {
		escaped += "/"
	}
	u.RawPath = escaped
	decoded, err := url.PathUnescape(escaped)
	if err != nil {
		return "", err
	}
	u.Path = decoded
	return u.String(), nil
}

func (c Client) request(ctx context.Context, method, target string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.Email, c.Password)
	if method == "PROPFIND" {
		req.Header.Set("Depth", "0")
	}
	return c.httpClient().Do(req)
}

func check(resp *http.Response, operation string) error {
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("Nutstore %s: authentication failed; use your WebDAV app password", operation)
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return fmt.Errorf("Nutstore %s: unexpected redirect (HTTP %d)", operation, resp.StatusCode)
	}
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("Nutstore %s: folder or file not found", operation)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Nutstore %s failed (HTTP %d)", operation, resp.StatusCode)
	}
	return nil
}

func (c Client) Verify(ctx context.Context, folder string) error {
	target, err := remoteURL(c.base(), folder, "")
	if err != nil {
		return err
	}
	resp, err := c.request(ctx, "PROPFIND", target, nil)
	if err != nil {
		return err
	}
	if err := check(resp, "folder check"); err != nil {
		return err
	}
	// A WebDAV collection responds with 207 and a trailing slash.
	if resp.StatusCode != http.StatusMultiStatus {
		return errors.New("Nutstore folder check: expected a WebDAV collection")
	}
	return nil
}

func (c Client) Upload(ctx context.Context, folder, localFile string) error {
	f, err := os.Open(localFile)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("upload source must be a regular file")
	}
	if err := c.Verify(ctx, folder); err != nil {
		return err
	}
	target, err := remoteURL(c.base(), folder, path.Base(info.Name()))
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, f)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.Email, c.Password)
	req.ContentLength = info.Size()
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	return check(resp, "upload")
}
