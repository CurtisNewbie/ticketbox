package web

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/CurtisNewbie/ticketbox/internal/config"
	"github.com/CurtisNewbie/ticketbox/internal/remote"
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
	"github.com/gin-gonic/gin"
)

const (
	remoteStatusPath            = "/remote/status"
	remoteLinkPath              = "/remote/link"
	remoteLinkQRPath            = "/remote/link/qr"
	remoteConnectPath           = "/remote/connect"
	remoteEnabledPath           = "/remote/enabled"
	remoteSessionsPath          = "/remote/sessions"
	remoteSessionsRevokePath    = "/remote/sessions/revoke"
	remoteSessionsRevokeAllPath = "/remote/sessions/revoke-all"
	remoteSignOutPath           = "/remote/session/sign-out"
)

var (
	remoteNow   = func() int64 { return time.Now().UnixMilli() }
	remoteLinks = remote.NewLinkStore()
)

type remoteAuthContextKey struct{}

type remoteAuthSession struct {
	Session remote.RemoteSession
	Token   string
}

func withRemoteAuthSession(r *http.Request, session remote.RemoteSession, token string) *http.Request {
	ctx := context.WithValue(r.Context(), remoteAuthContextKey{}, remoteAuthSession{Session: session, Token: token})
	return r.WithContext(ctx)
}

func remoteAuthSessionFromRequest(r *http.Request) (remoteAuthSession, bool) {
	session, ok := r.Context().Value(remoteAuthContextKey{}).(remoteAuthSession)
	return session, ok
}

type RemoteStatusRes struct {
	Local            bool     `json:"local"`
	RemoteListening  bool     `json:"remoteListening"`
	Enabled          bool     `json:"enabled"`
	BaseUrl          string   `json:"baseUrl"`
	Candidates       []string `json:"candidates"`
	SessionExpiresAt int64    `json:"sessionExpiresAt,omitempty"`
}

type RemoteEnabledReq struct {
	Enabled bool `json:"enabled"`
}

type RemoteLinkReq struct {
	BaseUrl string `json:"baseUrl"`
}

type RemoteLinkRes struct {
	URL       string `json:"url"`
	ExpiresAt int64  `json:"expiresAt"`
}

type RemoteSessionRes struct {
	ID         string `json:"id"`
	CreatedAt  int64  `json:"createdAt"`
	LastSeenAt int64  `json:"lastSeenAt"`
	UserAgent  string `json:"userAgent"`
	RemoteAddr string `json:"remoteAddr"`
}

type RemoteSessionsRes struct {
	Sessions []RemoteSessionRes `json:"sessions"`
}

type RemoteSessionRevokeReq struct {
	ID string `json:"id"`
}

// misoapi-http: GET /remote/status
// misoapi-desc: Describe local or remote access status and One-time Link origin candidates
func RemoteStatus(inb *miso.Inbound) (RemoteStatusRes, error) {
	enabled, err := remote.RemoteEnabled(inb.Rail(), sqlite.GetDB())
	if err != nil {
		return RemoteStatusRes{}, err
	}
	candidates := remote.Candidates(inb.Rail(), miso.GetPropStr(config.PropRemoteBaseUrl))
	if candidates == nil {
		candidates = []string{}
	}
	baseUrl := ""
	if len(candidates) > 0 {
		baseUrl = candidates[0]
	}
	local := remote.IsLoopbackRequest(inb.Request())
	sessionExpiresAt := int64(0)
	if !local {
		if auth, ok := remoteAuthSessionFromRequest(inb.Request()); ok {
			sessionExpiresAt = auth.Session.ExpiresAt
		}
	}
	return RemoteStatusRes{
		Local:            local,
		RemoteListening:  remote.RemoteListening(),
		Enabled:          enabled,
		BaseUrl:          baseUrl,
		Candidates:       candidates,
		SessionExpiresAt: sessionExpiresAt,
	}, nil
}

// misoapi-http: POST /remote/enabled
// misoapi-desc: Enable or disable Remote access (loopback only)
func RemoteSetEnabled(inb *miso.Inbound, req RemoteEnabledReq) (EmptyRes, error) {
	if err := remote.SetRemoteEnabled(inb.Rail(), sqlite.GetDB(), req.Enabled); err != nil {
		return EmptyRes{}, err
	}
	if !req.Enabled {
		if err := remote.RevokeAllSessions(inb.Rail(), sqlite.GetDB()); err != nil {
			return EmptyRes{}, err
		}
		remoteLinks.Clear()
	}
	return EmptyRes{}, nil
}

// misoapi-http: POST /remote/link
// misoapi-desc: Issue a two-minute single-use One-time Link from a chosen origin candidate
func RemoteLink(inb *miso.Inbound, req RemoteLinkReq) (RemoteLinkRes, error) {
	if !remote.RemoteListening() {
		return RemoteLinkRes{}, errs.NewErrfCode(remote.ErrCodeRemoteUnavailable, "Remote access is unavailable while server.host is loopback")
	}
	enabled, err := remote.RemoteEnabled(inb.Rail(), sqlite.GetDB())
	if err != nil {
		return RemoteLinkRes{}, err
	}
	if !enabled {
		return RemoteLinkRes{}, errs.NewErrfCode(remote.ErrCodeRemoteUnavailable, "Remote access is disabled")
	}
	candidates := remote.Candidates(inb.Rail(), miso.GetPropStr(config.PropRemoteBaseUrl))
	if len(candidates) == 0 {
		return RemoteLinkRes{}, errs.NewErrfCode(remote.ErrCodeRemoteUnavailable, "No LAN address is available for a One-time Link")
	}
	origin := strings.TrimSpace(req.BaseUrl)
	if origin == "" {
		origin = candidates[0]
	} else if !slices.Contains(candidates, origin) {
		return RemoteLinkRes{}, errs.NewErrfCode(remote.ErrCodeValidationFailed, "baseUrl must be one of the candidate origins")
	}
	issued, err := remoteLinks.Issue(origin, remoteNow())
	if err != nil {
		return RemoteLinkRes{}, err
	}
	return RemoteLinkRes{URL: issued.URL, ExpiresAt: issued.ExpiresAt}, nil
}

// misoapi-http: GET /remote/link/qr
// misoapi-desc: Render the current active One-time Link as an SVG QR code
// misoapi-raw
func RemoteLinkQR(inb *miso.Inbound) {
	linkUrl, ok := remoteLinks.CurrentURL(remoteNow())
	if !ok {
		inb.HandleResult(nil, errs.NewErrfCode(remote.ErrCodeLinkNotFound, "No active One-time Link"))
		return
	}
	svg, err := remote.RenderQRCodeSVG(linkUrl)
	if err != nil {
		inb.HandleResult(nil, err)
		return
	}
	w := inb.Writer()
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(svg); err != nil {
		inb.Rail().Warnf("Failed to write One-time Link QR: %v", err)
	}
}

// misoapi-http: GET /remote/connect
// misoapi-desc: Exchange a One-time Link token for a Remote Session cookie and redirect to the web page
// misoapi-query: token: One-time Link token
// misoapi-raw
func RemoteConnect(inb *miso.Inbound) {
	r := inb.Request()
	token := strings.TrimSpace(inb.Query("token"))
	if token == "" {
		inb.Writer().WriteHeader(http.StatusUnauthorized)
		return
	}
	now := remoteNow()
	_, sessionToken, ok, err := remoteLinks.Exchange(inb.Rail(), sqlite.GetDB(), token, now, r.UserAgent(), remote.PeerIP(r.RemoteAddr))
	if err != nil {
		inb.Rail().Errorf("Failed to exchange One-time Link: %v", err)
		inb.Writer().WriteHeader(http.StatusInternalServerError)
		return
	}
	if !ok {
		inb.Writer().WriteHeader(http.StatusUnauthorized)
		return
	}
	http.SetCookie(inb.Writer(), &http.Cookie{
		Name:     remote.SessionCookieName,
		Value:    sessionToken,
		Path:     "/",
		Expires:  time.UnixMilli(now + remote.SessionTTLMillis),
		MaxAge:   int(remote.SessionTTLMillis / 1000),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	inb.Writer().Header().Set("Location", "/static/index.htm")
	inb.Writer().WriteHeader(http.StatusFound)
}

// misoapi-http: GET /remote/sessions
// misoapi-desc: List unexpired Remote Sessions newest first
func RemoteSessions(inb *miso.Inbound) (RemoteSessionsRes, error) {
	rows, err := remote.ListSessions(inb.Rail(), sqlite.GetDB(), remoteNow())
	if err != nil {
		return RemoteSessionsRes{}, err
	}
	sessions := make([]RemoteSessionRes, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, RemoteSessionRes{
			ID:         row.ID,
			CreatedAt:  row.CreatedAt,
			LastSeenAt: row.LastSeenAt,
			UserAgent:  row.UserAgent,
			RemoteAddr: row.RemoteAddr,
		})
	}
	return RemoteSessionsRes{Sessions: sessions}, nil
}

// misoapi-http: POST /remote/sessions/revoke
// misoapi-desc: Revoke one Remote Session by id
func RemoteRevokeSession(inb *miso.Inbound, req RemoteSessionRevokeReq) (EmptyRes, error) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return EmptyRes{}, errs.NewErrfCode(remote.ErrCodeValidationFailed, "id is required")
	}
	found, err := remote.RevokeSession(inb.Rail(), sqlite.GetDB(), id)
	if err != nil {
		return EmptyRes{}, err
	}
	if !found {
		return EmptyRes{}, errs.NewErrfCode(remote.ErrCodeSessionNotFound, "Remote Session %s not found", id)
	}
	return EmptyRes{}, nil
}

// misoapi-http: POST /remote/sessions/revoke-all
// misoapi-desc: Revoke every Remote Session
func RemoteRevokeAllSessions(inb *miso.Inbound) (EmptyRes, error) {
	if err := remote.RevokeAllSessions(inb.Rail(), sqlite.GetDB()); err != nil {
		return EmptyRes{}, err
	}
	return EmptyRes{}, nil
}

// misoapi-http: POST /remote/session/sign-out
// misoapi-desc: Sign out the current Remote Session and clear its cookie
func RemoteSignOut(inb *miso.Inbound) (EmptyRes, error) {
	r := inb.Request()
	if remote.IsLoopbackRequest(r) {
		return EmptyRes{}, nil
	}
	if cookie, err := r.Cookie(remote.SessionCookieName); err == nil {
		if _, err := remote.RevokeSessionByToken(inb.Rail(), sqlite.GetDB(), cookie.Value); err != nil {
			return EmptyRes{}, err
		}
	}
	http.SetCookie(inb.Writer(), &http.Cookie{
		Name:     remote.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	return EmptyRes{}, nil
}

func init() {
	miso.AddInterceptor(func(c *gin.Context, next func()) {
		if authorizeRemoteRequest(c) {
			next()
		}
	})
	miso.PreProcessGin(func(rail miso.Rail, engine *gin.Engine) {
		engine.Use(remoteGateMiddleware)
	})
}

func remoteGateMiddleware(c *gin.Context) {
	if c.FullPath() == "" && !authorizeRemoteRequest(c) {
		return
	}
	c.Next()
}

func authorizeRemoteRequest(c *gin.Context) bool {
	r := c.Request
	if remote.IsLoopbackRequest(r) {
		return true
	}
	rail := miso.BuildRail(c)
	if r.Method == http.MethodPost && r.URL.Path == remoteSignOutPath {
		if !sameOrigin(r) {
			c.AbortWithStatusJSON(http.StatusForbidden, miso.ErrorRespWCode(remote.ErrCodeOriginNotAllowed, "Cross-origin request rejected"))
			return false
		}
		return true
	}
	enabled, err := remote.RemoteEnabled(rail, sqlite.GetDB())
	if err != nil {
		rail.Warnf("Remote access setting read failed: %v", err)
		c.AbortWithStatus(http.StatusUnauthorized)
		return false
	}
	if !enabled {
		c.AbortWithStatus(http.StatusUnauthorized)
		return false
	}
	if r.Method == http.MethodGet && r.URL.Path == remoteConnectPath {
		return true
	}
	token := ""
	if cookie, err := r.Cookie(remote.SessionCookieName); err == nil {
		token = cookie.Value
	}
	session, ok, err := remote.Authenticate(rail, sqlite.GetDB(), token, remoteNow())
	if err != nil {
		rail.Warnf("Remote Session validation failed: %v", err)
		c.AbortWithStatus(http.StatusUnauthorized)
		return false
	}
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return false
	}
	if isLocalOnlyRequest(r) {
		c.AbortWithStatusJSON(http.StatusForbidden, miso.ErrorRespWCode(remote.ErrCodeLocalOnly, "Only local access can manage Remote access, One-time Links and Remote Sessions"))
		return false
	}
	if isMutatingMethod(r.Method) && !sameOrigin(r) {
		c.AbortWithStatusJSON(http.StatusForbidden, miso.ErrorRespWCode(remote.ErrCodeOriginNotAllowed, "Cross-origin request rejected"))
		return false
	}
	c.Request = withRemoteAuthSession(r, session, token)
	return true
}

func isLocalOnlyRequest(r *http.Request) bool {
	switch {
	case r.Method == http.MethodPost && r.URL.Path == remoteEnabledPath:
		return true
	case r.Method == http.MethodPost && r.URL.Path == remoteLinkPath:
		return true
	case r.Method == http.MethodGet && r.URL.Path == remoteLinkQRPath:
		return true
	case r.Method == http.MethodGet && r.URL.Path == remoteSessionsPath:
		return true
	case r.Method == http.MethodPost && r.URL.Path == remoteSessionsRevokePath:
		return true
	case r.Method == http.MethodPost && r.URL.Path == remoteSessionsRevokeAllPath:
		return true
	case r.Method == http.MethodGet && r.URL.Path == spawn.AgentChatLocalFilePath:
		return true
	}
	return false
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

func sameOrigin(r *http.Request) bool {
	values := r.Header.Values("Origin")
	if len(values) == 0 {
		return true
	}
	if len(values) != 1 {
		return false
	}
	raw := strings.TrimSpace(values[0])
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Opaque != "" {
		return false
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}
