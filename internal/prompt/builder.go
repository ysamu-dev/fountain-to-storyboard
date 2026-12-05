package prompt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fountain-to-storyboard/internal/fountain"
)

// Config contient les paramètres pour la génération de prompts.
type Config struct {
	StylePrompt string // Ex: "storyboard sketch, cinematic lighting, 16:9"
	UseLLM      bool   // Active l'amélioration/traduction via Ollama
	OllamaURL   string // Ex: "http://localhost:11434"
	OllamaModel string // Ex: "mistral" ou "llama3"
}

// Builder gère la transformation d'une scène en prompt visuel.
type Builder struct {
	cfg        Config
	httpClient *http.Client
}

// NewBuilder initialise un nouveau générateur de prompts.
func NewBuilder(cfg Config) *Builder {
	return &Builder{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Build génère le prompt final pour une scène donnée.
func (b *Builder) Build(scene fountain.Scene) (string, error) {
	if b.cfg.UseLLM {
		llmPrompt, err := b.buildWithOllama(scene)
		if err != nil {
			return "", fmt.Errorf("erreur Ollama : %w", err)
		}
		return b.appendStyle(llmPrompt), nil
	}

	return b.buildDirect(scene), nil
}

// buildDirect assemble un prompt structuré sans appel externe.
func (b *Builder) buildDirect(scene fountain.Scene) string {
	var parts []string

	// Nettoyage basique de l'en-tête de scène (INT./EXT.)
	heading := cleanHeading(scene.Heading)
	if heading != "" {
		parts = append(parts, heading)
	}

	// Ajout des descriptions visuelles (Actions)
	if len(scene.Actions) > 0 {
		actions := strings.Join(scene.Actions, " ")
		parts = append(parts, actions)
	} else if len(scene.Characters) > 0 {
		// Fallback si une scène ne contient que du dialogue sans action décrite
		parts = append(parts, fmt.Sprintf("Characters present: %s", strings.Join(scene.Characters, ", ")))
	}

	basePrompt := strings.Join(parts, ". ")
	return b.appendStyle(basePrompt)
}

func (b *Builder) appendStyle(base string) string {
	base = strings.TrimSpace(base)
	style := strings.TrimSpace(b.cfg.StylePrompt)

	if style == "" {
		return base
	}
	if base == "" {
		return style
	}
	return fmt.Sprintf("%s, %s", base, style)
}

func cleanHeading(heading string) string {
	h := strings.TrimSpace(heading)
	replacer := strings.NewReplacer(
		"INT./EXT.", "Interior and exterior,",
		"I/E", "Interior and exterior,",
		"INT.", "Interior,",
		"EXT.", "Exterior,",
		"EST.", "Establishing shot,",
	)
	return strings.TrimSpace(replacer.Replace(h))
}

// --- Intégration Ollama (Optionnelle) ---

type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaResponse struct {
	Response string `json:"response"`
}

func (b *Builder) buildWithOllama(scene fountain.Scene) (string, error) {
	url := strings.TrimRight(b.cfg.OllamaURL, "/") + "/api/generate"

	systemInstruction := `You are a storyboard artist assistant. Convert the following screenplay scene into a concise, purely visual image generation prompt in English (max 60 words). Describe only what is visible: setting, lighting, characters, poses, camera framing. Do not include dialogue, sound effects, or introductory text.`

	sceneText := fmt.Sprintf("Scene: %s\nCharacters: %s\nAction: %s",
		scene.Heading,
		strings.Join(scene.Characters, ", "),
		strings.Join(scene.Actions, " "),
	)

	reqBody := ollamaRequest{
		Model:  b.cfg.OllamaModel,
		Prompt: fmt.Sprintf("%s\n\n%s", systemInstruction, sceneText),
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := b.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("statut HTTP inattendu d'Ollama : %d", resp.StatusCode)
	}

	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", err
	}

	return strings.TrimSpace(ollamaResp.Response), nil
}
