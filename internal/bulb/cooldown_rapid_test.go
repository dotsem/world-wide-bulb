package bulb

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

// cooldownModel tracks only the successful toggles; every invariant is derived from that log.
type cooldownModel struct {
	c            *Cooldown
	now          time.Time
	actors       []string
	lastGlobal   time.Time
	successes    map[string][]time.Time
	blockedUntil map[string]time.Time
}

// sleep models an idle period long enough to outlast penalties and velocity windows.
func (m *cooldownModel) sleep(t *rapid.T) {
	m.now = m.now.Add(time.Duration(rapid.Int64Range(0, int64(velocityWindow)).Draw(t, "sleep")))
}

// gap draws a short wait, scaled to either the global debounce or the rapid streak window.
func (m *cooldownModel) gap(t *rapid.T) time.Duration {
	scale := rapid.SampledFrom([]time.Duration{
		m.c.globalDebounceTime, m.c.cooldownTime + m.c.rapidStreakWindow,
	}).Draw(t, "scale")
	return time.Duration(rapid.Int64Range(0, int64(scale)).Draw(t, "gap"))
}

func (m *cooldownModel) toggle(t *rapid.T) {
	m.now = m.now.Add(m.gap(t))
	m.attempt(t, rapid.SampledFrom(m.actors).Draw(t, "actor"))
}

// burst models one actor spamming the button, the only way to reach the velocity limit within rapid's step budget.
func (m *cooldownModel) burst(t *rapid.T) {
	actor := rapid.SampledFrom(m.actors).Draw(t, "actor")
	for range rapid.IntRange(2, 3*velocityLimit).Draw(t, "presses") {
		m.now = m.now.Add(m.gap(t))
		m.attempt(t, actor)
	}
}

func (m *cooldownModel) attempt(t *rapid.T, actor string) {
	if _, err := m.c.CheckCanToggle(actor); err != nil {
		return
	}

	require.False(t, m.now.Before(m.blockedUntil[actor]), "%s allowed while still blocked until %v", actor, m.blockedUntil[actor])
	if !m.lastGlobal.IsZero() {
		require.GreaterOrEqual(t, m.now.Sub(m.lastGlobal), m.c.globalDebounceTime, "global debounce broken")
	}
	if hist := m.successes[actor]; len(hist) > 0 {
		require.GreaterOrEqual(t, m.now.Sub(hist[len(hist)-1]), m.c.cooldownTime, "%s toggled inside its cooldown", actor)
	}

	next := m.c.Record(actor)
	m.lastGlobal = m.now
	m.successes[actor] = append(m.successes[actor], m.now)
	m.blockedUntil[actor] = m.now.Add(next)

	require.LessOrEqual(t, m.togglesInWindow(actor), velocityLimit, "%s exceeded the velocity limit", actor)
	require.Equal(t, next, m.c.GetRemainingCooldown(actor), "Record and GetRemainingCooldown disagree")
}

func (m *cooldownModel) togglesInWindow(actor string) int {
	cutoff := m.now.Add(-velocityWindow)
	n := 0
	for _, ts := range m.successes[actor] {
		if ts.After(cutoff) {
			n++
		}
	}
	return n
}

func (m *cooldownModel) check(t *rapid.T) {
	for _, actor := range m.actors {
		remaining, err := m.c.CheckCanToggle(actor)
		require.GreaterOrEqual(t, remaining, time.Duration(0), "%s has negative remaining cooldown", actor)
		require.Equal(t, err == nil, remaining == 0, "%s: err=%v but remaining=%v", actor, err, remaining)
	}
}

func TestCooldownStateMachine(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		cooldownTime := rapid.SampledFrom([]time.Duration{
			50 * time.Millisecond, 500 * time.Millisecond, time.Second, 5 * time.Second, 30 * time.Second,
		}).Draw(t, "cooldown")

		m := &cooldownModel{
			c:            NewCooldown(cooldownTime),
			now:          time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			actors:       []string{"a", "b", "c"},
			successes:    map[string][]time.Time{},
			blockedUntil: map[string]time.Time{},
		}
		m.c.now = func() time.Time { return m.now }

		t.Repeat(map[string]func(*rapid.T){
			"sleep":  m.sleep,
			"toggle": m.toggle,
			"burst":  m.burst,
			"":       m.check,
		})
	})
}
