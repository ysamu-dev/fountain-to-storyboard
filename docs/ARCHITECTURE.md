# 🏗️ Architecture Technique — Fountain to Storyboard

Ce document décrit l'architecture logicielle de **fountain-to-storyboard**, le flux de données (pipeline) et les choix techniques retenus.

---

## 1. Vue d'ensemble du pipeline

L'application fonctionne comme un pipeline séquentiel transformant un fichier texte brut (`.fountain`) en une série d'images générées par IA :

```text
[Fichier .fountain]
        │
        ▼
┌───────────────────┐
│  Fountain Parser  │  (internal/fountain)
└─────────┬─────────┘
          │  []Scene (Heading, Actions, Characters)
          ▼
┌───────────────────┐
│  Prompt Builder   │  (internal/prompt - optionnel : LLM local)
└─────────┬─────────┘
          │  Prompts visuels + métadonnées
          ▼
┌───────────────────┐
│  ComfyUI Client   │  (internal/comfyui)
└─────────┬─────────┘
          │  HTTP POST (/prompt) + WebSocket (/ws)
          ▼
[Images PNG / Storyboard] ──► Dossier output/
```

---

## 2. Découpage des modules (`internal/`)

L'architecture suit les conventions standard Go en isolant la logique métier dans le répertoire `internal/` :

### `cmd/main.go` (Point d'entrée)
* Parse les arguments de la ligne de commande (`flag` ou `cobra`).
* Initialise les configurations (URL de ComfyUI, chemins des fichiers).
* Orchestre l'appel successif aux différents packages.

### `internal/fountain` (Analyse syntaxique)
* **`model.go`** : Définit les structures de données pivots (`Script`, `Scene`). Contrairement à un parser Fountain classique orienté mise en page, le modèle est orienté **contenu visuel** (regroupement par scène).
* **`parser.go`** : Utilise une machine à états ligne par ligne (`bufio.Scanner`) et des expressions régulières pour extraire :
  * Les en-têtes de scènes (`INT.`, `EXT.`).
  * Les blocs d'action (source principale pour la génération d'image).
  * Les personnages présents dans la scène.

### `internal/prompt` (Préparation des prompts - *À venir*)
* Transforme les données brutes d'une `Scene` en un prompt compréhensible par les modèles de diffusion (Flux, SDXL).
* **Mode Direct** : Concaténation structurée (`Heading` + `Actions` + mots-clés de style storyboard).
* **Mode LLM (Optionnel)** : Appel à une API locale (ex: Ollama) pour traduire le script en anglais et synthétiser l'action en description visuelle pure.

### `internal/comfyui` (Communication avec le moteur de rendu)
* **`client.go`** : Gère le cycle de vie d'une génération d'image auprès de l'API ComfyUI :
  1. **Chargement du template** : Lecture du fichier `workflow_api.json`.
  2. **Injection dynamique** : Modification des nœuds cibles (texte du prompt positif, `seed` aléatoire ou fixe).
  3. **Soumission (HTTP)** : Envoi d'un `POST` sur `/prompt` et récupération d'un `prompt_id`.
  4. **Suivi temps réel (WebSocket)** : Écoute sur `/ws?clientId=...` jusqu'à réception de l'événement `executing` avec `node: null` (fin du traitement).
  5. **Téléchargement (HTTP)** : Récupération de l'image finale via `/view` et sauvegarde dans `output/`.

---

## 3. Gestion de la concurrence et des erreurs

* **Traitement séquentiel vs parallèle** : Bien que Go excelle dans la concurrence, l'envoi vers ComfyUI est géré via une file d'attente (ou séquentiellement) afin de ne pas saturer la VRAM du GPU hébergeant ComfyUI.
* **Tolérance aux pannes** : Si une scène échoue lors de la génération, l'erreur est journalisée sans interrompre le traitement des scènes suivantes.
