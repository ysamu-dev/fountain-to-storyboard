package comfyui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// Config regroupe les paramètres de connexion et de mapping de nœuds ComfyUI.
type Config struct {
	BaseURL              string
	WorkflowPath         string // Workflow principal (sans image de référence)
	CharacterWorkflow    string // Workflow avec nœud LoadImage pour fiche personnage (optionnel)
	PromptNodeID         string
	SamplerNodeID        string
	CharacterImageNodeID string // ID du nœud LoadImage dans CharacterWorkflow
}

// Client pilote une instance ComfyUI via HTTP et WebSocket.
type Client struct {
	cfg        Config
	clientID   string
	httpClient *http.Client
}

// NewClient initialise un nouveau client ComfyUI avec un clientID unique.
func NewClient(cfg Config) *Client {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return &Client{
		cfg:      cfg,
		clientID: fmt.Sprintf("fts-%d", r.Int63()),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type promptPayload struct {
	Prompt   map[string]any `json:"prompt"`
	ClientID string         `json:"client_id"`
}

type promptResponse struct {
	PromptID string `json:"prompt_id"`
}

type uploadResponse struct {
	Name      string `json:"name"`
	Subfolder string `json:"subfolder"`
	Type      string `json:"type"`
}

type wsMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type wsExecutingData struct {
	Node     *string `json:"node"`
	PromptID string  `json:"prompt_id"`
}

type historyImage struct {
	Filename  string `json:"filename"`
	Subfolder string `json:"subfolder"`
	Type      string `json:"type"`
}

type historyEntry struct {
	Outputs map[string]struct {
		Images []historyImage `json:"images"`
	} `json:"outputs"`
}

// UploadImage envoie une image locale (fiche personnage) vers le dossier input de ComfyUI.
func (c *Client) UploadImage(localPath string) (string, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("image", filepath.Base(localPath))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", err
	}
	_ = writer.WriteField("overwrite", "true")

	if err := writer.Close(); err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/upload/image"
	req, err := http.NewRequest(http.MethodPost, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("échec upload image (HTTP %d) : %s", resp.StatusCode, string(respBytes))
	}

	var upResp uploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&upResp); err != nil {
		return "", err
	}

	return upResp.Name, nil
}

// GenerateImage injecte le prompt (et optionnellement une fiche personnage) et sauvegarde l'image générée.
func (c *Client) GenerateImage(positivePrompt string, characterSheetPath string, outputPath string) error {
	var uploadedCharFilename string
	if characterSheetPath != "" {
		uploadedName, err := c.UploadImage(characterSheetPath)
		if err != nil {
			return fmt.Errorf("upload fiche personnage : %w", err)
		}
		uploadedCharFilename = uploadedName
	}

	workflow, err := c.loadAndPrepareWorkflow(positivePrompt, uploadedCharFilename)
	if err != nil {
		return fmt.Errorf("préparation workflow : %w", err)
	}

	// 1. Connexion WebSocket avant l'envoi du prompt pour ne manquer aucun événement
	wsConn, err := c.connectWS()
	if err != nil {
		return fmt.Errorf("connexion WebSocket ComfyUI : %w", err)
	}
	defer wsConn.Close()

	// 2. Envoi du workflow à /prompt
	promptID, err := c.queuePrompt(workflow)
	if err != nil {
		return fmt.Errorf("envoi du prompt : %w", err)
	}

	// 3. Attente de la fin d'exécution via WebSocket
	if err := c.waitForCompletion(wsConn, promptID); err != nil {
		return fmt.Errorf("attente exécution : %w", err)
	}

	// 4. Récupération des métadonnées de l'image via /history/{promptID}
	imgInfo, err := c.getGeneratedImageInfo(promptID)
	if err != nil {
		return fmt.Errorf("récupération historique : %w", err)
	}

	// 5. Téléchargement et sauvegarde de l'image via /view
	if err := c.downloadImage(imgInfo, outputPath); err != nil {
		return fmt.Errorf("téléchargement image : %w", err)
	}

	return nil
}

func (c *Client) loadAndPrepareWorkflow(positivePrompt string, uploadedCharFilename string) (map[string]any, error) {
	wfPath := c.cfg.WorkflowPath
	if uploadedCharFilename != "" && c.cfg.CharacterWorkflow != "" {
		wfPath = c.cfg.CharacterWorkflow
	}

	raw, err := os.ReadFile(wfPath)
	if err != nil {
		return nil, err
	}

	var workflow map[string]any
	if err := json.Unmarshal(raw, &workflow); err != nil {
		return nil, err
	}

	// Injection du prompt positif
	if nodeRaw, ok := workflow[c.cfg.PromptNodeID]; ok {
		if node, ok := nodeRaw.(map[string]any); ok {
			if inputs, ok := node["inputs"].(map[string]any); ok {
				inputs["text"] = positivePrompt
			}
		}
	} else {
		return nil, fmt.Errorf("nœud prompt ID %q introuvable dans le workflow %s", c.cfg.PromptNodeID, wfPath)
	}

	// Injection de l'image de référence personnage dans le nœud LoadImage
	if uploadedCharFilename != "" && c.cfg.CharacterImageNodeID != "" {
		if nodeRaw, ok := workflow[c.cfg.CharacterImageNodeID]; ok {
			if node, ok := nodeRaw.(map[string]any); ok {
				if inputs, ok := node["inputs"].(map[string]any); ok {
					inputs["image"] = uploadedCharFilename
				}
			}
		} else {
			return nil, fmt.Errorf("nœud LoadImage ID %q introuvable dans le workflow %s", c.cfg.CharacterImageNodeID, wfPath)
		}
	}

	// Injection d'une seed aléatoire dans le KSampler (si configuré)
	if c.cfg.SamplerNodeID != "" {
		if nodeRaw, ok := workflow[c.cfg.SamplerNodeID]; ok {
			if node, ok := nodeRaw.(map[string]any); ok {
				if inputs, ok := node["inputs"].(map[string]any); ok {
					r := rand.New(rand.NewSource(time.Now().UnixNano()))
					inputs["seed"] = r.Int63n(1_000_000_000_000)
				}
			}
		}
	}

	return workflow, nil
}

func (c *Client) connectWS() (*websocket.Conn, error) {
	u, err := url.Parse(c.cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme == "https" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	u.Path = "/ws"
	q := u.Query()
	q.Set("clientId", c.clientID)
	u.RawQuery = q.Encode()

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	return conn, err
}

func (c *Client) queuePrompt(workflow map[string]any) (string, error) {
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/prompt"
	payload := promptPayload{
		Prompt:   workflow,
		ClientID: c.clientID,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	resp, err := c.httpClient.Post(endpoint, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("statut HTTP %d : %s", resp.StatusCode, string(respBytes))
	}

	var pResp promptResponse
	if err := json.NewDecoder(resp.Body).Decode(&pResp); err != nil {
		return "", err
	}
	return pResp.PromptID, nil
}

func (c *Client) waitForCompletion(conn *websocket.Conn, targetPromptID string) error {
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Minute))

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return err
		}

		var msg wsMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		if msg.Type == "executing" {
			var execData wsExecutingData
			if err := json.Unmarshal(msg.Data, &execData); err == nil {
				if execData.PromptID == targetPromptID && execData.Node == nil {
					return nil
				}
			}
		}
	}
}

func (c *Client) getGeneratedImageInfo(promptID string) (historyImage, error) {
	endpoint := fmt.Sprintf("%s/history/%s", strings.TrimRight(c.cfg.BaseURL, "/"), promptID)
	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return historyImage{}, err
	}
	defer resp.Body.Close()

	var history map[string]historyEntry
	if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
		return historyImage{}, err
	}

	entry, ok := history[promptID]
	if !ok {
		return historyImage{}, fmt.Errorf("prompt_id %s introuvable dans l'historique", promptID)
	}

	for _, out := range entry.Outputs {
		if len(out.Images) > 0 {
			return out.Images[0], nil
		}
	}

	return historyImage{}, fmt.Errorf("aucune image trouvée dans les sorties du workflow")
}

func (c *Client) downloadImage(img historyImage, outputPath string) error {
	u, err := url.Parse(strings.TrimRight(c.cfg.BaseURL, "/") + "/view")
	if err != nil {
		return err
	}
	q := u.Query()
	q.Set("filename", img.Filename)
	q.Set("subfolder", img.Subfolder)
	q.Set("type", img.Type)
	u.RawQuery = q.Encode()

	resp, err := c.httpClient.Get(u.String())
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("échec téléchargement image (HTTP %d)", resp.StatusCode)
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return err
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, resp.Body)
	return err
}
