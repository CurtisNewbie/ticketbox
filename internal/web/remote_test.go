// Seam: remote access HTTP seam — requests through the real miso gin router with loopback and
// non-loopback peers, remote link/session endpoints and injected clock.
package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/config"
	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

func serveRemote(t *testing.T, engine *gin.Engine, method, path, remoteAddr, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = remoteAddr
	req.Host = "box.local:7788"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRemoteGateRejectsNonLoopbackWithoutSession(t *testing.T) {
	prepare(t)
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:54321", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("non-loopback GET /ticket/list status = %d body %q, want 401", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("non-loopback 401 body = %q, want empty", rec.Body.String())
	}

	rec = serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:54321", "", map[string]string{
		"X-Forwarded-For": "127.0.0.1",
		"X-Real-IP":       "127.0.0.1",
		"Forwarded":       "for=127.0.0.1",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("forwarded headers bypassed gate: status = %d body %q, want 401", rec.Code, rec.Body.String())
	}
}

func TestRemoteGateAllowsLoopbackWithoutSession(t *testing.T) {
	prepare(t)
	engine := newRouter()

	for _, addr := range []string{"127.0.0.1:54321", "127.42.0.1:1234", "[::1]:54321"} {
		rec := serveRemote(t, engine, http.MethodGet, "/ticket/list", addr, "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("loopback %s GET /ticket/list status = %d body %q, want 200", addr, rec.Code, rec.Body.String())
		}
	}
}

const (
	remoteTestBaseUrl = "https://192.168.1.20:17788"
	remoteTestNow     = int64(2_000_000_000_000)
)

func resetRemoteTest(t *testing.T, host string, port int, baseUrl string) *int64 {
	t.Helper()
	prepare(t)
	if err := remote.SetRemoteEnabled(miso.EmptyRail(), testDB, true); err != nil {
		t.Fatalf("enable remote access: %v", err)
	}
	prevLinks := remoteLinks
	remoteLinks = remote.NewLinkStore()
	t.Cleanup(func() { remoteLinks = prevLinks })

	now := new(int64)
	*now = remoteTestNow
	prevNow := remoteNow
	remoteNow = func() int64 { return *now }
	t.Cleanup(func() { remoteNow = prevNow })

	prevHost := miso.GetPropStr(miso.PropServerHost)
	prevPort := miso.GetPropInt(miso.PropServerPort)
	prevActualPort := miso.GetPropInt(miso.PropServerActualPort)
	prevBase := miso.GetPropStr(config.PropRemoteBaseUrl)
	miso.SetProp(miso.PropServerHost, host)
	miso.SetProp(miso.PropServerPort, port)
	miso.SetProp(miso.PropServerActualPort, port)
	miso.SetProp(config.PropRemoteBaseUrl, baseUrl)
	t.Cleanup(func() {
		miso.SetProp(miso.PropServerHost, prevHost)
		miso.SetProp(miso.PropServerPort, prevPort)
		miso.SetProp(miso.PropServerActualPort, prevActualPort)
		miso.SetProp(config.PropRemoteBaseUrl, prevBase)
	})
	return now
}

func decodeRemoteResp[T any](t *testing.T, rec *httptest.ResponseRecorder) miso.GnResp[T] {
	t.Helper()
	var resp miso.GnResp[T]
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp
}

func issueRemoteLink(t *testing.T, engine *gin.Engine, baseUrl string) (RemoteLinkRes, string) {
	t.Helper()
	body := `{}`
	if baseUrl != "" {
		body = `{"baseUrl":` + strconv.Quote(baseUrl) + `}`
	}
	rec := serveRemote(t, engine, http.MethodPost, "/remote/link", "127.0.0.1:50000", body, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /remote/link status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	resp := decodeRemoteResp[RemoteLinkRes](t, rec)
	if resp.Error {
		t.Fatalf("POST /remote/link error: code %q msg %q", resp.ErrorCode, resp.Msg)
	}
	u, err := url.Parse(resp.Data.URL)
	if err != nil {
		t.Fatalf("parse link url %q: %v", resp.Data.URL, err)
	}
	if u.Path != "/remote/connect" {
		t.Fatalf("link path = %q, want /remote/connect", u.Path)
	}
	token := u.Query().Get("token")
	if token == "" {
		t.Fatalf("link url %q has no token", resp.Data.URL)
	}
	return resp.Data, token
}

func exchangeRemoteLink(t *testing.T, engine *gin.Engine, token, remoteAddr, userAgent string) *httptest.ResponseRecorder {
	t.Helper()
	headers := map[string]string{}
	if userAgent != "" {
		headers["User-Agent"] = userAgent
	}
	return serveRemote(t, engine, http.MethodGet, "/remote/connect?token="+url.QueryEscape(token), remoteAddr, "", headers)
}

func TestRemoteStatusReportsLocalAndConfiguredOrigin(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, "  "+remoteTestBaseUrl+"/  ")
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /remote/status status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	resp := decodeRemoteResp[RemoteStatusRes](t, rec)
	if resp.Error {
		t.Fatalf("status error: code %q msg %q", resp.ErrorCode, resp.Msg)
	}
	status := resp.Data
	if !status.Local || !status.RemoteListening {
		t.Fatalf("status local/listening = %v/%v, want true/true", status.Local, status.RemoteListening)
	}
	if status.BaseUrl != remoteTestBaseUrl {
		t.Fatalf("baseUrl = %q, want %q", status.BaseUrl, remoteTestBaseUrl)
	}
	if len(status.Candidates) != 1 || status.Candidates[0] != remoteTestBaseUrl {
		t.Fatalf("candidates = %v, want [%s]", status.Candidates, remoteTestBaseUrl)
	}
}

func TestRemoteStatusExposesSessionExpiresAtOnlyForAuthenticatedRemoteSession(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")

	type statusPayload struct {
		Error bool `json:"error"`
		Data  struct {
			Local            bool   `json:"local"`
			SessionExpiresAt *int64 `json:"sessionExpiresAt"`
		} `json:"data"`
	}

	rec := serveRemote(t, engine, http.MethodGet, "/remote/status", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("remote GET /remote/status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	var remoteStatus statusPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &remoteStatus); err != nil {
		t.Fatalf("decode remote status %q: %v", rec.Body.String(), err)
	}
	if remoteStatus.Error || remoteStatus.Data.Local {
		t.Fatalf("remote status = %+v, want error false and local false", remoteStatus)
	}
	wantExpiresAt := remoteTestNow + remote.SessionTTLMillis
	if remoteStatus.Data.SessionExpiresAt == nil || *remoteStatus.Data.SessionExpiresAt != wantExpiresAt {
		t.Fatalf("remote sessionExpiresAt = %v, want %d", remoteStatus.Data.SessionExpiresAt, wantExpiresAt)
	}

	loopback := serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil)
	if loopback.Code != http.StatusOK {
		t.Fatalf("loopback GET /remote/status = %d body %q, want 200", loopback.Code, loopback.Body.String())
	}
	var localStatus statusPayload
	if err := json.Unmarshal(loopback.Body.Bytes(), &localStatus); err != nil {
		t.Fatalf("decode loopback status %q: %v", loopback.Body.String(), err)
	}
	if !localStatus.Data.Local {
		t.Fatal("loopback status local = false, want true")
	}
	if localStatus.Data.SessionExpiresAt != nil || strings.Contains(loopback.Body.String(), "sessionExpiresAt") {
		t.Fatalf("loopback status body = %q, want sessionExpiresAt omitted", loopback.Body.String())
	}
}

func TestRemoteStatusKeepsConfiguredBaseUrlScheme(t *testing.T) {
	for _, tc := range []struct {
		name string
		base string
	}{
		{name: "http", base: "http://192.168.1.20:17788"},
		{name: "https", base: "https://192.168.1.20:17788"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetRemoteTest(t, "0.0.0.0", 17788, tc.base)
			engine := newRouter()
			rec := serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil)
			resp := decodeRemoteResp[RemoteStatusRes](t, rec)
			if resp.Error {
				t.Fatalf("status error: code %q msg %q", resp.ErrorCode, resp.Msg)
			}
			if len(resp.Data.Candidates) != 1 || resp.Data.Candidates[0] != tc.base {
				t.Fatalf("candidates = %v, want [%s]", resp.Data.Candidates, tc.base)
			}
			if resp.Data.BaseUrl != tc.base {
				t.Fatalf("baseUrl = %q, want %q", resp.Data.BaseUrl, tc.base)
			}
		})
	}
}

func TestRemoteStatusIgnoresInvalidConfiguredBaseUrlAndReportsLoopbackDisabled(t *testing.T) {
	resetRemoteTest(t, "127.0.0.1", 17788, "http://192.168.1.20:17788/path")
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil)
	resp := decodeRemoteResp[RemoteStatusRes](t, rec)
	if resp.Error {
		t.Fatalf("status error: %+v", resp)
	}
	status := resp.Data
	if !status.Local {
		t.Fatal("local = false, want true for loopback peer")
	}
	if status.RemoteListening {
		t.Fatal("remoteListening = true, want false for loopback server.host")
	}
	for _, candidate := range status.Candidates {
		if strings.Contains(candidate, "192.168.1.20") {
			t.Fatalf("invalid base-url was used: candidates = %v", status.Candidates)
		}
		if !strings.HasPrefix(candidate, "https://") || !strings.HasSuffix(candidate, ":17788") {
			t.Fatalf("auto-detected candidate = %q, want https://<ipv4>:17788", candidate)
		}
	}
	if len(status.Candidates) > 0 && status.BaseUrl != status.Candidates[0] {
		t.Fatalf("baseUrl = %q, want candidates[0] %q", status.BaseUrl, status.Candidates[0])
	}
}

func TestRemoteStatusAutoDetectsLanIPv4WithActualPort(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 0, "")
	prevPort := miso.GetPropInt(miso.PropServerPort)
	prevActualPort := miso.GetPropInt(miso.PropServerActualPort)
	miso.SetProp(miso.PropServerPort, 0)
	miso.SetProp(miso.PropServerActualPort, 17788)
	t.Cleanup(func() {
		miso.SetProp(miso.PropServerPort, prevPort)
		miso.SetProp(miso.PropServerActualPort, prevActualPort)
	})
	engine := newRouter()

	first := decodeRemoteResp[RemoteStatusRes](t, serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil))
	second := decodeRemoteResp[RemoteStatusRes](t, serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil))
	if first.Error || second.Error {
		t.Fatalf("status errors: %+v / %+v", first, second)
	}
	if !first.Data.RemoteListening {
		t.Fatal("remoteListening = false for server.host 0.0.0.0")
	}
	if strings.Join(first.Data.Candidates, ",") != strings.Join(second.Data.Candidates, ",") {
		t.Fatalf("candidates order is not deterministic: %v vs %v", first.Data.Candidates, second.Data.Candidates)
	}
	for _, candidate := range first.Data.Candidates {
		u, err := url.Parse(candidate)
		if err != nil || u.Scheme != "https" || u.Port() != "17788" {
			t.Fatalf("candidate %q is not an https IPv4 origin with actual port", candidate)
		}
		ip := net.ParseIP(u.Hostname())
		if ip == nil || ip.To4() == nil || ip.IsLoopback() {
			t.Fatalf("candidate %q is not a LAN IPv4 origin", candidate)
		}
	}
}

func TestRemoteLinkAutoDetectsHTTPSOrigin(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, "")
	engine := newRouter()

	status := decodeRemoteResp[RemoteStatusRes](t, serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil))
	if status.Error || len(status.Data.Candidates) == 0 {
		t.Skip("no LAN IPv4 candidates available")
	}
	link, _ := issueRemoteLink(t, engine, "")
	u, err := url.Parse(link.URL)
	if err != nil || u.Scheme != "https" || u.Port() != "17788" {
		t.Fatalf("auto link url = %q, want https://<LAN-IPv4>:17788/remote/connect", link.URL)
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || ip.To4() == nil || ip.IsLoopback() {
		t.Fatalf("auto link host = %q, want LAN IPv4", u.Hostname())
	}
	qr := serveRemote(t, engine, http.MethodGet, "/remote/link/qr", "127.0.0.1:50000", "", nil)
	if qr.Code != http.StatusOK {
		t.Fatalf("GET /remote/link/qr status = %d body %q, want 200", qr.Code, qr.Body.String())
	}
}

func TestRemoteLinkIssueQRAndValidation(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl+"/")
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodGet, "/remote/link/qr", "127.0.0.1:50000", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /remote/link/qr status = %d body %q, want 200 envelope", rec.Code, rec.Body.String())
	}
	qrBefore := decodeRemoteResp[any](t, rec)
	if !qrBefore.Error || qrBefore.ErrorCode != remote.ErrCodeLinkNotFound {
		t.Fatalf("QR before link = %+v, want %s", qrBefore, remote.ErrCodeLinkNotFound)
	}

	rec = serveRemote(t, engine, http.MethodPost, "/remote/link", "127.0.0.1:50000", `{"baseUrl":"http://192.168.1.99:17788"}`, nil)
	badBase := decodeRemoteResp[any](t, rec)
	if !badBase.Error || badBase.ErrorCode != remote.ErrCodeValidationFailed {
		t.Fatalf("invalid baseUrl = %+v, want %s", badBase, remote.ErrCodeValidationFailed)
	}

	link, token := issueRemoteLink(t, engine, "")
	if *now != remoteTestNow {
		t.Fatalf("clock changed unexpectedly")
	}
	if link.ExpiresAt != remoteTestNow+remote.LinkTTLMillis {
		t.Fatalf("expiresAt = %d, want %d", link.ExpiresAt, remoteTestNow+remote.LinkTTLMillis)
	}
	if !strings.HasPrefix(link.URL, remoteTestBaseUrl+"/remote/connect?token=") {
		t.Fatalf("link url = %q, want prefix %q", link.URL, remoteTestBaseUrl+"/remote/connect?token=")
	}
	if len(token) < 22 {
		t.Fatalf("link token = %q, %d chars, want at least 128 bits URL-safe", token, len(token))
	}
	if strings.ContainsAny(token, "+/=") {
		t.Fatalf("link token = %q, want URL-safe without padding", token)
	}

	qr := serveRemote(t, engine, http.MethodGet, "/remote/link/qr", "127.0.0.1:50000", "", nil)
	if qr.Code != http.StatusOK {
		t.Fatalf("GET /remote/link/qr status = %d body %q, want 200", qr.Code, qr.Body.String())
	}
	if ct := qr.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("QR Content-Type = %q, want image/svg+xml", ct)
	}
	svg := qr.Body.String()
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, `xmlns="http://www.w3.org/2000/svg"`) || !strings.HasSuffix(svg, "</svg>") {
		t.Fatalf("QR body is not an SVG: %.120s", svg)
	}
}

func TestRemoteLinkUnavailableWhenServerBoundLoopback(t *testing.T) {
	resetRemoteTest(t, "127.0.0.1", 17788, "")
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodPost, "/remote/link", "127.0.0.1:50000", `{}`, nil)
	resp := decodeRemoteResp[any](t, rec)
	if !resp.Error || resp.ErrorCode != remote.ErrCodeRemoteUnavailable {
		t.Fatalf("POST /remote/link on loopback host = %+v, want %s", resp, remote.ErrCodeRemoteUnavailable)
	}
}

func TestRemoteLinkRotatesAndInvalidatesPrevious(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()

	_, firstToken := issueRemoteLink(t, engine, "")
	_, secondToken := issueRemoteLink(t, engine, "")
	if firstToken == secondToken {
		t.Fatal("rotation reused the same token")
	}

	reused := exchangeRemoteLink(t, engine, firstToken, "192.168.1.50:5555", "Phone")
	if reused.Code != http.StatusUnauthorized || reused.Body.Len() != 0 {
		t.Fatalf("old link exchange = %d body %q, want 401 empty", reused.Code, reused.Body.String())
	}
	ok := exchangeRemoteLink(t, engine, secondToken, "192.168.1.50:5555", "Phone")
	if ok.Code != http.StatusFound {
		t.Fatalf("new link exchange status = %d body %q, want 302", ok.Code, ok.Body.String())
	}
	qr := serveRemote(t, engine, http.MethodGet, "/remote/link/qr", "127.0.0.1:50000", "", nil)
	qrResp := decodeRemoteResp[any](t, qr)
	if !qrResp.Error || qrResp.ErrorCode != remote.ErrCodeLinkNotFound {
		t.Fatalf("QR after exchange = %+v, want %s", qrResp, remote.ErrCodeLinkNotFound)
	}
}

func TestRemoteLinkExpiresAfterTwoMinutes(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	_, token := issueRemoteLink(t, engine, "")

	*now = remoteTestNow + remote.LinkTTLMillis - 1
	qr := serveRemote(t, engine, http.MethodGet, "/remote/link/qr", "127.0.0.1:50000", "", nil)
	if ct := qr.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("QR before expiry Content-Type = %q, want image/svg+xml (body %q)", ct, qr.Body.String())
	}

	*now = remoteTestNow + remote.LinkTTLMillis
	expired := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if expired.Code != http.StatusUnauthorized || expired.Body.Len() != 0 {
		t.Fatalf("expired link exchange = %d body %q, want 401 empty", expired.Code, expired.Body.String())
	}
	qrAfter := serveRemote(t, engine, http.MethodGet, "/remote/link/qr", "127.0.0.1:50000", "", nil)
	qrResp := decodeRemoteResp[any](t, qrAfter)
	if !qrResp.Error || qrResp.ErrorCode != remote.ErrCodeLinkNotFound {
		t.Fatalf("QR after expiry = %+v, want %s", qrResp, remote.ErrCodeLinkNotFound)
	}
}

func TestRemoteConnectCreatesSessionCookieAndRow(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	_, token := issueRemoteLink(t, engine, "")

	rec := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Ticketbox Phone/1.0")
	if rec.Code != http.StatusFound {
		t.Fatalf("exchange status = %d body %q, want 302", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/static/index.htm" {
		t.Fatalf("Location = %q, want /static/index.htm", loc)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != remote.SessionCookieName {
		t.Fatalf("cookie name = %q, want %q", cookie.Name, remote.SessionCookieName)
	}
	if cookie.Path != "/" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || !cookie.Secure {
		t.Fatalf("cookie attrs = path %q httpOnly %v sameSite %v secure %v, want Secure true", cookie.Path, cookie.HttpOnly, cookie.SameSite, cookie.Secure)
	}
	if cookie.MaxAge != 24*60*60 {
		t.Fatalf("cookie MaxAge = %d, want 86400", cookie.MaxAge)
	}
	if !cookie.Expires.Equal(time.UnixMilli(*now + remote.SessionTTLMillis)) {
		t.Fatalf("cookie Expires = %v, want %v", cookie.Expires, time.UnixMilli(*now+remote.SessionTTLMillis))
	}
	if len(cookie.Value) < 43 || strings.ContainsAny(cookie.Value, "+/=") {
		t.Fatalf("cookie value = %q, want at least 128-bit URL-safe token", cookie.Value)
	}

	var rows []remote.RemoteSession
	if err := testDB.Table(remote.TableRemoteSession).Find(&rows).Error; err != nil {
		t.Fatalf("load remote sessions: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("remote_session rows = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.TokenHash == cookie.Value || row.TokenHash != remote.HashToken(cookie.Value) {
		t.Fatalf("stored token_hash = %q, want SHA-256 hex of cookie token", row.TokenHash)
	}
	if row.ID == "" || row.ID == cookie.Value {
		t.Fatalf("session id = %q", row.ID)
	}
	if row.CreatedAt != *now || row.LastSeenAt != *now || row.ExpiresAt != *now+remote.SessionTTLMillis {
		t.Fatalf("session times = created %d lastSeen %d expires %d, want %d/%d/%d", row.CreatedAt, row.LastSeenAt, row.ExpiresAt, *now, *now, *now+remote.SessionTTLMillis)
	}
	if row.UserAgent != "Ticketbox Phone/1.0" || row.RemoteAddr != "192.168.1.50" {
		t.Fatalf("session capture = ua %q addr %q", row.UserAgent, row.RemoteAddr)
	}

	reused := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if reused.Code != http.StatusUnauthorized || reused.Body.Len() != 0 {
		t.Fatalf("reused link = %d body %q, want 401 empty", reused.Code, reused.Body.String())
	}
	var count int64
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 1 {
		t.Fatalf("sessions after reuse = %d, want 1", count)
	}
}

func TestRemoteConnectDatabaseFailureReturns500AndKeepsLinkActive(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	_, token := issueRemoteLink(t, engine, "")

	if err := testDB.Exec(`
CREATE TRIGGER fail_remote_session_insert BEFORE INSERT ON remote_session
BEGIN
	SELECT RAISE(ABORT, 'simulated remote_session insert failure');
END
`).Error; err != nil {
		t.Fatalf("create insert failure trigger: %v", err)
	}
	defer func() {
		_ = testDB.Exec("DROP TRIGGER IF EXISTS fail_remote_session_insert").Error
	}()

	failed := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if failed.Code != http.StatusInternalServerError {
		t.Fatalf("failed exchange status = %d body %q, want 500", failed.Code, failed.Body.String())
	}
	if cookies := failed.Header().Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("failed exchange Set-Cookie = %v, want none", cookies)
	}
	var count int64
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("remote_session rows after failed exchange = %d, want 0", count)
	}

	if err := testDB.Exec("DROP TRIGGER fail_remote_session_insert").Error; err != nil {
		t.Fatalf("drop insert failure trigger: %v", err)
	}
	retried := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if retried.Code != http.StatusFound {
		t.Fatalf("exchange after failure status = %d body %q, want 302", retried.Code, retried.Body.String())
	}
	if len(retried.Result().Cookies()) != 1 {
		t.Fatalf("exchange after failure cookies = %d, want 1", len(retried.Result().Cookies()))
	}
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 1 {
		t.Fatalf("remote_session rows after retry = %d, want 1", count)
	}
}

func TestRemoteConnectMissingInvalidAndConcurrentSingleUse(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()

	for _, query := range []string{"/remote/connect", "/remote/connect?token=", "/remote/connect?token=unknown"} {
		rec := serveRemote(t, engine, http.MethodGet, query, "192.168.1.50:5555", "", nil)
		if rec.Code != http.StatusUnauthorized || rec.Body.Len() != 0 {
			t.Fatalf("%s = %d body %q, want 401 empty", query, rec.Code, rec.Body.String())
		}
	}

	_, token := issueRemoteLink(t, engine, "")
	const attempts = 8
	var wg sync.WaitGroup
	codes := make(chan int, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
			codes <- rec.Code
		}()
	}
	wg.Wait()
	close(codes)
	found := 0
	unauthorized := 0
	for code := range codes {
		switch code {
		case http.StatusFound:
			found++
		case http.StatusUnauthorized:
			unauthorized++
		default:
			t.Fatalf("concurrent exchange status = %d, want 302 or 401", code)
		}
	}
	if found != 1 || unauthorized != attempts-1 {
		t.Fatalf("concurrent exchange statuses = %d found / %d unauthorized, want 1 / %d", found, unauthorized, attempts-1)
	}
	var count int64
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 1 {
		t.Fatalf("sessions after concurrent exchange = %d, want 1", count)
	}
}

func TestRemoteSessionSurvivesRestartAndFixedExpiryWithLastSeen(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	_, token := issueRemoteLink(t, engine, "")
	exchange := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if exchange.Code != http.StatusFound {
		t.Fatalf("exchange status = %d, want 302", exchange.Code)
	}
	cookie := exchange.Result().Cookies()[0]

	remoteLinks = remote.NewLinkStore()
	*now = remoteTestNow + remote.SessionTTLMillis - 1
	status := serveRemote(t, engine, http.MethodGet, "/remote/status", "192.168.1.50:5555", "",
		map[string]string{"Cookie": cookie.Name + "=" + cookie.Value})
	if status.Code != http.StatusOK {
		t.Fatalf("session at 24h-1 status = %d body %q, want 200", status.Code, status.Body.String())
	}
	statusResp := decodeRemoteResp[RemoteStatusRes](t, status)
	if statusResp.Error || statusResp.Data.Local {
		t.Fatalf("remote status = %+v, want local=false", statusResp)
	}

	var row remote.RemoteSession
	if err := testDB.Table(remote.TableRemoteSession).First(&row).Error; err != nil {
		t.Fatalf("load session: %v", err)
	}
	if row.LastSeenAt != *now {
		t.Fatalf("last_seen_at = %d, want %d", row.LastSeenAt, *now)
	}
	if row.ExpiresAt != remoteTestNow+remote.SessionTTLMillis {
		t.Fatalf("expires_at = %d, want fixed %d", row.ExpiresAt, remoteTestNow+remote.SessionTTLMillis)
	}

	*now = remoteTestNow + remote.SessionTTLMillis
	expired := serveRemote(t, engine, http.MethodGet, "/remote/status", "192.168.1.50:5555", "",
		map[string]string{"Cookie": cookie.Name + "=" + cookie.Value})
	if expired.Code != http.StatusUnauthorized || expired.Body.Len() != 0 {
		t.Fatalf("expired session = %d body %q, want 401 empty", expired.Code, expired.Body.String())
	}
	var count int64
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("expired session rows = %d, want pruned 0", count)
	}
}

func TestRemoteSessionValidationPrunesOnlyEncounteredExpiredRow(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	hour := int64(60 * 60 * 1000)
	cookieB := createRemoteSessionAt(t, engine, now, remoteTestNow+hour, "192.168.1.51:5555", "Phone B")
	cookieC := createRemoteSessionAt(t, engine, now, remoteTestNow+2*hour, "192.168.1.52:5555", "Phone C")
	createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone A")

	var rows []remote.RemoteSession
	if err := testDB.Table(remote.TableRemoteSession).Find(&rows).Error; err != nil {
		t.Fatalf("load remote sessions: %v", err)
	}
	ids := map[string]string{}
	for _, row := range rows {
		ids[row.UserAgent] = row.ID
	}
	countRow := func(ua string) int64 {
		t.Helper()
		var count int64
		if err := testDB.Table(remote.TableRemoteSession).Where("id = ?", ids[ua]).Count(&count).Error; err != nil {
			t.Fatalf("count session %s: %v", ua, err)
		}
		return count
	}

	*now = remoteTestNow + 25*hour + 1
	valid := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.52:5555", "", map[string]string{"Cookie": cookieC})
	if valid.Code != http.StatusOK {
		t.Fatalf("valid session request = %d body %q, want 200", valid.Code, valid.Body.String())
	}
	if countRow("Phone A") != 1 || countRow("Phone B") != 1 {
		t.Fatalf("valid session request pruned unrelated expired rows: A=%d B=%d, want 1/1", countRow("Phone A"), countRow("Phone B"))
	}

	expired := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.51:5555", "", map[string]string{"Cookie": cookieB})
	if expired.Code != http.StatusUnauthorized || expired.Body.Len() != 0 {
		t.Fatalf("expired session request = %d body %q, want 401 empty", expired.Code, expired.Body.String())
	}
	if countRow("Phone B") != 0 {
		t.Fatal("encountered expired session row was not deleted")
	}
	if countRow("Phone A") != 1 {
		t.Fatal("expired session validation pruned an unrelated expired row")
	}

	sessions := listRemoteSessions(t, engine)
	if len(sessions) != 1 || sessions[0].ID != ids["Phone C"] {
		t.Fatalf("sessions after list = %+v, want only Phone C", sessions)
	}
	if countRow("Phone A") != 0 {
		t.Fatal("ListSessions did not prune expired row")
	}
}

func init() {
	miso.HttpGet("/static/*filepath", miso.RawHandler(func(inb *miso.Inbound) {
		inb.WriteString("<!doctype html><html></html>")
	}))
}

func newRemotePeerServer(t *testing.T, engine *gin.Engine, peerIP string) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(engine)
	srv.Listener = &fixedRemoteAddrListener{Listener: srv.Listener, ip: peerIP}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

type fixedRemoteAddrListener struct {
	net.Listener
	ip string
}

func (l *fixedRemoteAddrListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	ip := net.ParseIP(l.ip)
	if ip == nil {
		ip = net.IPv4(127, 0, 0, 1)
	}
	return &fixedRemoteAddrConn{Conn: conn, addr: &net.TCPAddr{IP: ip, Port: 50000}}, nil
}

type fixedRemoteAddrConn struct {
	net.Conn
	addr net.Addr
}

func (c *fixedRemoteAddrConn) RemoteAddr() net.Addr {
	return c.addr
}

func remoteSessionCookie(t *testing.T, engine *gin.Engine) string {
	t.Helper()
	_, token := issueRemoteLink(t, engine, "")
	rec := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if rec.Code != http.StatusFound {
		t.Fatalf("exchange status = %d body %q, want 302", rec.Code, rec.Body.String())
	}
	cookie := rec.Result().Cookies()[0]
	return cookie.Name + "=" + cookie.Value
}

func TestRemoteGateCoversStaticAndRootRedirect(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodGet, "/static/index.htm", "192.168.1.50:5555", "", nil)
	if rec.Code != http.StatusUnauthorized || rec.Body.Len() != 0 {
		t.Fatalf("remote GET /static/index.htm = %d body %q, want 401 empty", rec.Code, rec.Body.String())
	}
	rec = serveRemote(t, engine, http.MethodGet, "/static/index.htm", "127.0.0.1:5555", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback GET /static/index.htm = %d body %q, want 200", rec.Code, rec.Body.String())
	}

	gateEngine := gin.New()
	gateEngine.Use(remoteGateMiddleware)
	gateEngine.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodGet && c.Request.URL.Path == "/" {
			c.Redirect(http.StatusTemporaryRedirect, "/static/index.htm")
			return
		}
		c.AbortWithStatus(http.StatusNotFound)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.1.50:5555"
	rootRec := httptest.NewRecorder()
	gateEngine.ServeHTTP(rootRec, req)
	if rootRec.Code != http.StatusUnauthorized || rootRec.Body.Len() != 0 {
		t.Fatalf("remote GET / = %d body %q, want 401 empty", rootRec.Code, rootRec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	rootRec = httptest.NewRecorder()
	gateEngine.ServeHTTP(rootRec, req)
	if rootRec.Code != http.StatusTemporaryRedirect || rootRec.Header().Get("Location") != "/static/index.htm" {
		t.Fatalf("loopback GET / = %d location %q, want 307 /static/index.htm", rootRec.Code, rootRec.Header().Get("Location"))
	}
}

func TestRemoteSessionCanUseFullAppAndLinkEndpointsAreLocalOnly(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := remoteSessionCookie(t, engine)
	home := ensureWebHomeOption(t, "ticketbox")

	for _, req := range []struct{ method, path string }{
		{http.MethodGet, "/remote/link/qr"},
		{http.MethodPost, "/remote/link"},
		{http.MethodPost, "/remote/enabled"},
		{http.MethodGet, "/remote/sessions"},
		{http.MethodPost, "/remote/sessions/revoke"},
		{http.MethodPost, "/remote/sessions/revoke-all"},
	} {
		rec := serveRemote(t, engine, req.method, req.path, "192.168.1.50:5555", "{}", map[string]string{"Cookie": cookie})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("remote %s %s = %d body %q, want 403", req.method, req.path, rec.Code, rec.Body.String())
		}
		resp := decodeRemoteResp[any](t, rec)
		if !resp.Error || resp.ErrorCode != remote.ErrCodeLocalOnly {
			t.Fatalf("remote %s %s = %+v, want %s", req.method, req.path, resp, remote.ErrCodeLocalOnly)
		}
	}

	rec := serveRemote(t, engine, http.MethodGet, "/remote/status", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	status := decodeRemoteResp[RemoteStatusRes](t, rec)
	if status.Error || status.Data.Local {
		t.Fatalf("remote status = %+v, want local=false", status)
	}

	srv := newRemotePeerServer(t, engine, "192.168.1.50")
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/ticket/list", nil)
	if err != nil {
		t.Fatalf("build list request: %v", err)
	}
	req.Header.Set("Cookie", cookie)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("remote GET /ticket/list: %v", err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("remote GET /ticket/list = %d body %q, want 200", res.StatusCode, string(body))
	}

	createBody := fmt.Sprintf(`{"title":"Remote ticket","home":%q,"description":"created remotely","status":"ready"}`, home)
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/ticket/create", strings.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", cookie)
	req.Header.Set("Origin", "http://evil.local")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("remote cross-origin create: %v", err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin create = %d body %q, want 403", res.StatusCode, string(body))
	}

	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/ticket/create", strings.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", cookie)
	req.Header.Set("Origin", srv.URL)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("remote same-origin create: %v", err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("same-origin create = %d body %q, want 200", res.StatusCode, string(body))
	}
	if strings.Contains(string(body), `"error":true`) {
		t.Fatalf("same-origin create error body = %s", string(body))
	}

	var imageId string
	rec = uploadMultipart(t, engine, "file", "phone.png", testPNG())
	imageResp := decodeResp[imageMetaResp](t, rec)
	if imageResp.Error {
		t.Fatalf("upload image: %+v", imageResp)
	}
	imageId = imageResp.Data.Id
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/ticket/image?id="+url.QueryEscape(imageId), nil)
	req.Header.Set("Cookie", cookie)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("remote image download: %v", err)
	}
	imageBody, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !bytes.Equal(imageBody, testPNG()) {
		t.Fatalf("remote image download = %d len %d, want 200 PNG bytes", res.StatusCode, len(imageBody))
	}

	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/ticket/events", nil)
	req.Header.Set("Cookie", cookie)
	eventsResp, err := (&http.Client{}).Do(req)
	if err != nil {
		t.Fatalf("remote events: %v", err)
	}
	if eventsResp.StatusCode != http.StatusOK || !strings.HasPrefix(eventsResp.Header.Get("Content-Type"), "text/event-stream") {
		eventsResp.Body.Close()
		t.Fatalf("remote events = %d Content-Type %q, want 200 event-stream", eventsResp.StatusCode, eventsResp.Header.Get("Content-Type"))
	}
	eventsResp.Body.Close()

	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/ticket/events", nil)
	noCookieResp, err := (&http.Client{}).Do(req)
	if err != nil {
		t.Fatalf("remote events without cookie: %v", err)
	}
	noCookieBody, _ := io.ReadAll(noCookieResp.Body)
	noCookieResp.Body.Close()
	if noCookieResp.StatusCode != http.StatusUnauthorized || len(noCookieBody) != 0 {
		t.Fatalf("remote events without cookie = %d body %q, want 401 empty", noCookieResp.StatusCode, string(noCookieBody))
	}
	if noCookieResp.Header.Get("Content-Type") != "" {
		t.Fatalf("remote 401 Content-Type = %q, want none", noCookieResp.Header.Get("Content-Type"))
	}
}

func TestRemoteLinkDoesNotSurviveRestart(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	_, token := issueRemoteLink(t, engine, "")
	remoteLinks = remote.NewLinkStore()

	rec := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if rec.Code != http.StatusUnauthorized || rec.Body.Len() != 0 {
		t.Fatalf("link after restart = %d body %q, want 401 empty", rec.Code, rec.Body.String())
	}
}

func createRemoteSessionAt(t *testing.T, engine *gin.Engine, now *int64, at int64, remoteAddr, userAgent string) string {
	t.Helper()
	*now = at
	_, token := issueRemoteLink(t, engine, "")
	rec := exchangeRemoteLink(t, engine, token, remoteAddr, userAgent)
	if rec.Code != http.StatusFound {
		t.Fatalf("exchange for %s status = %d body %q, want 302", userAgent, rec.Code, rec.Body.String())
	}
	cookie := rec.Result().Cookies()[0]
	return cookie.Name + "=" + cookie.Value
}

type remoteSessionItemRes struct {
	ID         string `json:"id"`
	CreatedAt  int64  `json:"createdAt"`
	LastSeenAt int64  `json:"lastSeenAt"`
	UserAgent  string `json:"userAgent"`
	RemoteAddr string `json:"remoteAddr"`
}

type remoteSessionsRes struct {
	Sessions []remoteSessionItemRes `json:"sessions"`
}

const remoteSessionNotFoundCode = "REMOTE_SESSION_NOT_FOUND"

func listRemoteSessions(t *testing.T, engine *gin.Engine) []remoteSessionItemRes {
	t.Helper()
	rec := serveRemote(t, engine, http.MethodGet, "/remote/sessions", "127.0.0.1:50000", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /remote/sessions status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	resp := decodeRemoteResp[remoteSessionsRes](t, rec)
	if resp.Error {
		t.Fatalf("GET /remote/sessions error: code %q msg %q", resp.ErrorCode, resp.Msg)
	}
	return resp.Data.Sessions
}

func TestRemoteSessionsListNewestFirstAndPruneExpired(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	first := remoteTestNow
	second := remoteTestNow + 23*60*60*1000
	cookieA := createRemoteSessionAt(t, engine, now, first, "192.168.1.50:5555", "Phone A")
	_ = createRemoteSessionAt(t, engine, now, second, "192.168.1.60:6666", "Laptop B")

	sessions := listRemoteSessions(t, engine)
	if len(sessions) != 2 {
		t.Fatalf("sessions = %+v, want 2", sessions)
	}
	if sessions[0].UserAgent != "Laptop B" || sessions[0].RemoteAddr != "192.168.1.60" {
		t.Fatalf("newest session = %+v, want Laptop B at 192.168.1.60", sessions[0])
	}
	if sessions[0].CreatedAt != second || sessions[0].LastSeenAt != second {
		t.Fatalf("newest session times = created %d lastSeen %d, want %d/%d", sessions[0].CreatedAt, sessions[0].LastSeenAt, second, second)
	}
	if sessions[1].UserAgent != "Phone A" || sessions[1].RemoteAddr != "192.168.1.50" {
		t.Fatalf("older session = %+v, want Phone A at 192.168.1.50", sessions[1])
	}
	if sessions[1].CreatedAt != first {
		t.Fatalf("older session createdAt = %d, want %d", sessions[1].CreatedAt, first)
	}
	if sessions[0].ID == "" || sessions[0].ID == sessions[1].ID {
		t.Fatalf("session ids = %q, %q, want distinct non-empty", sessions[0].ID, sessions[1].ID)
	}
	oldID := sessions[1].ID

	*now = remoteTestNow + remote.SessionTTLMillis
	sessions = listRemoteSessions(t, engine)
	if len(sessions) != 1 || sessions[0].ID == oldID || sessions[0].UserAgent != "Laptop B" {
		t.Fatalf("sessions after first expiry = %+v, want only Laptop B", sessions)
	}
	var oldCount int64
	if err := testDB.Table(remote.TableRemoteSession).Where("id = ?", oldID).Count(&oldCount).Error; err != nil {
		t.Fatalf("count old session: %v", err)
	}
	if oldCount != 0 {
		t.Fatalf("expired session rows = %d, want pruned 0", oldCount)
	}
	expired := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookieA})
	if expired.Code != http.StatusUnauthorized || expired.Body.Len() != 0 {
		t.Fatalf("expired session request = %d body %q, want 401 empty", expired.Code, expired.Body.String())
	}
}

func TestRemoteSessionsListUpdatesLastSeenOnAuthenticatedRequests(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	later := remoteTestNow + 60*60*1000
	*now = later

	rec := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated request status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	sessions := listRemoteSessions(t, engine)
	if len(sessions) != 1 || sessions[0].LastSeenAt != later {
		t.Fatalf("sessions = %+v, want lastSeenAt %d", sessions, later)
	}
	var row remote.RemoteSession
	if err := testDB.Table(remote.TableRemoteSession).First(&row).Error; err != nil {
		t.Fatalf("load session: %v", err)
	}
	if row.ExpiresAt != remoteTestNow+remote.SessionTTLMillis {
		t.Fatalf("expires_at = %d, want fixed %d", row.ExpiresAt, remoteTestNow+remote.SessionTTLMillis)
	}
}

func TestRemoteSessionRevokeValidatesIDAndReportsUnknown(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	id := listRemoteSessions(t, engine)[0].ID

	for _, body := range []string{`{}`, `{"id":""}`, `{"id":"   "}`} {
		rec := serveRemote(t, engine, http.MethodPost, "/remote/sessions/revoke", "127.0.0.1:50000", body, nil)
		resp := decodeRemoteResp[any](t, rec)
		if !resp.Error || resp.ErrorCode != remote.ErrCodeValidationFailed {
			t.Fatalf("revoke %s = %+v, want %s", body, resp, remote.ErrCodeValidationFailed)
		}
	}
	unknown := serveRemote(t, engine, http.MethodPost, "/remote/sessions/revoke", "127.0.0.1:50000", `{"id":"nosuchid"}`, nil)
	resp := decodeRemoteResp[any](t, unknown)
	if !resp.Error || resp.ErrorCode != remoteSessionNotFoundCode {
		t.Fatalf("revoke unknown = %+v, want %s", resp, remoteSessionNotFoundCode)
	}
	if sessions := listRemoteSessions(t, engine); len(sessions) != 1 {
		t.Fatalf("sessions after validation failures = %+v, want 1", sessions)
	}

	revoked := serveRemote(t, engine, http.MethodPost, "/remote/sessions/revoke", "127.0.0.1:50000", `{"id":`+strconv.Quote(id)+`}`, nil)
	if revoked.Code != http.StatusOK {
		t.Fatalf("revoke status = %d body %q, want 200", revoked.Code, revoked.Body.String())
	}
	if resp := decodeRemoteResp[any](t, revoked); resp.Error {
		t.Fatalf("revoke error: %+v", resp)
	}
	if sessions := listRemoteSessions(t, engine); len(sessions) != 0 {
		t.Fatalf("sessions after revoke = %+v, want empty", sessions)
	}
	next := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if next.Code != http.StatusUnauthorized || next.Body.Len() != 0 {
		t.Fatalf("revoked session request = %d body %q, want 401 empty", next.Code, next.Body.String())
	}
}

func TestRemoteSessionRevokeAllRevokesEverySession(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookieA := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	cookieB := createRemoteSessionAt(t, engine, now, remoteTestNow+1000, "192.168.1.60:6666", "Laptop")

	rec := serveRemote(t, engine, http.MethodPost, "/remote/sessions/revoke-all", "127.0.0.1:50000", `{}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("revoke-all status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	if resp := decodeRemoteResp[any](t, rec); resp.Error {
		t.Fatalf("revoke-all error: %+v", resp)
	}
	if sessions := listRemoteSessions(t, engine); len(sessions) != 0 {
		t.Fatalf("sessions after revoke-all = %+v, want empty", sessions)
	}
	var count int64
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("remote_session rows = %d, want 0", count)
	}
	for _, cookie := range []string{cookieA, cookieB} {
		next := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
		if next.Code != http.StatusUnauthorized || next.Body.Len() != 0 {
			t.Fatalf("session after revoke-all = %d body %q, want 401 empty", next.Code, next.Body.String())
		}
	}
}

func TestRemoteSessionManagementEndpointsAreLocalOnly(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")

	for _, req := range []struct{ method, path, body string }{
		{http.MethodGet, "/remote/sessions", ""},
		{http.MethodPost, "/remote/sessions/revoke", `{"id":"nosuchid"}`},
		{http.MethodPost, "/remote/sessions/revoke-all", `{}`},
	} {
		rec := serveRemote(t, engine, req.method, req.path, "192.168.1.50:5555", req.body, map[string]string{"Cookie": cookie})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("remote %s %s = %d body %q, want 403", req.method, req.path, rec.Code, rec.Body.String())
		}
		resp := decodeRemoteResp[any](t, rec)
		if !resp.Error || resp.ErrorCode != remote.ErrCodeLocalOnly {
			t.Fatalf("remote %s %s = %+v, want %s", req.method, req.path, resp, remote.ErrCodeLocalOnly)
		}
	}
	if sessions := listRemoteSessions(t, engine); len(sessions) != 1 {
		t.Fatalf("sessions after remote management attempts = %+v, want 1", sessions)
	}
}

func TestRemoteSignOutRevokesOwnSessionAndClearsCookie(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookieA := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	cookieB := createRemoteSessionAt(t, engine, now, remoteTestNow+1000, "192.168.1.60:6666", "Laptop")

	rec := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "192.168.1.50:5555", `{}`, map[string]string{"Cookie": cookieA})
	if rec.Code != http.StatusOK {
		t.Fatalf("sign-out status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	if resp := decodeRemoteResp[any](t, rec); resp.Error {
		t.Fatalf("sign-out error: %+v", resp)
	}
	var cleared *http.Cookie
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == remote.SessionCookieName {
			cleared = cookie
		}
	}
	if cleared == nil {
		t.Fatalf("sign-out response did not set %s cookie; headers %v", remote.SessionCookieName, rec.Header())
	}
	if cleared.MaxAge >= 0 && (cleared.Expires.IsZero() || cleared.Expires.After(time.UnixMilli(remoteTestNow))) {
		t.Fatalf("sign-out cookie = %+v, want cleared MaxAge/Expires", cleared)
	}
	if cleared.Path != "/" || !cleared.HttpOnly || !cleared.Secure || cleared.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cleared cookie attrs = path %q httpOnly %v secure %v sameSite %v, want Secure true", cleared.Path, cleared.HttpOnly, cleared.Secure, cleared.SameSite)
	}

	next := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookieA})
	if next.Code != http.StatusUnauthorized || next.Body.Len() != 0 {
		t.Fatalf("signed-out session request = %d body %q, want 401 empty", next.Code, next.Body.String())
	}
	other := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.60:6666", "", map[string]string{"Cookie": cookieB})
	if other.Code != http.StatusOK {
		t.Fatalf("other session request = %d body %q, want 200", other.Code, other.Body.String())
	}
}

func TestRemoteSignOutClearsCookieWithoutValidSession(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	expiredCookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	*now = remoteTestNow + remote.SessionTTLMillis + 1

	for _, tc := range []struct {
		name   string
		header map[string]string
	}{
		{name: "missing cookie"},
		{name: "unknown cookie", header: map[string]string{"Cookie": remote.SessionCookieName + "=unknown-token"}},
		{name: "expired cookie", header: map[string]string{"Cookie": expiredCookie}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "192.168.1.50:5555", `{}`, tc.header)
			if rec.Code != http.StatusOK {
				t.Fatalf("sign-out status = %d body %q, want 200", rec.Code, rec.Body.String())
			}
			if resp := decodeRemoteResp[any](t, rec); resp.Error {
				t.Fatalf("sign-out error: %+v", resp)
			}
			var cleared *http.Cookie
			for _, cookie := range rec.Result().Cookies() {
				if cookie.Name == remote.SessionCookieName {
					cleared = cookie
				}
			}
			if cleared == nil {
				t.Fatalf("sign-out response did not set %s cookie; headers %v", remote.SessionCookieName, rec.Header())
			}
			if cleared.MaxAge > 0 || cleared.MaxAge == 0 && cleared.Expires.IsZero() {
				t.Fatalf("sign-out cookie = %+v, want cleared MaxAge/Expires", cleared)
			}
			if cleared.Path != "/" || !cleared.HttpOnly || !cleared.Secure || cleared.SameSite != http.SameSiteLaxMode {
				t.Fatalf("cleared cookie attrs = path %q httpOnly %v secure %v sameSite %v, want Secure true", cleared.Path, cleared.HttpOnly, cleared.Secure, cleared.SameSite)
			}
		})
	}
}

func TestRemoteSignOutClearsCookieWhileRemoteAccessDisabled(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	staleCookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	if err := remote.SetRemoteEnabled(miso.EmptyRail(), testDB, false); err != nil {
		t.Fatalf("disable remote access: %v", err)
	}

	rec := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "192.168.1.50:5555", `{}`, map[string]string{"Cookie": staleCookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("disabled sign-out status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	if resp := decodeRemoteResp[any](t, rec); resp.Error {
		t.Fatalf("disabled sign-out error: %+v", resp)
	}
	var cleared *http.Cookie
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == remote.SessionCookieName {
			cleared = cookie
		}
	}
	if cleared == nil {
		t.Fatalf("disabled sign-out did not set %s cookie; headers %v", remote.SessionCookieName, rec.Header())
	}
	if cleared.MaxAge > 0 || cleared.MaxAge == 0 && cleared.Expires.IsZero() {
		t.Fatalf("disabled sign-out cookie = %+v, want cleared MaxAge/Expires", cleared)
	}
	still := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": staleCookie})
	if still.Code != http.StatusUnauthorized || still.Body.Len() != 0 {
		t.Fatalf("disabled session request = %d body %q, want 401 empty", still.Code, still.Body.String())
	}
}

func TestRemoteSignOutRejectsCrossOriginWithoutSession(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()

	for _, origin := range []string{"http://evil.local", "not-a-url", "https://other.local:7788"} {
		t.Run(origin, func(t *testing.T) {
			rec := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "192.168.1.50:5555", `{}`, map[string]string{"Origin": origin})
			if rec.Code != http.StatusForbidden {
				t.Fatalf("cross-origin sign-out status = %d body %q, want 403", rec.Code, rec.Body.String())
			}
			resp := decodeRemoteResp[any](t, rec)
			if !resp.Error || resp.ErrorCode != remote.ErrCodeOriginNotAllowed {
				t.Fatalf("cross-origin sign-out = %+v, want %s", resp, remote.ErrCodeOriginNotAllowed)
			}
			if cookies := rec.Header().Values("Set-Cookie"); len(cookies) != 0 {
				t.Fatalf("cross-origin sign-out Set-Cookie = %v, want none", cookies)
			}
		})
	}

	sameOrigin := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "192.168.1.50:5555", `{}`, map[string]string{"Origin": "https://box.local:7788"})
	if sameOrigin.Code != http.StatusOK {
		t.Fatalf("same-origin sign-out status = %d body %q, want 200", sameOrigin.Code, sameOrigin.Body.String())
	}
}

func TestRemoteSignOutLoopbackIsNoOpSuccess(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")

	rec := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "127.0.0.1:50000", `{}`, map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback sign-out status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	if resp := decodeRemoteResp[any](t, rec); resp.Error {
		t.Fatalf("loopback sign-out error: %+v", resp)
	}
	if cookies := rec.Header().Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("loopback sign-out Set-Cookie = %v, want none", cookies)
	}
	still := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if still.Code != http.StatusOK {
		t.Fatalf("session after loopback sign-out = %d body %q, want 200", still.Code, still.Body.String())
	}
	noCookie := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "127.0.0.1:50000", `{}`, nil)
	if noCookie.Code != http.StatusOK {
		t.Fatalf("loopback sign-out without cookie status = %d body %q, want 200", noCookie.Code, noCookie.Body.String())
	}
	if resp := decodeRemoteResp[any](t, noCookie); resp.Error {
		t.Fatalf("loopback sign-out without cookie error: %+v", resp)
	}
	if cookies := noCookie.Header().Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("loopback sign-out without cookie Set-Cookie = %v, want none", cookies)
	}
}

func openRemoteEvents(t *testing.T, baseURL, cookie string) (*http.Response, chan struct{}) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, baseURL+"/ticket/events", nil)
	if err != nil {
		t.Fatalf("build events request: %v", err)
	}
	req.Header.Set("Cookie", cookie)
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		t.Fatalf("GET /ticket/events: %v", err)
	}
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("GET /ticket/events = %d Content-Type %q body %q, want 200 event-stream", resp.StatusCode, resp.Header.Get("Content-Type"), string(body))
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 1024)
		for {
			if _, err := resp.Body.Read(buf); err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		_ = resp.Body.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	})
	return resp, done
}

func waitStreamClosed(t *testing.T, done chan struct{}, reason string) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatalf("SSE stream stayed open after %s", reason)
	}
}

func TestRevokedRemoteSessionClosesOpenEventStream(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	id := listRemoteSessions(t, engine)[0].ID
	srv := newRemotePeerServer(t, engine, "192.168.1.50")
	_, done := openRemoteEvents(t, srv.URL, cookie)

	rec := serveRemote(t, engine, http.MethodPost, "/remote/sessions/revoke", "127.0.0.1:50000", `{"id":`+strconv.Quote(id)+`}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("revoke status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	waitStreamClosed(t, done, "revoke")
	next := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if next.Code != http.StatusUnauthorized || next.Body.Len() != 0 {
		t.Fatalf("revoked session request = %d body %q, want 401 empty", next.Code, next.Body.String())
	}
}

func TestExpiredRemoteSessionStreamDoesNotPruneOtherExpiredRows(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookieA := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone A")
	_ = createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.60:6666", "Phone B")
	srv := newRemotePeerServer(t, engine, "192.168.1.50")
	_, done := openRemoteEvents(t, srv.URL, cookieA)

	*now = remoteTestNow + remote.SessionTTLMillis
	waitStreamClosed(t, done, "expiry")
	var count int64
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 2 {
		t.Fatalf("expired event stream pruned remote_session rows: count = %d, want 2", count)
	}
	next := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookieA})
	if next.Code != http.StatusUnauthorized || next.Body.Len() != 0 {
		t.Fatalf("expired session request = %d body %q, want 401 empty", next.Code, next.Body.String())
	}
	if err := testDB.Table(remote.TableRemoteSession).Count(&count).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 1 {
		t.Fatalf("expired session request rows = %d, want 1 remaining unrelated expired row", count)
	}
}

func TestRevokeAllRemoteSessionsClosesOpenEventStream(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	srv := newRemotePeerServer(t, engine, "192.168.1.50")
	_, done := openRemoteEvents(t, srv.URL, cookie)

	rec := serveRemote(t, engine, http.MethodPost, "/remote/sessions/revoke-all", "127.0.0.1:50000", `{}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("revoke-all status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	waitStreamClosed(t, done, "revoke-all")
}

func TestRemoteSignOutClosesOwnOpenEventStream(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookieA := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	cookieB := createRemoteSessionAt(t, engine, now, remoteTestNow+1000, "192.168.1.60:6666", "Laptop")
	srvA := newRemotePeerServer(t, engine, "192.168.1.50")
	srvB := newRemotePeerServer(t, engine, "192.168.1.60")
	_, doneA := openRemoteEvents(t, srvA.URL, cookieA)
	_, doneB := openRemoteEvents(t, srvB.URL, cookieB)

	rec := serveRemote(t, engine, http.MethodPost, "/remote/session/sign-out", "192.168.1.50:5555", `{}`, map[string]string{"Cookie": cookieA})
	if rec.Code != http.StatusOK {
		t.Fatalf("sign-out status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	waitStreamClosed(t, doneA, "sign-out")
	select {
	case <-doneB:
		t.Fatal("other session event stream closed by sign-out")
	case <-time.After(300 * time.Millisecond):
	}
	other := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.60:6666", "", map[string]string{"Cookie": cookieB})
	if other.Code != http.StatusOK {
		t.Fatalf("other session request = %d body %q, want 200", other.Code, other.Body.String())
	}
}

func expectRemoteEvent(t *testing.T, sub *ticketSubscriber, wantEvent string) {
	t.Helper()
	timeout := time.After(2 * time.Second)
	event := ""
	for {
		select {
		case line, ok := <-sub.lines:
			if !ok {
				t.Fatalf("SSE stream closed before %s event", wantEvent)
			}
			switch {
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
			case line == "" && event != "":
				if event != wantEvent {
					t.Fatalf("event = %q, want %q", event, wantEvent)
				}
				return
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s event", wantEvent)
		}
	}
}

func TestRemoteLinkExchangeEmitsRemoteLinkUsedEvent(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	srv := httptest.NewServer(engine)
	t.Cleanup(srv.Close)
	sub := openTicketEvents(t, srv.URL)

	_, token := issueRemoteLink(t, engine, "")
	assertNoTicketEvent(t, sub, 100*time.Millisecond)
	rec := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if rec.Code != http.StatusFound {
		t.Fatalf("exchange status = %d body %q, want 302", rec.Code, rec.Body.String())
	}
	expectRemoteEvent(t, sub, "remote-link-used")
	assertNoTicketEvent(t, sub, 50*time.Millisecond)

	reused := exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if reused.Code != http.StatusUnauthorized {
		t.Fatalf("reused exchange status = %d, want 401", reused.Code)
	}
	assertNoTicketEvent(t, sub, 100*time.Millisecond)
}

func TestRemoteAccessDisabledByDefaultRejectsNonLoopback(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	if err := testDB.Exec("DELETE FROM remote_setting").Error; err != nil {
		t.Fatalf("clear remote setting: %v", err)
	}
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback /remote/status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	status := decodeRemoteResp[RemoteStatusRes](t, rec)
	if status.Error || status.Data.Enabled {
		t.Fatalf("default remote status = %+v, want enabled false", status)
	}
	for _, path := range []string{"/ticket/list", "/static/index.htm", "/remote/connect?token=abc"} {
		rec := serveRemote(t, engine, http.MethodGet, path, "192.168.1.50:5555", "", nil)
		if rec.Code != http.StatusUnauthorized || rec.Body.Len() != 0 {
			t.Fatalf("disabled remote GET %s = %d body %q, want 401 empty", path, rec.Code, rec.Body.String())
		}
	}
	if rec := serveRemote(t, engine, http.MethodGet, "/ticket/list", "127.0.0.1:50000", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("loopback /ticket/list while disabled = %d, want 200", rec.Code)
	}
	rec = serveRemote(t, engine, http.MethodPost, "/remote/link", "127.0.0.1:50000", `{}`, nil)
	linkResp := decodeRemoteResp[RemoteLinkRes](t, rec)
	if !linkResp.Error || linkResp.ErrorCode != remote.ErrCodeRemoteUnavailable {
		t.Fatalf("POST /remote/link while disabled = %+v, want error %s", linkResp, remote.ErrCodeRemoteUnavailable)
	}
}

func TestRemoteEnabledToggleControlsAccessAndRevokesSessions(t *testing.T) {
	resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()

	rec := serveRemote(t, engine, http.MethodPost, "/remote/enabled", "127.0.0.1:50000", `{"enabled":false}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	rec = serveRemote(t, engine, http.MethodPost, "/remote/enabled", "127.0.0.1:50000", `{"enabled":true}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("enable status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	rec = serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil)
	status := decodeRemoteResp[RemoteStatusRes](t, rec)
	if status.Error || !status.Data.Enabled {
		t.Fatalf("remote status after enable = %+v, want enabled true", status)
	}

	cookie := createRemoteSessionAt(t, engine, func() *int64 { n := remoteTestNow; return &n }(), remoteTestNow, "192.168.1.50:5555", "Phone")
	if rec := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie}); rec.Code != http.StatusOK {
		t.Fatalf("enabled remote request = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	rec = serveRemote(t, engine, http.MethodPost, "/remote/enabled", "192.168.1.50:5555", `{"enabled":false}`, map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusForbidden || rec.Body.Len() == 0 || !strings.Contains(rec.Body.String(), remote.ErrCodeLocalOnly) {
		t.Fatalf("remote toggle endpoint = %d body %q, want 403 %s", rec.Code, rec.Body.String(), remote.ErrCodeLocalOnly)
	}

	_, token := issueRemoteLink(t, engine, "")
	rec = serveRemote(t, engine, http.MethodPost, "/remote/enabled", "127.0.0.1:50000", `{"enabled":false}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable status = %d body %q, want 200", rec.Code, rec.Body.String())
	}
	if sessions := listRemoteSessions(t, engine); len(sessions) != 0 {
		t.Fatalf("sessions after disable = %d, want 0", len(sessions))
	}
	rec = serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if rec.Code != http.StatusUnauthorized || rec.Body.Len() != 0 {
		t.Fatalf("disabled remote request = %d body %q, want 401 empty", rec.Code, rec.Body.String())
	}
	rec = exchangeRemoteLink(t, engine, token, "192.168.1.50:5555", "Phone")
	if rec.Code != http.StatusUnauthorized || rec.Body.Len() != 0 {
		t.Fatalf("disabled link exchange = %d body %q, want 401 empty", rec.Code, rec.Body.String())
	}
	rec = serveRemote(t, engine, http.MethodGet, "/remote/status", "127.0.0.1:50000", "", nil)
	status = decodeRemoteResp[RemoteStatusRes](t, rec)
	if status.Error || status.Data.Enabled {
		t.Fatalf("remote status after disable = %+v, want enabled false", status)
	}
}

func TestExpiredRemoteSessionClosesOpenEventStream(t *testing.T) {
	now := resetRemoteTest(t, "0.0.0.0", 17788, remoteTestBaseUrl)
	engine := newRouter()
	cookie := createRemoteSessionAt(t, engine, now, remoteTestNow, "192.168.1.50:5555", "Phone")
	srv := newRemotePeerServer(t, engine, "192.168.1.50")
	_, done := openRemoteEvents(t, srv.URL, cookie)

	*now = remoteTestNow + remote.SessionTTLMillis
	waitStreamClosed(t, done, "expiry")
	next := serveRemote(t, engine, http.MethodGet, "/ticket/list", "192.168.1.50:5555", "", map[string]string{"Cookie": cookie})
	if next.Code != http.StatusUnauthorized || next.Body.Len() != 0 {
		t.Fatalf("expired session request = %d body %q, want 401 empty", next.Code, next.Body.String())
	}
}
