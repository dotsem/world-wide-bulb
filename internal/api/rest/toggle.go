package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"
	"world-wide-bulb/internal/api/ws"
	"world-wide-bulb/internal/bulb"

	"github.com/gin-gonic/gin"
)

const (
	errKey            = "error"
	errInternalServer = "internal server error"
)

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)

// toggleCountry reads the country Cloudflare resolved for the visitor; XX means unknown, T1 is Tor.
// shortcut: trusts the header like CLIENT_IP_HEADER, a client reaching the app directly can pick any flag; read it from config when another geo source is needed.
// TODO: add other ways of getting country then cloudflare headers
func toggleCountry(c *gin.Context) string {
	code := c.GetHeader("CF-IPCountry")
	if code == "XX" || !countryCode.MatchString(code) {
		return ""
	}
	return code
}

// ToggleResponse defines the response payload for toggling the bulb.
type ToggleResponse struct {
	ID         string    `json:"id"`
	State      bool      `json:"state"`
	CreatedAt  time.Time `json:"created_at"`
	CooldownMs int64     `json:"cooldown_ms"`
}

// PostToggle flips the state of the bulb and broadcasts the change.
func (h *Handler) PostToggle(c *gin.Context) {
	primaryKey, secondaryKey := h.getOrCreateDeviceID(c)

	toggle, remainingTime, err := h.engine.Toggle(c.Request.Context(), h.hasher.Hash(primaryKey), toggleCountry(c))
	if err != nil {
		if errors.Is(err, bulb.ErrCooldown) ||
			errors.Is(err, bulb.ErrGlobalDebounce) ||
			errors.Is(err, bulb.ErrRapidPenalty) ||
			errors.Is(err, bulb.ErrVelocityLimit) {
			remaining := remainingTime
			if remaining <= 0 {
				remaining = h.engine.GetRemainingCooldown(h.hasher.Hash(primaryKey))
			}
			c.JSON(http.StatusTooManyRequests, gin.H{
				errKey:        err.Error(),
				"cooldown_ms": remaining.Milliseconds(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			errKey: errInternalServer,
		})
		return
	}

	if secondaryKey != "" {
		_ = h.engine.RecordCooldown(h.hasher.Hash(secondaryKey))
	}

	if payload, err := json.Marshal(ws.FromToggle(toggle)); err == nil {
		h.hub.Broadcast(payload)
		h.broker.Broadcast("state_changed", payload)
	}

	// note: we publish the ID to everyone & the UUID to the original user
	c.JSON(http.StatusOK, ToggleResponse{
		ID:         toggle.Uuid,
		State:      toggle.State,
		CreatedAt:  toggle.CreatedAt.Time,
		CooldownMs: remainingTime.Milliseconds(),
	})
}
