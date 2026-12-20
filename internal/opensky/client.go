package opensky

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/wick/desktop-flightboard/internal/domain"
)

// Client is an OpenSky REST client.
type Client struct {
	baseURL string
	tokens  *TokenManager
	http    *http.Client
}

// NewClient creates a client. baseURL overrides the API root (useful for tests).
func NewClient(baseURL string, tokens *TokenManager) *Client {
	if baseURL == "" {
		baseURL = "https://opensky-network.org/api"
	}
	return &Client{
		baseURL: baseURL,
		tokens:  tokens,
		http:    &http.Client{},
	}
}

type statesResponse struct {
	Time   int64            `json:"time"`
	States [][]any          `json:"states"`
}

// States fetches state vectors for a radius around lat/lon.
func (c *Client) States(ctx context.Context, lat, lon, radiusMiles float64) ([]domain.Flight, error) {
	minLat, maxLat, minLon, maxLon := BoundingBox(lat, lon, radiusMiles)
	params := url.Values{}
	params.Set("lamin", fmtFloat(minLat))
	params.Set("lomin", fmtFloat(minLon))
	params.Set("lamax", fmtFloat(maxLat))
	params.Set("lomax", fmtFloat(maxLon))

	u := c.baseURL + "/states/all?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	if c.tokens != nil {
		tok, err := c.tokens.Token(ctx)
		if err != nil {
			return nil, err
		}
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		retry := resp.Header.Get("X-Rate-Limit-Retry-After-Seconds")
		secs, _ := strconv.Atoi(retry)
		if secs <= 0 {
			secs = 10
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(secs) * time.Second):
		}
		// retry once
		resp2, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp2.Body.Close()
		resp = resp2
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("opensky states: %s", resp.Status)
	}

	var sr statesResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, err
	}

	out := make([]domain.Flight, 0, len(sr.States))
	for _, s := range sr.States {
		f, ok := mapState(s)
		if !ok {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

func mapState(s []any) (domain.Flight, bool) {
	if len(s) < 17 {
		return domain.Flight{}, false
	}
	f := domain.Flight{}
	get := func(i int) (any, bool) {
		if i >= len(s) {
			return nil, false
		}
		return s[i], true
	}
	if v, ok := get(0); ok {
		if sv, ok := v.(string); ok {
			f.ICAO24 = sv
		}
	}
	if v, ok := get(1); ok {
		if sv, ok := v.(string); ok {
			f.Callsign = trimSpace(sv)
		}
	}
	if v, ok := get(2); ok {
		if sv, ok := v.(string); ok {
			f.OriginCountry = sv
		}
	}
	if v, ok := get(3); ok {
		if fv, ok := v.(float64); ok {
			f.LastPosition = int64(fv)
		}
	}
	if v, ok := get(4); ok {
		if fv, ok := v.(float64); ok {
			f.LastContact = int64(fv)
		}
	}
	if v, ok := get(5); ok {
		if fv, ok := v.(float64); ok {
			f.Longitude = &fv
		}
	}
	if v, ok := get(6); ok {
		if fv, ok := v.(float64); ok {
			f.Latitude = &fv
		}
	}
	if v, ok := get(7); ok {
		if fv, ok := v.(float64); ok {
			f.BaroAltitude = &fv
		}
	}
	if v, ok := get(8); ok {
		if bv, ok := v.(bool); ok {
			f.OnGround = bv
		}
	}
	if v, ok := get(9); ok {
		if fv, ok := v.(float64); ok {
			f.Velocity = &fv
		}
	}
	if v, ok := get(10); ok {
		if fv, ok := v.(float64); ok {
			f.TrueTrack = &fv
		}
	}
	if v, ok := get(11); ok {
		if fv, ok := v.(float64); ok {
			f.VerticalRate = &fv
		}
	}
	if v, ok := get(14); ok {
		if sv, ok := v.(string); ok {
			f.Squawk = sv
		}
	}
	if v, ok := get(17); ok {
		if fv, ok := v.(float64); ok {
			f.Category = int(fv)
		}
	}
	return f, true
}

func trimSpace(s string) string {
	return strings.TrimSpace(s)
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', 6, 64)
}
