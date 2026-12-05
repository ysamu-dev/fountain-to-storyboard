# 🎬 Fountain to Storyboard

**Fountain to Storyboard** est un outil en ligne de commande (CLI) écrit en Go qui analyse automatiquement un scénario au format `.fountain`, le découpe en scènes, et génère les visuels correspondants via l'API de **ComfyUI** pour créer un storyboard.

---

## ✨ Fonctionnalités (Roadmap)

- [x] Initialisation de l'architecture du projet et de la documentation
- [ ] **Parser Fountain :** Extraction des en-têtes de scènes (`INT.`/`EXT.`), des descriptions d'action et des personnages présents.
- [ ] **Génération de prompts :** Conversion des descriptions de scènes en prompts visuels optimisés (avec support optionnel d'un LLM local type Ollama pour la traduction/reformulation).
- [ ] **Intégration ComfyUI :** Injection dynamique des prompts dans un workflow JSON (`workflow_api.json`) et récupération des images générées via HTTP & WebSocket.
- [ ] **Export Storyboard :** Génération d'une planche contact ou d'un document récapitulatif associant texte de la scène et image générée.

---

## 🛠️ Prérequis

- **Go** : version `1.22` ou supérieure
- **ComfyUI** : une instance locale ou distante accessible via HTTP/WebSocket (par défaut sur `http://127.0.0.1:8188`)
- Un workflow ComfyUI exporté au format API (`workflow_api.json`)

---

## 📁 Structure du projet

```text
fountain-to-storyboard/
├── cmd/
│   └── main.go               # Point d'entrée de l'application (CLI)
├── docs/
│   └── ARCHITECTURE.md       # Documentation technique et flux de données
├── internal/
│   ├── fountain/
│   │   ├── model.go          # Structures de données (Script, Scene)
│   │   └── parser.go         # Logique de découpage du fichier .fountain
│   └── comfyui/
│       └── client.go         # Client HTTP/WebSocket pour ComfyUI
├── assets/
│   ├── exemple.fountain      # Script d'exemple pour les tests
│   └── workflow_api.json     # Workflow ComfyUI exporté en mode API
├── output/                   # Dossier de sortie des images générées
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

---

## 💻 Utilisation (Cible)

1. Activez le mode **Dev Mode Options** dans les paramètres de ComfyUI et exportez votre workflow via le bouton **Save (API Format)** sous le nom `assets/workflow_api.json`.
2. Lancez le générateur sur votre script `.fountain` :

```bash
go run cmd/main.go -input assets/exemple.fountain -workflow assets/workflow_api.json -out output/
```

*(Note : Les options CLI exactes évolueront au fil du développement).*

---

## 📝 Format Fountain

Le format [Fountain](https://fountain.io) permet d'écrire des scénarios en texte brut. Exemple pris en charge :

```fountain
INT. PETIT CAFÉ PARISIEN - MATIN

La pluie bat contre les vitres embuées. LÉO (30 ans) entre précipitamment.

LÉO
Un espresso serré, s'il vous plaît.
```

---

## 📄 Licence

Distribué sous licence **MIT** — libre d'utilisation, d'audit et d'amélioration.  
Créé par [@ysamu-dev](https://github.com)
