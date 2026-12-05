package fountain

// Scene représente une scène découpée prête pour la génération de storyboard.
type Scene struct {
	Number     int      `json:"number"`
	Heading    string   `json:"heading"`    // Ex: INT. PETIT CAFÉ PARISIEN - MATIN
	Actions    []string `json:"actions"`    // Descriptions visuelles (base du prompt)
	Characters []string `json:"characters"` // Personnages présents dans la scène
	Dialogues  []string `json:"dialogues"`  // Répliques (utile pour contexte LLM éventuel)
}

// Script représente l'ensemble du scénario parsé.
type Script struct {
	Metadata map[string]string `json:"metadata"` // Title, Author, Draft...
	Scenes   []Scene           `json:"scenes"`
}
