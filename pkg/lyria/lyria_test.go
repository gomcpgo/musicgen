package lyria

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gomcpgo/musicgen/pkg/music"
)

// realText is the text step returned by lyria-3.5 on 2026-12-06 (abridged).
const realText = "[[A0]]\n[[B1]]\n[:] Steam curls up by the window light\n[:] First sip of gold making everything right\n[[C2]]\n[:] And I feel the world starting to wake\n[[D3]]\n[:] One more cup and the day feels right\n[[E4]]\n[[D5]]\n[:] One more cup and the day feels right\n[[F6]]\n[:] Mm, just me and my coffee"

func TestParseTextLyrics(t *testing.T) {
	lyrics, desc := ParseText(realText)
	want := "Steam curls up by the window light\nFirst sip of gold making everything right\n\n" +
		"And I feel the world starting to wake\n\n" +
		"One more cup and the day feels right\n\n" +
		"One more cup and the day feels right\n\n" +
		"Mm, just me and my coffee"
	if lyrics != want {
		t.Errorf("lyrics:\n%q\nwant:\n%q", lyrics, want)
	}
	if desc != "" {
		t.Errorf("description = %q, want empty", desc)
	}
}

func TestParseTextInstrumental(t *testing.T) {
	lyrics, desc := ParseText("<instrumental>")
	if lyrics != "" || desc != "" {
		t.Errorf("got lyrics %q, description %q; want both empty", lyrics, desc)
	}
}

func TestParseTextKeepsOtherText(t *testing.T) {
	_, desc := ParseText("A bright pop arrangement.\n[[A0]]\n[:] la la")
	if desc != "A bright pop arrangement." {
		t.Errorf("description = %q", desc)
	}
}

func TestBuildPrompt(t *testing.T) {
	got := BuildPrompt(music.Request{
		Prompt:          " Warm indie pop ",
		DurationSeconds: 90,
		Lyrics:          "[Verse]\nHello",
	})
	want := "Warm indie pop\n\nLength: about 1:30 (90 seconds).\n\nLyrics:\n[Verse]\nHello"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := BuildPrompt(music.Request{Prompt: "Lo-fi", Instrumental: true}); got != "Lo-fi\n\nInstrumental only, no vocals." {
		t.Errorf("instrumental prompt = %q", got)
	}
}

func TestParseResponseAudio(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"id": "x", "status": "completed",
		"steps": []any{
			map[string]any{"type": "model_output", "content": []any{map[string]any{"type": "text", "text": "[[A0]]\n[:] hi"}}},
			map[string]any{"type": "model_output", "content": []any{map[string]any{
				"type": "audio", "mime_type": "audio/mpeg", "data": base64.StdEncoding.EncodeToString([]byte("ID3")),
			}}},
		},
	})
	audio, err := parseResponse("lyria-3.5", http.StatusOK, raw)
	if err != nil {
		t.Fatal(err)
	}
	if string(audio.Data) != "ID3" || audio.MIMEType != "audio/mpeg" || audio.Lyrics != "hi" {
		t.Errorf("got %+v", audio)
	}
}

func TestParseResponseBlocked(t *testing.T) {
	raw := []byte(`{"status":"completed","steps":[{"type":"model_output","content":[{"type":"text","text":"Cannot imitate a specific artist."}]}]}`)
	_, err := parseResponse("lyria-3.5", http.StatusOK, raw)
	if err == nil || !strings.Contains(err.Error(), "imitate") {
		t.Errorf("err = %v, want the model's explanation", err)
	}
}

func TestParseResponseAPIError(t *testing.T) {
	raw := []byte(`{"error":{"code":403,"status":"PERMISSION_DENIED","message":"billing required"}}`)
	_, err := parseResponse("lyria-3.5", http.StatusForbidden, raw)
	if err == nil || !strings.Contains(err.Error(), "billing") || !strings.Contains(err.Error(), "GEMINI_API_KEY") {
		t.Errorf("err = %v", err)
	}
}
