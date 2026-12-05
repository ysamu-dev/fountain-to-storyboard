[![Go CI](https://github.com/ysamu-dev/fountain-to-storyboard/actions/workflows/ci-cd.yml/badge.svg)](https://github.com/ysamu-dev/fountain-to-storyboard/actions/workflows/ci-cd.yml)

# 🎬 Fountain to Storyboard

**Fountain to Storyboard** est un outil en ligne de commande (CLI) écrit en Go qui analyse automatiquement un scénario au format `.fountain`, le découpe en scènes, et génère les visuels correspondants via l'API de **ComfyUI** (calibré pour **Anima Base v1**) pour créer un storyboard cohérent.

---

## ✨ Fonctionnalités

- [x] **Parser Fountain :** Extraction des métadonnées, des en-têtes de scènes (`INT.`/`EXT.`), des descriptions d'action et des personnages présents.
- [x] **CLI & Configuration :** Interface en ligne de commande via **Cobra** et gestion de configuration YAML / variables d'environnement via **Viper**.
- [x] **Génération de prompts :** Conversion directe des scènes en prompts visuels ou reformulation/traduction via un serveur local **llama-server** (`llama.cpp`, API compatible OpenAI).
- [x] **Intégration ComfyUI & Anima Base v1 :** Injection dynamique des prompts dans un workflow JSON (`workflow_api.json`), suivi temps réel via WebSocket et téléchargement des images.
- [x] **Fiches de personnages (Character Sheets) :** Détection automatique des personnages par scène, upload de leur dessin de référence vers ComfyUI (`/upload/image`) et injection dans un workflow dédié.
- [x] **CI/CD :** Tests unitaires (`go test -race`), vérification de formatage (`gofmt`), analyse statique (`go vet`) et compilation automatisés via GitHub Actions.
- [ ] **Export Storyboard :** Génération d'une planche contact HTML/PDF associant texte de la scène, dialogues et image générée.

---

## 🛠️ Prérequis

- **Go** : version `1.22` ou supérieure
- **ComfyUI** : une instance locale ou distante accessible via HTTP/WebSocket (`http://127.0.0.1:8188`) équipée des modèles **Anima Base v1** :
  - `diffusion_models/anima-base-v1.0.safetensors`
  - `text_encoders/qwen_3_06b_base.safetensors`
  - `vae/qwen_image_vae.safetensors`
- *(Optionnel)* **llama-server** (`llama.cpp`) lancé sur `http://127.0.0.1:8080` pour l'optimisation des prompts par LLM.

---

## 📁 Structure du projet

```text
fountain-to-storyboard/
├── .github/
│   └── workflows/
│       └── ci-cd.yml             # Pipeline CI GitHub Actions (gofmt, go vet, tests, build)
├── cmd/
│   ├── root.go                   # Commande racine et initialisation de Viper
│   └── generate.go               # Sous-commande "generate" (orchestration du pipeline)
├── docs/
│   └── ARCHITECTURE.md           # Documentation technique et flux de données
├── internal/
│   ├── fountain/
│   │   ├── model.go              # Structures de données (Script, Scene)
│   │   ├── parser.go             # Machine à états pour le parsing .fountain
│   │   └── parser_test.go        # Tests unitaires du parser
│   ├── prompt/
│   │   ├── builder.go            # Construction des prompts (mode direct & llama-server)
│   │   └── builder_test.go       # Tests unitaires du prompt builder
│   └── comfyui/
│       ├── characters.go         # Résolution des fiches personnages (normalisation Unicode)
│       ├── client.go             # Client HTTP/WebSocket ComfyUI (upload, prompt, ws, view)
│       └── client_test.go        # Tests unitaires avec serveur mock HTTP/WebSocket
├── assets/
│   ├── characters/               # Fiches personnages (ex: leo.png, claire.png)
│   ├── exemple.fountain          # Script d'exemple pour les tests
│   ├── workflow_api.json         # Workflow ComfyUI standard (Anima Base v1)
│   └── workflow_character_api.json # Workflow ComfyUI avec référence personnage (LoadImage)
├── output/                       # Dossier de sortie des images générées (ignoré par Git)
├── config.yml                    # Configuration par défaut
├── main.go                       # Point d'entrée de l'application
├── .gitignore
├── go.mod
└── README.md
```

👉 Pour plus de détails sur le fonctionnement interne et le pipeline de données, consultez la [documentation d'architecture](docs/ARCHITECTURE.md).

---

## 🚀 Installation

1. **Cloner le dépôt :**
   ```bash
   git clone https://github.com<ton-utilisateur>/fountain-to-storyboard.git
   cd fountain-to-storyboard
   ```

2. **Installer les dépendances :**
   ```bash
   go mod tidy
   ```

3. **Lancer les tests unitaires :**
   ```bash
   go test -race -v ./...
   ```

---

## ⚙️ Configuration (`config.yml`)

L'outil utilise **Viper** pour charger sa configuration depuis `config.yml` :

```yaml
comfyui:
  url: "http://127.0.0.1:8188"
  workflow: "assets/workflow_api.json"
  character_workflow: "assets/workflow_character_api.json" # Optionnel : workflow avec nœud LoadImage
  prompt_node_id: "6"           # ID du nœud CLIPTextEncode (positif)
  sampler_node_id: "3"          # ID du nœud KSampler
  character_image_node_id: "20" # ID du nœud LoadImage dans character_workflow

storyboard:
  output_dir: "output"
  characters_dir: "assets/characters"
  style_prompt: "masterpiece, best quality, score_7, safe, anime, storyboard illustration, cinematic lighting"

llm:
  enabled: false
  url: "http://127.0.0.1:8080" # Port par défaut de llama-server (llama.cpp)
  model: "local-model"
```

Chaque paramètre peut être surchargé via une variable d'environnement préfixée par `FTS_` (ex: `FTS_COMFYUI_URL=http://192.168.1.50:8188`) ou via les flags CLI.

---

## 💻 Utilisation

### 1. Préparer les fiches personnages (Optionnel)
Placez les dessins de référence de vos personnages dans `assets/characters/` en nommant les fichiers d'après le nom du personnage dans le script (en minuscules, sans accents, espaces remplacés par `_`) :
* `LÉO` dans le script → `assets/characters/leo.png` (formats supportés : `.png`, `.jpg`, `.jpeg`, `.webp`).

### 2. Lancer la génération

```bash
# Afficher l'aide et les options disponibles
go run main.go generate --help

# Mode simulation (--dry-run) : vérifie le découpage, les fiches détectées et les prompts sans appeler ComfyUI
go run main.go generate -i assets/exemple.fountain --dry-run

# Générer les images du storyboard via ComfyUI
go run main.go generate -i assets/exemple.fountain -c assets/characters -o output/

# Activer llama-server à la volée pour traduire et enrichir les descriptions visuelles
go run main.go generate -i assets/exemple.fountain --use-llm --llm-url http://127.0.0.1:8080
```

---

## 📄 Licence

Distribué sous licence **MIT** — libre d'utilisation, d'audit et d'amélioration.  
Créé par [@ysamu-dev](https://github.com)
