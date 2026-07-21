package webfetch

import (
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultMaxBodyBytes = 512 * 1024
	defaultTimeout      = 20 * time.Second
	maxRedirects        = 3
	maxExtractRunes     = 48_000
)

var (
	scriptRE      = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	styleRE       = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	noscriptRE    = regexp.MustCompile(`(?is)<noscript[^>]*>.*?</noscript>`)
	brRE          = regexp.MustCompile(`(?i)<br\s*/?>`)
	blockEndRE    = regexp.MustCompile(`(?i)</(p|div|h[1-6]|li|tr|section|article|pre|blockquote)>`)
	tagRE         = regexp.MustCompile(`<[^>]+>`)
	spaceRE       = regexp.MustCompile(`[ \t\f\v]+`)
	blankLinesRE  = regexp.MustCompile(`\n{3,}`)
)

// Result is a sanitized snapshot of a fetched public web page.
type Result struct {
	URL         string `json:"url"`
	FinalURL    string `json:"final_url"`
	StatusCode  int    `json:"status_code"`
	ContentType string `json:"content_type"`
	Title       string `json:"title,omitempty"`
	Text        string `json:"text"`
	Truncated   bool   `json:"truncated,omitempty"`
	BytesRead   int    `json:"bytes_read"`
}

// Fetch retrieves a public http(s) page and returns extracted plain text.
func Fetch(ctx context.Context, rawURL string) (Result, error) {
	parsed, err := validateFetchURL(rawURL)
	if err != nil {
		return Result{}, err
	}

	client := &http.Client{
		Timeout: defaultTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("too many redirects")
			}
			if _, err := validateFetchURL(req.URL.String()); err != nil {
				return err
			}
			return nil
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain,application/json;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,zh-CN,zh;q=0.8")
	req.Header.Set("User-Agent", "HootrixSage/1.0 (+https://hootrix.ai)")

	res, err := client.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("fetch failed: %w", err)
	}
	defer res.Body.Close()

	body, truncated, err := readLimited(res.Body, defaultMaxBodyBytes)
	if err != nil {
		return Result{}, err
	}

	ct := strings.ToLower(strings.TrimSpace(res.Header.Get("Content-Type")))
	text, title := extractText(string(body), ct)
	text = truncateRunes(text, maxExtractRunes)
	if utf8.RuneCountInString(text) >= maxExtractRunes {
		truncated = true
	}

	finalURL := parsed.String()
	if res.Request != nil && res.Request.URL != nil {
		finalURL = res.Request.URL.String()
	}

	return Result{
		URL:         parsed.String(),
		FinalURL:    finalURL,
		StatusCode:  res.StatusCode,
		ContentType: ct,
		Title:       title,
		Text:        text,
		Truncated:   truncated,
		BytesRead:   len(body),
	}, nil
}

func validateFetchURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("url required")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("only http and https URLs are allowed")
	}
	if u.User != nil {
		return nil, fmt.Errorf("userinfo in URL is not allowed")
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return nil, fmt.Errorf("missing host")
	}
	if isBlockedHostname(host) {
		return nil, fmt.Errorf("blocked host")
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, fmt.Errorf("dns lookup failed: %w", err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no addresses for host")
	}
	for _, ip := range ips {
		if isBlockedIP(ip) {
			return nil, fmt.Errorf("blocked host")
		}
	}
	u.Fragment = ""
	return u, nil
}

func isBlockedHostname(host string) bool {
	switch host {
	case "localhost", "metadata", "metadata.google.internal", "kubernetes.default.svc":
		return true
	}
	if strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return true
	}
	return false
}

func isBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		// CGNAT 100.64.0.0/10
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return true
		}
	}
	return ip.Equal(net.ParseIP("169.254.169.254"))
}

func readLimited(r io.Reader, max int) ([]byte, bool, error) {
	lr := io.LimitReader(r, int64(max)+1)
	data, err := io.ReadAll(lr)
	if err != nil {
		return nil, false, err
	}
	truncated := len(data) > max
	if truncated {
		data = data[:max]
	}
	return data, truncated, nil
}

func extractText(body, contentType string) (text, title string) {
	raw := strings.TrimSpace(body)
	if raw == "" {
		return "", ""
	}
	if strings.Contains(contentType, "json") || strings.HasPrefix(strings.TrimSpace(raw), "{") || strings.HasPrefix(strings.TrimSpace(raw), "[") {
		return raw, ""
	}
	if !strings.Contains(contentType, "html") && !looksLikeHTML(raw) {
		return normalizePlainText(raw), ""
	}
	title = extractTitle(raw)
	return htmlToText(raw), title
}

func looksLikeHTML(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, "<html") || strings.Contains(lower, "<body") || strings.Contains(lower, "<!doctype")
}

func extractTitle(raw string) string {
	re := regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	m := re.FindStringSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(html.UnescapeString(tagRE.ReplaceAllString(m[1], "")))
}

func htmlToText(raw string) string {
	s := scriptRE.ReplaceAllString(raw, " ")
	s = styleRE.ReplaceAllString(s, " ")
	s = noscriptRE.ReplaceAllString(s, " ")
	s = brRE.ReplaceAllString(s, "\n")
	s = blockEndRE.ReplaceAllString(s, "\n")
	s = tagRE.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return normalizePlainText(s)
}

func normalizePlainText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(spaceRE.ReplaceAllString(line, " "))
	}
	s = strings.TrimSpace(strings.Join(lines, "\n"))
	return blankLinesRE.ReplaceAllString(s, "\n\n")
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "\n\n[truncated]"
}

// FormatForLLM renders fetch output for tool messages and UI.
func FormatForLLM(res Result, focus string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "URL: %s\n", res.FinalURL)
	if res.Title != "" {
		fmt.Fprintf(&b, "Title: %s\n", res.Title)
	}
	fmt.Fprintf(&b, "Status: %d\n", res.StatusCode)
	if res.ContentType != "" {
		fmt.Fprintf(&b, "Content-Type: %s\n", res.ContentType)
	}
	if res.Truncated {
		b.WriteString("Note: response body truncated for size limits\n")
	}
	focus = strings.TrimSpace(focus)
	if focus != "" {
		fmt.Fprintf(&b, "Focus: %s\n", focus)
	}
	b.WriteString("\n---\n")
	b.WriteString(res.Text)
	return b.String()
}
