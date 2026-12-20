package context

import (
	"context"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tnurhidayah24/golang-migration/app/config"
	"github.com/tnurhidayah24/golang-migration/app/exception"
	authService "github.com/tnurhidayah24/golang-migration/app/service/auth"
)

type limits struct {
	mu     sync.Mutex
	reset  time.Time
	counts map[string]int
}

func (l *limits) allow(key string, max int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if !now.Before(l.reset) {
		l.reset = now.Add(time.Minute)
		l.counts = make(map[string]int)
	}
	if l.counts[key] >= max || (len(l.counts) >= 8192 && l.counts[key] == 0) {
		return false
	}
	l.counts[key]++
	return true
}

// Guard shares request and login budgets across transports.
type Guard struct {
	cfg      config.API
	sessions *authService.Service
	limit    limits
	slots    chan struct{}
}

func NewGuard(sessions *authService.Service, cfg config.API) *Guard {
	return &Guard{sessions: sessions, cfg: cfg, slots: make(chan struct{}, 4)}
}
func clientIP(r *http.Request) string { ip, _, _ := net.SplitHostPort(r.RemoteAddr); return ip }

func (g *Guard) Begin(w http.ResponseWriter, r *http.Request, query, jsonBody bool) ([]byte, error) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if !g.limit.allow("api:"+clientIP(r), g.cfg.RequestLimit) {
		return nil, exception.ErrRate
	}
	if !query && r.URL.RawQuery != "" {
		return nil, exception.ErrValidation
	}
	if !jsonBody {
		if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
			return nil, exception.ErrValidation
		}
		return nil, nil
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
		return nil, exception.ErrMedia
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var oversized *http.MaxBytesError
		if errors.As(err, &oversized) {
			return nil, exception.ErrSize
		}
		return nil, exception.ErrJSON
	}
	return body, nil
}

func (g *Guard) LoginSlot(r *http.Request) (func(), error) {
	if !g.limit.allow("login:"+clientIP(r), g.cfg.LoginLimit) {
		return nil, exception.ErrRate
	}
	select {
	case g.slots <- struct{}{}:
		return func() { <-g.slots }, nil
	default:
		return nil, exception.ErrRate
	}
}

func (g *Guard) Authorize(ctx context.Context, r *http.Request, role string) (context.Context, error) {
	scheme, raw, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if len(r.Header.Values("Authorization")) != 1 || !ok || !strings.EqualFold(scheme, "Bearer") {
		return nil, exception.ErrUnauthorized
	}
	ctx, err := g.sessions.Authenticate(ctx, raw)
	if err != nil {
		return nil, err
	}
	user, ok := authService.CurrentUser(ctx)
	if !ok || (role != "" && user.Role != role) {
		return nil, exception.ErrForbidden
	}
	return ctx, nil
}
