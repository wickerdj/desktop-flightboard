package opensky

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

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
	// convert miles to degrees
	degLat := radiusMiles / 69.0
	degLon := radiusMiles / (69.0 * cosDeg(lat))
	if degLon < 0 {
		degLon = -degLon
	}

	params := url.Values{}
	params.Set("lamin", fmtFloat(lat-degLat))
	params.Set("lomin", fmtFloat(lon-degLon))
	params.Set("lamax", fmtFloat(lat+degLat))
	params.Set("lomax", fmtFloat(lon+degLon))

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
	if v, ok := s[0].(string); ok {
		f.ICAO24 = v
	}
	if v, ok := s[1].(string); ok {
		f.Callsign = trimSpace(v)
	}
	if v, ok := s[2].(string); ok {
		f.OriginCountry = v
	}
	if v, ok := s[3].(float64); ok {
		f.LastPosition = int64(v)
	}
	if v, ok := s[4].(float64); ok {
		f.LastContact = int64(v)
	}
	if v, ok := s[5].(float64); ok {
		f.Longitude = &v
	}
	if v, ok := s[6].(float64); ok {
		f.Latitude = &v
	}
	if v, ok := s[7].(float64); ok {
		f.BaroAltitude = &v
	}
	if v, ok := s[8].(bool); ok {
		f.OnGround = v
	}
	if v, ok := s[9].(float64); ok {
		f.Velocity = &v
	}
	if v, ok := s[10].(float64); ok {
		f.TrueTrack = &v
	}
	if v, ok := s[11].(float64); ok {
		f.VerticalRate = &v
	}
	if v, ok := s[14].(string); ok {
		f.Squawk = v
	}
	if v, ok := s[17].(float64); ok {
		f.Category = int(v)
	}
	return f, true
}

func trimSpace(s string) string {
	return strings.TrimSpace(s)
}

func cosDeg(deg float64) float64 {
	return math.Cos(deg * math.Pi / 180.0)
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', 6, 64)
}
