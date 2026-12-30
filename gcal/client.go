package gcal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	ErrNotConfigured    = errors.New("google calendar no está configurado en el servidor")
	ErrSyncTokenExpired = errors.New("sync token expirado (410 Gone)")
	ErrTokenRevoked     = errors.New("la autorización con Google Calendar expiró o fue revocada")
)

const (
	defaultAuthBaseURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	defaultTokenURL        = "https://oauth2.googleapis.com/token"
	defaultUserInfoURL     = "https://www.googleapis.com/oauth2/v2/userinfo"
	defaultCalendarBaseURL = "https://www.googleapis.com/calendar/v3"
)

type Client struct {
	Config          Config
	HTTP            *http.Client
	AuthBaseURL     string
	TokenURL        string
	UserInfoURL     string
	CalendarBaseURL string
}

func NewClient(cfg Config) *Client {
	return &Client{
		Config:          cfg,
		HTTP:            &http.Client{Timeout: 15 * time.Second},
		AuthBaseURL:     defaultAuthBaseURL,
		TokenURL:        defaultTokenURL,
		UserInfoURL:     defaultUserInfoURL,
		CalendarBaseURL: defaultCalendarBaseURL,
	}
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
}

type EventDateTime struct {
	DateTime string `json:"dateTime,omitempty"`
	Date     string `json:"date,omitempty"`
	TimeZone string `json:"timeZone,omitempty"`
}

type ExtendedProperties struct {
	Private map[string]string `json:"private,omitempty"`
}

type ConferenceCreateRequest struct {
	RequestID             string `json:"requestId"`
	ConferenceSolutionKey struct {
		Type string `json:"type"`
	} `json:"conferenceSolutionKey"`
}

type ConferenceData struct {
	CreateRequest *ConferenceCreateRequest `json:"createRequest,omitempty"`
	EntryPoints   []struct {
		EntryPointType string `json:"entryPointType"`
		URI            string `json:"uri"`
	} `json:"entryPoints,omitempty"`
}

type Event struct {
	ID                 string              `json:"id,omitempty"`
	Status             string              `json:"status,omitempty"`
	Summary            string              `json:"summary,omitempty"`
	Description        string              `json:"description,omitempty"`
	ColorID            string              `json:"colorId,omitempty"`
	Start              *EventDateTime      `json:"start,omitempty"`
	End                *EventDateTime      `json:"end,omitempty"`
	HangoutLink        string              `json:"hangoutLink,omitempty"`
	ExtendedProperties *ExtendedProperties `json:"extendedProperties,omitempty"`
	ConferenceData     *ConferenceData     `json:"conferenceData,omitempty"`
}

func (e Event) MeetURL() string {
	if strings.TrimSpace(e.HangoutLink) != "" {
		return strings.TrimSpace(e.HangoutLink)
	}
	if e.ConferenceData != nil {
		for _, ep := range e.ConferenceData.EntryPoints {
			if ep.EntryPointType == "video" && strings.TrimSpace(ep.URI) != "" {
				return strings.TrimSpace(ep.URI)
			}
		}
	}
	return ""
}

type EventsListResponse struct {
	Items         []Event `json:"items"`
	NextPageToken string  `json:"nextPageToken"`
	NextSyncToken string  `json:"nextSyncToken"`
}

type WatchResponse struct {
	ID         string `json:"id"`
	ResourceID string `json:"resourceId"`
	Expiration string `json:"expiration"`
}

type CalendarListEntry struct {
	ID         string `json:"id"`
	Summary    string `json:"summary"`
	Primary    bool   `json:"primary"`
	AccessRole string `json:"accessRole"`
}

func (c *Client) AuthURL(state string) (string, error) {
	if !c.Config.Enabled {
		return "", ErrNotConfigured
	}
	q := url.Values{}
	q.Set("client_id", c.Config.ClientID)
	q.Set("redirect_uri", c.Config.RedirectURI)
	q.Set("response_type", "code")
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("include_granted_scopes", "true")
	q.Set("scope", strings.Join([]string{
		"https://www.googleapis.com/auth/calendar.events",
		"https://www.googleapis.com/auth/calendar.readonly",
		"https://www.googleapis.com/auth/userinfo.email",
	}, " "))
	q.Set("state", state)
	return c.AuthBaseURL + "?" + q.Encode(), nil
}

func (c *Client) ExchangeCode(ctx context.Context, code string) (TokenResponse, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", c.Config.ClientID)
	form.Set("client_secret", c.Config.ClientSecret)
	form.Set("redirect_uri", c.Config.RedirectURI)
	form.Set("grant_type", "authorization_code")
	return c.postToken(ctx, form)
}

func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (TokenResponse, error) {
	form := url.Values{}
	form.Set("refresh_token", refreshToken)
	form.Set("client_id", c.Config.ClientID)
	form.Set("client_secret", c.Config.ClientSecret)
	form.Set("grant_type", "refresh_token")
	return c.postToken(ctx, form)
}

func (c *Client) postToken(ctx context.Context, form url.Values) (TokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return TokenResponse{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		trimmed := strings.TrimSpace(string(body))
		var oauthErr struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &oauthErr) == nil && strings.EqualFold(strings.TrimSpace(oauthErr.Error), "invalid_grant") {
			return TokenResponse{}, fmt.Errorf("%w: %s", ErrTokenRevoked, trimmed)
		}
		if strings.Contains(strings.ToLower(trimmed), "invalid_grant") {
			return TokenResponse{}, fmt.Errorf("%w: %s", ErrTokenRevoked, trimmed)
		}
		return TokenResponse{}, fmt.Errorf("google oauth error (%d): %s", resp.StatusCode, trimmed)
	}
	var out TokenResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return TokenResponse{}, err
	}
	return out, nil
}

func (c *Client) FetchUserEmail(ctx context.Context, accessToken string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.UserInfoURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("google userinfo error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var info struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return "", err
	}
	return strings.TrimSpace(info.Email), nil
}

func (c *Client) CreateEvent(ctx context.Context, accessToken, calendarID string, ev Event, createMeet bool) (Event, error) {
	endpoint := fmt.Sprintf("%s/calendars/%s/events", c.CalendarBaseURL, url.PathEscape(calendarID))
	if createMeet {
		endpoint += "?conferenceDataVersion=1"
	}
	return c.doEventRequest(ctx, http.MethodPost, endpoint, accessToken, ev)
}

func (c *Client) UpdateEvent(ctx context.Context, accessToken, calendarID, eventID string, ev Event) (Event, error) {
	endpoint := fmt.Sprintf("%s/calendars/%s/events/%s", c.CalendarBaseURL, url.PathEscape(calendarID), url.PathEscape(eventID))
	return c.doEventRequest(ctx, http.MethodPatch, endpoint, accessToken, ev)
}

func (c *Client) DeleteEvent(ctx context.Context, accessToken, calendarID, eventID string) error {
	endpoint := fmt.Sprintf("%s/calendars/%s/events/%s", c.CalendarBaseURL, url.PathEscape(calendarID), url.PathEscape(eventID))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone || resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return fmt.Errorf("google delete event error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

func (c *Client) ListEvents(ctx context.Context, accessToken, calendarID, syncToken string, timeMin, timeMax time.Time) (EventsListResponse, error) {
	q := url.Values{}
	q.Set("singleEvents", "true")
	q.Set("maxResults", "250")
	if strings.TrimSpace(syncToken) != "" {
		q.Set("syncToken", strings.TrimSpace(syncToken))
	} else {
		if !timeMin.IsZero() {
			q.Set("timeMin", timeMin.UTC().Format(time.RFC3339))
		}
		if !timeMax.IsZero() {
			q.Set("timeMax", timeMax.UTC().Format(time.RFC3339))
		}
	}

	var all ItemsAccumulator
	pageToken := ""
	for {
		if pageToken != "" {
			q.Set("pageToken", pageToken)
		}
		endpoint := fmt.Sprintf("%s/calendars/%s/events?%s", c.CalendarBaseURL, url.PathEscape(calendarID), q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return EventsListResponse{}, err
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return EventsListResponse{}, err
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if resp.StatusCode == http.StatusGone {
			return EventsListResponse{}, ErrSyncTokenExpired
		}
		if resp.StatusCode >= 400 {
			return EventsListResponse{}, fmt.Errorf("google list events error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}
		var page EventsListResponse
		if err := json.Unmarshal(body, &page); err != nil {
			return EventsListResponse{}, err
		}
		all.Items = append(all.Items, page.Items...)
		if page.NextSyncToken != "" {
			all.NextSyncToken = page.NextSyncToken
		}
		if page.NextPageToken == "" {
			break
		}
		pageToken = page.NextPageToken
	}

	return EventsListResponse{
		Items:         all.Items,
		NextSyncToken: all.NextSyncToken,
	}, nil
}

type ItemsAccumulator struct {
	Items         []Event
	NextSyncToken string
}

func (c *Client) ListCalendars(ctx context.Context, accessToken string) ([]CalendarListEntry, error) {
	endpoint := fmt.Sprintf("%s/users/me/calendarList?minAccessRole=writer", c.CalendarBaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("google calendarList error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out struct {
		Items []CalendarListEntry `json:"items"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c *Client) WatchCalendar(ctx context.Context, accessToken, calendarID, channelID, webhookURL, webhookToken string) (WatchResponse, error) {
	endpoint := fmt.Sprintf("%s/calendars/%s/events/watch", c.CalendarBaseURL, url.PathEscape(calendarID))
	payload := map[string]any{
		"id":      channelID,
		"type":    "web_hook",
		"address": webhookURL,
		"token":   webhookToken,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return WatchResponse{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return WatchResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return WatchResponse{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return WatchResponse{}, fmt.Errorf("google watch error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out WatchResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return WatchResponse{}, err
	}
	return out, nil
}

func (c *Client) StopChannel(ctx context.Context, accessToken, channelID, resourceID string) error {
	endpoint := fmt.Sprintf("%s/channels/stop", c.CalendarBaseURL)
	raw, _ := json.Marshal(map[string]string{
		"id":         channelID,
		"resourceId": resourceID,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) doEventRequest(ctx context.Context, method, endpoint, accessToken string, ev Event) (Event, error) {
	raw, err := json.Marshal(ev)
	if err != nil {
		return Event{}, err
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(raw))
	if err != nil {
		return Event{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Event{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return Event{}, fmt.Errorf("google calendar event error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out Event
	if err := json.Unmarshal(body, &out); err != nil {
		return Event{}, err
	}
	return out, nil
}
