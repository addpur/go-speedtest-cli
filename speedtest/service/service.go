package service

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	pwdomain "speedtest-web/playwright/domain"
	"speedtest-web/speedtest/domain"

	"github.com/mxschmitt/playwright-go"
)

type SpeedtestService struct {
	cookieFile string
	headless   bool
	timeout    time.Duration
	playwright pwdomain.Playwright
}

func NewSpeedtestService(cookieFile string, headless bool, timeout time.Duration, p pwdomain.Playwright) (domain.SpeedtestService, error) {
	svc := &SpeedtestService{
		cookieFile: cookieFile,
		headless:   headless,
		timeout:    timeout,
		playwright: p,
	}
	return svc, nil
}

func FetchServers() ([]domain.ServerInfo, error) {
	req, err := http.NewRequest("GET", "https://www.speedtest.net/api/js/servers?engine=js&limit=20", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var servers []domain.ServerInfo
	if err := json.Unmarshal(body, &servers); err != nil {
		return nil, err
	}
	return servers, nil
}

func (s *SpeedtestService) ResolveHost(host string) string {
	servers, err := FetchServers()
	if err != nil {
		return ""
	}
	for _, srv := range servers {
		if strings.EqualFold(srv.Host, host) || strings.Contains(strings.ToLower(srv.Host), strings.ToLower(host)) {
			return srv.ID
		}
	}
	return ""
}

func (s *SpeedtestService) LoadCookies(cookieFile string) ([]playwright.OptionalCookie, bool) {
	data, err := os.ReadFile(cookieFile)
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return nil, false
	}
	var cookies []playwright.OptionalCookie
	parts := strings.Split(strings.TrimSpace(string(data)), ";")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if idx := strings.Index(p, "="); idx > 0 {
			name := strings.TrimSpace(p[:idx])
			val := strings.TrimSpace(p[idx+1:])
			domainVal := ".speedtest.net"
			path := "/"
			secure := true
			cookies = append(cookies, playwright.OptionalCookie{
				Name:   name,
				Value:  val,
				Domain: &domainVal,
				Path:   &path,
				Secure: &secure,
			})
		}
	}
	return cookies, len(cookies) > 0
}

func FormatSpeed(bytesPerSec float64, unit string, precision int) (float64, string) {
	bitsPerSec := bytesPerSec * 8
	switch unit {
	case "bps":
		return bitsPerSec, "bps"
	case "kbps":
		return bitsPerSec / 1e3, "kbps"
	case "Mbps":
		return bitsPerSec / 1e6, "Mbps"
	case "Gbps":
		return bitsPerSec / 1e9, "Gbps"
	case "B/s":
		return bytesPerSec, "B/s"
	case "kB/s":
		return bytesPerSec / 1e3, "kB/s"
	case "MB/s":
		return bytesPerSec / 1e6, "MB/s"
	case "GB/s":
		return bytesPerSec / 1e9, "GB/s"
	case "kibps":
		return bitsPerSec / 1024, "kibps"
	case "Mibps":
		return bitsPerSec / (1024 * 1024), "Mibps"
	case "Gibps":
		return bitsPerSec / (1024 * 1024 * 1024), "Gibps"
	case "kiB/s":
		return bytesPerSec / 1024, "kiB/s"
	case "MiB/s":
		return bytesPerSec / (1024 * 1024), "MiB/s"
	case "GiB/s":
		return bytesPerSec / (1024 * 1024 * 1024), "GiB/s"
	case "auto-decimal-bits":
		if bitsPerSec >= 1e9 {
			return bitsPerSec / 1e9, "Gbps"
		} else if bitsPerSec >= 1e6 {
			return bitsPerSec / 1e6, "Mbps"
		} else if bitsPerSec >= 1e3 {
			return bitsPerSec / 1e3, "kbps"
		}
		return bitsPerSec, "bps"
	case "auto-decimal-bytes":
		if bytesPerSec >= 1e9 {
			return bytesPerSec / 1e9, "GB/s"
		} else if bytesPerSec >= 1e6 {
			return bytesPerSec / 1e6, "MB/s"
		} else if bytesPerSec >= 1e3 {
			return bytesPerSec / 1e3, "kB/s"
		}
		return bytesPerSec, "B/s"
	case "auto-binary-bits":
		if bitsPerSec >= math.Pow(1024, 3) {
			return bitsPerSec / math.Pow(1024, 3), "Gibps"
		} else if bitsPerSec >= math.Pow(1024, 2) {
			return bitsPerSec / math.Pow(1024, 2), "Mibps"
		} else if bitsPerSec >= 1024 {
			return bitsPerSec / 1024, "kibps"
		}
		return bitsPerSec, "bps"
	case "auto-binary-bytes":
		if bytesPerSec >= math.Pow(1024, 3) {
			return bytesPerSec / math.Pow(1024, 3), "GiB/s"
		} else if bytesPerSec >= math.Pow(1024, 2) {
			return bytesPerSec / math.Pow(1024, 2), "MiB/s"
		} else if bytesPerSec >= 1024 {
			return bytesPerSec / 1024, "kiB/s"
		}
		return bytesPerSec, "B/s"
	default:
		return bitsPerSec / 1e6, "Mbps"
	}
}

func (s *SpeedtestService) Run(serverID string) (*domain.TestResult, error) {
	ua := "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

	browser, err := s.playwright.LaunchChromium(s.headless)
	if err != nil {
		return nil, fmt.Errorf("launch chromium: %w", err)
	}
	defer browser.Close()

	context, err := browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: &ua,
	})
	if err != nil {
		return nil, fmt.Errorf("create context: %w", err)
	}
	defer context.Close()

	cookies, hasCookieFile := s.LoadCookies(s.cookieFile)
	if hasCookieFile {
		_ = context.AddCookies(cookies)
	}

	page, err := context.NewPage()
	if err != nil {
		return nil, fmt.Errorf("create page: %w", err)
	}
	defer page.Close()

	targetURL := "https://www.speedtest.net/"
	if serverID != "" {
		targetURL = fmt.Sprintf("https://www.speedtest.net/?server=%s", serverID)
	}

	if _, err = page.Goto(targetURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(float64(s.timeout / time.Millisecond)),
	}); err != nil {
		return nil, fmt.Errorf("goto speedtest: %w", err)
	}

	time.Sleep(2 * time.Second)

	if consentBtn := page.Locator("#onetrust-accept-btn-handler"); consentBtn != nil {
		if vis, _ := consentBtn.IsVisible(); vis {
			_ = consentBtn.Click()
			time.Sleep(1 * time.Second)
		}
	}

	cookieValid := false
	headerText, _ := page.Locator("header").InnerText()
	htmlContent, _ := page.Content()
	if hasCookieFile && (strings.Contains(htmlContent, "Sign Out") || strings.Contains(htmlContent, "/results")) && !strings.Contains(headerText, "Sign In") {
		cookieValid = true
	}

	goBtn := page.Locator(`.start-button a, a.js-start-test, button[aria-label*="start" i], a[aria-label*="start" i], .start-text`).First()
	if err := goBtn.WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(25000),
	}); err != nil {
		title, _ := page.Title()
		return nil, fmt.Errorf("go button not found (title=%q url=%s): %w", title, page.URL(), err)
	}
	if err := goBtn.Click(); err != nil {
		return nil, fmt.Errorf("click go button: %w", err)
	}

	startTime := time.Now()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()

	getField := func(m map[string]interface{}, key string) string {
		if v, ok := m[key]; ok && v != nil {
			if s, ok := v.(string); ok {
				return strings.TrimSpace(s)
			}
		}
		return ""
	}

	pingPrinted := false
	dlPrinted := false
	ulPrinted := false

	for time.Since(startTime) < 90*time.Second {
		if strings.Contains(page.URL(), "/result/") {
			break
		}

		progressJS := `() => {
			const pick = (selectors) => {
				for (const s of selectors) {
					const el = document.querySelector(s);
					if (el && el.innerText && el.innerText.trim() !== '') {
						return el.innerText.trim();
					}
				}
				return '';
			};
			return {
				ping: pick(['.ping-speed', '[data-testid="ping-speed"]', '.result-data-value.ping-speed']),
				download: pick(['.download-speed', '[data-testid="download-speed"]', '.result-data-value.download-speed']),
				upload: pick(['.upload-speed', '[data-testid="upload-speed"]', '.result-data-value.upload-speed'])
			};
		}`

		progress, err := page.Evaluate(progressJS)
		if err == nil {
			if m, ok := progress.(map[string]interface{}); ok {
				pingVal := getField(m, "ping")
				dlVal := getField(m, "download")
				ulVal := getField(m, "upload")

				if pingVal != "" && !pingPrinted {
					fmt.Fprintf(os.Stderr, "\nPing: %s ms\n", pingVal)
					pingPrinted = true
				}
				if dlVal != "" && !dlPrinted {
					fmt.Fprintf(os.Stderr, "Download: %s Mbps\n", dlVal)
					dlPrinted = true
				}
				if ulVal != "" && !ulPrinted {
					fmt.Fprintf(os.Stderr, "Upload: %s Mbps\n", ulVal)
					ulPrinted = true
				}
			}
		}

		select {
		case <-tick.C:
			if !pingPrinted || !dlPrinted || !ulPrinted {
				fmt.Fprint(os.Stderr, ".")
			}
		case <-time.After(1 * time.Second):
		}
	}
	fmt.Fprintln(os.Stderr)

	_ = page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State: playwright.LoadStateNetworkidle,
	})
	time.Sleep(2 * time.Second)

	extracted, err := page.Evaluate(`() => {
		const pick = (selectors) => {
			for (const s of selectors) {
				const el = document.querySelector(s);
				if (el && el.innerText && el.innerText.trim() !== '') {
					return el.innerText.trim();
				}
			}
			return '';
		};
		const text = document.body.innerText || '';
		let dl = pick(['.download-speed', '[data-testid="download-speed"]', '.result-data-value.download-speed']);
		let ul = pick(['.upload-speed', '[data-testid="upload-speed"]', '.result-data-value.upload-speed']);
		let ping = pick(['.ping-speed', '[data-testid="ping-speed"]', '.result-data-value.ping-speed']);
		let jitter = pick(['.jitter-speed', '[data-testid="jitter-speed"]']);
		let sponsor = pick(['.result-label .js-data-sponsor', '.js-data-sponsor', '[data-testid="server-sponsor"]']);
		let serverLoc = pick(['.result-label .js-data-server', '.js-data-server', '[data-testid="server-name"]']);
		let isp = pick(['.ispComponent .result-data', '.js-data-isp', '[data-testid="isp-name"]', '.isp', '.isp-value', '.isp-result', 'div.isp', '.result-label .js-data-isp']);
		let h3Texts = [];
		try {
			h3Texts = Array.from(document.querySelectorAll('h3.font-semibold'))
		    .map(el => ({t: el.innerText.trim(), y: el.getBoundingClientRect().y || 0}))
		    .filter(h => h.t !== '')
		    .sort((a, b) => ((a.y > 0) ? 0 : 1) - ((b.y > 0) ? 0 : 1) || a.y - b.y)
		    .map(h => h.t);
		} catch (e) {}
		if (!isp) {
			const lines = text.split('\n');
			for (const l of lines) {
				if (/isp/i.test(l) && !/speed/i.test(l) && !/download/i.test(l) && !/upload/i.test(l) && l.trim() !== '') {
					isp = l.replace(/^.*ISP\s*[:：]?\s*/i, '').trim();
					break;
				}
			}
		}
		if (!dl) {
			const m = text.match(/DOWNLOAD[\s\S]{0,30}?([\d]+\.[\d]+)/i);
			if (m) dl = m[1];
		}
		if (!ul) {
			const m = text.match(/UPLOAD[\s\S]{0,30}?([\d]+\.[\d]+)/i);
			if (m) ul = m[1];
		}
		if (!ping) {
			const m = text.match(/PING[\s\S]{0,30}?([\d]+(?:\.[\d]+)?)/i);
			if (m) ping = m[1];
		}
		if (!jitter) {
			const m = text.match(/JITTER[\s\S]{0,30}?([\d]+(?:\.[\d]+)?)/i);
			if (m) jitter = m[1];
		}
		return { dl, ul, ping, jitter, sponsor, serverLoc, isp, h3Texts };
	}`)

	getStringArray := func(m map[string]interface{}, key string) []string {
		if v, ok := m[key]; ok && v != nil {
			if arr, ok := v.([]interface{}); ok {
				var result []string
				for _, item := range arr {
					if s, ok := item.(string); ok {
						result = append(result, strings.TrimSpace(s))
					}
				}
				return result
			}
		}
		return nil
	}

	var dlMbps, ulMbps, pingMs, jitterMs float64
	var sponsor, serverLoc, isp string

	if err == nil {
		if m, ok := extracted.(map[string]interface{}); ok {
			dlMbps, _ = strconv.ParseFloat(getField(m, "dl"), 64)
			ulMbps, _ = strconv.ParseFloat(getField(m, "ul"), 64)
			pingMs, _ = strconv.ParseFloat(getField(m, "ping"), 64)
			jitterMs, _ = strconv.ParseFloat(getField(m, "jitter"), 64)
			sponsor = getField(m, "sponsor")
			serverLoc = getField(m, "serverLoc")
			isp = getField(m, "isp")
			h3Texts := getStringArray(m, "h3Texts")
			if sponsor == "" && len(h3Texts) > 0 {
				sponsor = pickServerName(h3Texts)
			}
			if isp == "" && len(h3Texts) > 0 {
				isp = pickISP(h3Texts)
			}
		}
	}

	serverName := sponsor
	serverLocation := serverLoc
	servers, err := FetchServers()
	if err == nil {
		for _, srv := range servers {
			if srv.ID == serverID {
				if srv.Sponsor != "" {
					serverName = srv.Sponsor
				}
				if srv.Name != "" {
					serverLocation = srv.Name
				}
				if isp == "" && srv.Sponsor != "" {
					isp = srv.Sponsor
				}
				break
			}
		}
	}
	if serverName == "" {
		serverName = serverID
	}
	if serverLocation == "" {
		serverName = serverID
	}
	if isp == "" {
		isp = "Unknown"
	}

	return &domain.TestResult{
		Type:        "result",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		PingLatency: pingMs,
		PingJitter:  jitterMs,
		DownloadBps: (dlMbps * 1e6) / 8.0,
		UploadBps:   (ulMbps * 1e6) / 8.0,
		PacketLoss:  0.0,
		ISP:         isp,
		ServerID:    serverID,
		ServerName:  serverName,
		ServerLoc:   serverLocation,
		ResultURL:   page.URL(),
		CookieValid: cookieValid,
	}, nil
}

func (s *SpeedtestService) FormatResult(res *domain.TestResult, format string, precision int, unit string, outputHeader bool) ([]byte, error) {
	switch format {
	case "json", "jsonl":
		return json.Marshal(res)
	case "json-pretty":
		return json.MarshalIndent(res, "", "  ")
	case "csv", "tsv":
		var buf strings.Builder
		w := csv.NewWriter(&buf)
		if format == "tsv" {
			w.Comma = '\t'
		}
		if outputHeader {
			_ = w.Write([]string{"server name", "server id", "idle latency", "idle jitter", "packet loss", "download", "upload", "isp", "result url", "cookie valid"})
		}
		_ = w.Write([]string{
			fmt.Sprintf("%s - %s", res.ServerName, res.ServerLoc),
			res.ServerID,
			fmt.Sprintf("%.*f", precision, res.PingLatency),
			fmt.Sprintf("%.*f", precision, res.PingJitter),
			fmt.Sprintf("%.*f", precision, res.PacketLoss),
			fmt.Sprintf("%.0f", res.DownloadBps),
			fmt.Sprintf("%.0f", res.UploadBps),
			res.ISP,
			res.ResultURL,
			strconv.FormatBool(res.CookieValid),
		})
		w.Flush()
		return []byte(buf.String()), nil
	default:
		dlVal, dlUnit := FormatSpeed(res.DownloadBps, unit, precision)
		ulVal, ulUnit := FormatSpeed(res.UploadBps, unit, precision)
		srvDisplay := res.ServerName
		if res.ServerLoc != "" {
			srvDisplay = fmt.Sprintf("%s - %s", res.ServerName, res.ServerLoc)
		}
		if res.ServerID != "" && res.ServerName != res.ServerID {
			srvDisplay += fmt.Sprintf(" (id: %s)", res.ServerID)
		}
		var buf strings.Builder
		buf.WriteString("\n")
		buf.WriteString("   Speedtest by Ookla\n")
		buf.WriteString("\n")
		buf.WriteString(fmt.Sprintf("      Server: %s\n", srvDisplay))
		buf.WriteString(fmt.Sprintf("         ISP: %s\n", res.ISP))
		buf.WriteString(fmt.Sprintf("Idle Latency: %8.*f ms   (jitter: %.*fms)\n", precision, res.PingLatency, precision, res.PingJitter))
		buf.WriteString(fmt.Sprintf("    Download: %8.*f %s\n", precision, dlVal, dlUnit))
		buf.WriteString(fmt.Sprintf("      Upload: %8.*f %s\n", precision, ulVal, ulUnit))
		buf.WriteString(fmt.Sprintf(" Packet Loss:     %.*f%%\n", 1, res.PacketLoss))
		buf.WriteString(fmt.Sprintf("  Result URL: %s\n", res.ResultURL))
		buf.WriteString("\n")
		return []byte(buf.String()), nil
	}
}

func pickServerName(texts []string) string {
	best := ""
	for _, t := range texts {
		if len(t) < 5 || len(t) > 100 {
			continue
		}
		skip := []string{"speedtest", "download", "upload", "ping", "jitter", "result", "latency", "packet", "loss", "isp", "connections"}
		isSkip := false
		for _, w := range skip {
			if strings.EqualFold(t, w) {
				isSkip = true
				break
			}
		}
		if isSkip {
			continue
		}
		if len(t) > len(best) {
			best = t
		}
	}
	return best
}

func pickISP(texts []string) string {
	best := ""
	for _, t := range texts {
		if len(t) < 2 || len(t) > 40 {
			continue
		}
		lower := strings.ToLower(t)
		skip := []string{"speedtest", "download", "upload", "ping", "jitter", "result", "latency", "packet", "loss", "idle", "connections", "server", "indonesia", "jakarta", "selatang", "sejahtera"}
		isSkip := false
		for _, w := range skip {
			if strings.Contains(lower, w) {
				isSkip = true
				break
			}
		}
		if isSkip {
			continue
		}
		if best == "" || len(t) < len(best) {
			best = t
		}
	}
	return best
}
