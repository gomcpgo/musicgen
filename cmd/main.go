package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/gomcpgo/mcp/pkg/handler"
	"github.com/gomcpgo/mcp/pkg/protocol"
	"github.com/gomcpgo/mcp/pkg/server"
	"github.com/gomcpgo/musicgen/pkg/config"
	mcpHandler "github.com/gomcpgo/musicgen/pkg/handler"
	"github.com/gomcpgo/musicgen/pkg/lyria"
	"github.com/gomcpgo/musicgen/pkg/music"
)

const version = "0.1.0"

func main() {
	var (
		prompt       string
		lyrics       string
		instrumental bool
		duration     int
		images       string
		outputFolder string
		filename     string
		model        string
		listModels   bool
	)
	flag.StringVar(&prompt, "g", "", "Generate music from the given prompt (terminal mode)")
	flag.StringVar(&lyrics, "lyrics", "", "Lyrics to sing")
	flag.BoolVar(&instrumental, "instrumental", false, "No vocals")
	flag.IntVar(&duration, "duration", 0, "Target length in seconds (full-song models)")
	flag.StringVar(&images, "images", "", "Comma-separated reference image paths")
	flag.StringVar(&outputFolder, "o", "", "Output folder")
	flag.StringVar(&filename, "name", "", "Output file name without extension")
	flag.StringVar(&model, "model", "", "Model override")
	flag.BoolVar(&listModels, "list", false, "List available models")
	flag.Parse()

	cfg := config.LoadConfig()
	var providers []music.Provider
	if cfg.GeminiAPIKey != "" {
		providers = append(providers, lyria.New(cfg.GeminiAPIKey))
	}
	if len(providers) == 0 {
		log.Fatal("no music provider configured: set GEMINI_API_KEY (Google Lyria; get one at https://aistudio.google.com/apikey and enable billing)")
	}
	generator, err := music.NewGenerator(cfg.DefaultModel, providers...)
	if err != nil {
		log.Fatal(err)
	}
	h := mcpHandler.NewHandler(generator)

	if listModels {
		for _, m := range generator.Models() {
			def := ""
			if m.ID == generator.DefaultModel() {
				def = " (default)"
			}
			fmt.Printf("%s%s - $%.2f per %s\n  %s\n", m.ID, def, m.PriceUSD, m.PriceUnit, m.Description)
		}
		return
	}

	if prompt != "" {
		if outputFolder == "" {
			log.Fatal("-o <output_folder> is required")
		}
		args := map[string]interface{}{"prompt": prompt, "output_folder": outputFolder}
		addOptional(args, "lyrics", lyrics)
		addOptional(args, "filename", filename)
		addOptional(args, "model", model)
		if instrumental {
			args["instrumental"] = true
		}
		if duration > 0 {
			args["duration_seconds"] = float64(duration)
		}
		if images != "" {
			var paths []interface{}
			for _, p := range strings.Split(images, ",") {
				paths = append(paths, strings.TrimSpace(p))
			}
			args["image_paths"] = paths
		}
		runTerminalCommand(context.Background(), h, "generate_music", args)
		return
	}

	// MCP server mode (default)
	registry := handler.NewHandlerRegistry()
	registry.RegisterToolHandler(h)
	srv := server.New(server.Options{
		Name:     "musicgen",
		Version:  version,
		Registry: registry,
	})
	if err := srv.Run(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func addOptional(args map[string]interface{}, key, value string) {
	if value != "" {
		args[key] = value
	}
}

func runTerminalCommand(ctx context.Context, h *mcpHandler.Handler, toolName string, args map[string]interface{}) {
	resp, err := h.CallTool(ctx, &protocol.CallToolRequest{Name: toolName, Arguments: args})
	if err != nil {
		log.Fatalf("%s failed: %v", toolName, err)
	}
	for _, content := range resp.Content {
		if content.Type == "text" {
			fmt.Println(content.Text)
		}
	}
}
