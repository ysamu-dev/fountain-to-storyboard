# 🏗️ Architecture Technique — Fountain to Storyboard

Ce document décrit l'architecture logicielle de **fountain-to-storyboard**, le flux de données (pipeline) et les choix techniques retenus.

---

## 1. Vue d'ensemble du pipeline

L'application fonctionne comme un pipeline séquentiel transformant un scénario texte brut (`.fountain`) et des références visuelles optionnelles en une série d'images générées par ComfyUI :

```text
[Fichier .fountain]                  [Dossier assets/characters/]
        │                                         │
        ▼                                         ▼
┌───────────────────┐                  ┌─────────────────────┐
│  Fountain Parser  │                  │ Character Resolver  │
│(internal/fountain)│                  │ (internal/comfyui)  │
└─────────┬─────────┘                  └──────────┬──────────┘
          │ Scene (Heading, Actions, Characters)  │ Chemin fiche (.png/.jpg)
          ▼                                       │
┌───────────────────┐                             │
│  Prompt Builder   │◄──(Optionnel: llama-server) │
│ (internal/prompt) │      /v1/chat/completions   │
└─────────┬─────────┘                             │
          │ Prompt visuel                         │
          ▼                                       ▼
┌───────────────────────────────────────────────────────────────┐
│                       ComfyUI Client                          │
│                     (internal/comfyui)                        │
│  1. POST /upload/image (si fiche personnage présente)         │
│  2. Sélection workflow (standard vs character_workflow)       │
│  3. Injection prompt (nœud 6), seed (nœud 3), image (nœud 20) │
│  4. Connexion WS (/ws) + POST /prompt                         │
│  5. Attente fin (node: null) -> GET /history -> GET /view     │
└──────────────────────────────┬────────────────────────────────┘
                               │
                               ▼
                 [Images PNG : scene_001.png...]
                       (Dossier output/)
```

---

## 2. Découpage des modules

L'architecture suit les conventions standard Go en isolant la logique métier dans `internal/` :

### `cmd/` (Interface CLI & Configuration)
* **`root.go`** : Initialise **Cobra** et **Viper** (chargement de `config.yml` et mapping automatique des variables d'environnement `FTS_*`).
* **`generate.go`** : Orchestre l'exécution scène par scène, gère le mode `--dry-run` et coordonne les packages internes.

### `internal/fountain` (Analyse syntaxique)
* **`model.go`** : Définit les structures pivots (`Script`, `Scene`). Le modèle est orienté **contenu visuel** (regroupement par scène plutôt que par élément typographique).
* **`parser.go`** : Lit un `io.Reader` via une machine à états (`bufio.Scanner`) et des expressions régulières pour extraire :
  * Les métadonnées de la *Title Page*.
  * Les en-têtes de scènes (`INT.`, `EXT.`, `EST.`, `I/E` ou forcés avec `.`).
  * Les personnages présents (avec nettoyage des extensions `(V.O.)`, `(CONT'D)` et dédoublonnage par scène).
  * Les blocs d'action (source principale pour la génération d'image).

### `internal/prompt` (Construction des prompts)
* **`builder.go`** : Transforme une `fountain.Scene` en prompt adapté aux modèles de diffusion (notamment **Anima Base v1**) :
  * **Mode Direct** : Traduit les marqueurs de scène (`INT.` → `Interior,`), concatène les actions et ajoute le `style_prompt` configuré.
  * **Mode LLM (`llama-server`)** : Interroge le endpoint standard `/v1/chat/completions` pour synthétiser et traduire en anglais uniquement les éléments visuels (cadrage, lumière, action) sans les dialogues.

### `internal/comfyui` (Communication avec ComfyUI)
* **`characters.go`** : Normalise les noms de personnages extraits du script (suppression des accents Unicode via `golang.org/x/text`, passage en minuscules, remplacement des espaces par `_`) pour retrouver automatiquement le fichier image correspondant dans `characters_dir`.
* **`client.go`** : Gère le cycle complet d'une génération :
  1. **Upload de référence** : Si une fiche personnage est trouvée, elle est envoyée via `POST /upload/image` (`multipart/form-data`).
  2. **Bascule de workflow** : Utilise `character_workflow` (injectant le fichier dans le nœud `LoadImage`) si une fiche est présente, ou bascule sur `workflow` par défaut dans le cas contraire.
  3. **Synchronisation temps réel** : Ouvre le WebSocket `/ws?clientId=...` *avant* de soumettre le JSON sur `/prompt` afin d'éviter toute condition de course (*race condition*) sur les événements d'exécution.
  4. **Récupération** : Interroge `/history/{prompt_id}` dès réception de `node: null`, puis télécharge le rendu binaire via `/view`.

---

## 3. Stratégie de tests et CI/CD

* **Tests unitaires isolés** : Chaque package dispose de sa suite `*_test.go` utilisant `net/http/httptest` et `gorilla/websocket` pour simuler `llama-server` et ComfyUI en mémoire sans dépendance externe.
* **Pipeline GitHub Actions (`.github/workflows/ci-cd.yml`)** : Exécuté sur les branches `main`, `master` et `dev` (avec détection de *race conditions* via `go test -race`).
