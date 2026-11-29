package middleware

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

// floatSlack absorbs float64 rounding in the token arithmetic.
const floatSlack = 1e-6

// limiterModel logs allowed requests per IP; every invariant is derived from that log.
type limiterModel struct {
	lim        *IPRateLimiter
	now        time.Time
	ips        []string
	allowed    map[string][]time.Time
	retryAt    map[string]time.Time
	tokenEvery time.Duration
}

// gap draws a wait scaled to a fraction of a token, one token, or a full bucket refill.
func (m *limiterModel) gap(t *rapid.T) time.Duration {
	scale := rapid.SampledFrom([]time.Duration{
		time.Millisecond, m.tokenEvery, time.Duration(m.lim.capacity) * m.tokenEvery,
	}).Draw(t, "scale")
	return time.Duration(rapid.Int64Range(0, int64(scale)).Draw(t, "gap"))
}

func (m *limiterModel) request(t *rapid.T) {
	m.now = m.now.Add(m.gap(t))
	m.allow(t, rapid.SampledFrom(m.ips).Draw(t, "ip"))
}

// burst models one client hammering the endpoint, the only way to drain a bucket within rapid's step budget.
func (m *limiterModel) burst(t *rapid.T) {
	ip := rapid.SampledFrom(m.ips).Draw(t, "ip")
	for range rapid.IntRange(2, 2*int(m.lim.capacity)+2).Draw(t, "requests") {
		m.now = m.now.Add(m.gap(t) / 10)
		m.allow(t, ip)
	}
}

// retry waits exactly the advertised retry-after of a denied IP, after which the request must pass.
func (m *limiterModel) retry(t *rapid.T) {
	if len(m.retryAt) == 0 {
		t.Skip("no denied ip to retry")
	}
	ip := rapid.SampledFrom(m.ips).Filter(func(ip string) bool { return !m.retryAt[ip].IsZero() }).Draw(t, "ip")
	if at := m.retryAt[ip]; m.now.Before(at) {
		m.now = at
	}
	require.True(t, m.allow(t, ip), "%s still denied after waiting its retry-after", ip)
}

func (m *limiterModel) allow(t *rapid.T, ip string) bool {
	ok, retryAfter := m.lim.Allow(ip)
	if !ok {
		require.Positive(t, retryAfter, "%s denied without a retry-after", ip)
		m.retryAt[ip] = m.now.Add(retryAfter)
		return false
	}

	require.Zero(t, retryAfter, "%s allowed with a retry-after", ip)
	delete(m.retryAt, ip)
	m.allowed[ip] = append(m.allowed[ip], m.now)
	m.checkWindows(t, ip)
	return true
}

// checkWindows asserts that no window ending now admitted more than burst + rate × window length.
func (m *limiterModel) checkWindows(t *rapid.T, ip string) {
	hist := m.allowed[ip]
	for i, start := range hist {
		count := float64(len(hist) - i)
		limit := m.lim.capacity + m.now.Sub(start).Seconds()*m.lim.rate
		require.LessOrEqual(t, count, limit+floatSlack, "%s admitted %v requests since %v, limit %v", ip, count, start, limit)
	}
}

func (m *limiterModel) check(t *rapid.T) {
	for ip, bucket := range m.lim.clients {
		require.GreaterOrEqual(t, bucket.tokens, -floatSlack, "%s has negative tokens", ip)
		require.LessOrEqual(t, bucket.tokens, m.lim.capacity+floatSlack, "%s exceeds bucket capacity", ip)
	}
}

func TestIPRateLimiterStateMachine(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ratePerMinute := rapid.IntRange(1, 120).Draw(t, "ratePerMinute")
		burst := rapid.IntRange(1, 30).Draw(t, "burst")

		m := &limiterModel{
			lim:        NewIPRateLimiter(ratePerMinute, burst),
			now:        time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			ips:        []string{"10.0.0.1", "10.0.0.2", "2001:db8::1"},
			allowed:    map[string][]time.Time{},
			retryAt:    map[string]time.Time{},
			tokenEvery: time.Minute / time.Duration(ratePerMinute),
		}
		m.lim.now = func() time.Time { return m.now }

		t.Repeat(map[string]func(*rapid.T){
			"request": m.request,
			"burst":   m.burst,
			"retry":   m.retry,
			"":        m.check,
		})
	})
}
