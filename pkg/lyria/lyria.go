// Package lyria generates music with Google's Lyria models through the Gemini
// API (Interactions endpoint). Generation is a single synchronous POST; a full
// song takes about 30 seconds.
package lyria

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gomcpgo/musicgen/pkg/music"
)

const (
	interactionsURL = "https://generativelanguage.googleapis.com/v1beta/interactions"
	apiRevision     = "2026-05-20"
	maxImages       = 10
)

// models are the Lyria models offered. lyria-3-pro-preview is left out:
// lyria-3.5 replaces it at the same price. lyria-realtime-exp is a WebSocket
// streaming model, not a request/response one.
var models = []music.Model{
	{
		ID:          "lyria-3.5",
		Description: "Google Lyria 3.5: full songs (typically 1.5-3 minutes) with verse/chorus structure, vocals and lyrics, or instrumentals. 44.1 kHz stereo MP3. Length follows duration_seconds only approximately.",
		PriceUSD:    0.08,
		PriceUnit:   "song",
		MaxImages:   maxImages,
	},
	{
		ID:                   "lyria-3-clip-preview",
		Description:          "Google Lyria 3 Clip (preview): fixed 30-second clips for jingles, loops, intros and quick sketches. Half the price of lyria-3.5.",
		PriceUSD:             0.04,
		PriceUnit:            "song",
		FixedDurationSeconds: 30,
		MaxImages:            maxImages,
	},
}

// Client is the Lyria provider.
type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{apiKey: apiKey, http: &http.Client{Timeout: 10 * time.Minute}}
}

func (c *Client) Name() string          { return "Google Lyria" }
func (c *Client) Models() []music.Model { return models }

type inputBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MIMEType string `json:"mime_type,omitempty"`
}

type request struct {
	Model string       `json:"model"`
	Input []inputBlock `json:"input"`
}

type response struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Steps  []struct {
		Type    string `json:"type"`
		Content []struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			Data     string `json:"data"`
			MIMEType string `json:"mime_type"`
		} `json:"content"`
	} `json:"steps"`
	Error *struct {
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

func (c *Client) Generate(ctx context.Context, model string, req music.Request) (*music.Audio, error) {
	input := []inputBlock{{Type: "text", Text: BuildPrompt(req)}}
	for _, img := range req.Images {
		input = append(input, inputBlock{
			Type:     "image",
			Data:     base64.StdEncoding.EncodeToString(img.Data),
			MIMEType: img.MIMEType,
		})
	}
	body, err := json.Marshal(request{Model: model, Input: input})
	if err != nil {
		return nil, fmt.Errorf("failed to build Lyria request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, interactionsURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to build Lyria request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", c.apiKey)
	httpReq.Header.Set("Api-Revision", apiRevision)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Lyria request failed (model %s): %w", model, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read Lyria response: %w", err)
	}
	return parseResponse(model, resp.StatusCode, raw)
}

func parseResponse(model string, statusCode int, raw []byte) (*music.Audio, error) {
	var out response
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("Lyria generation failed (HTTP %d): %s", statusCode, truncate(string(raw), 500))
	}
	if out.Error != nil {
		return nil, fmt.Errorf("Lyria generation failed (model %s): %s %s%s",
			model, out.Error.Status, out.Error.Message, hint(statusCode))
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("Lyria generation failed (HTTP %d): %s%s", statusCode, truncate(string(raw), 500), hint(statusCode))
	}

	audio := &music.Audio{}
	var texts []string
	for _, step := range out.Steps {
		if step.Type != "model_output" {
			continue
		}
		for _, c := range step.Content {
			switch c.Type {
			case "audio":
				if audio.Data != nil {
					continue // one song per request; ignore any extra
				}
				data, err := base64.StdEncoding.DecodeString(c.Data)
				if err != nil {
					return nil, fmt.Errorf("failed to decode Lyria audio: %w", err)
				}
				audio.Data, audio.MIMEType = data, c.MIMEType
			case "text":
				texts = append(texts, c.Text)
			}
		}
	}
	text := strings.Join(texts, "\n")
	if audio.Data == nil {
		// No audio usually means a safety block (artist imitation, copyrighted
		// lyrics); the model explains in text.
		if strings.TrimSpace(text) != "" {
			return nil, fmt.Errorf("no music was generated (status %s): %s. Rephrase the prompt; artist names and copyrighted lyrics are refused",
				out.Status, truncate(text, 500))
		}
		return nil, fmt.Errorf("Lyria finished with status %q but returned no audio", out.Status)
	}
	if audio.MIMEType == "" {
		audio.MIMEType = "audio/mpeg"
	}
	audio.Lyrics, audio.Description = ParseText(text)
	return audio, nil
}

func hint(statusCode int) string {
	switch statusCode {
	case http.StatusTooManyRequests:
		return ". Rate or spend limit reached; wait a minute and retry"
	case http.StatusForbidden, http.StatusUnauthorized:
		return ". Check GEMINI_API_KEY; Lyria needs a key on a project with billing enabled (no free tier)"
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
