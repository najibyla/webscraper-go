package main

import (
	"net/url"
	"sync"
)

// config porte tout ce que les goroutines se partagent.
//
// Contrairement a la version TypeScript, il y a ici du VRAI parallelisme :
// plusieurs goroutines peuvent s'executer en meme temps sur des cœurs
// differents. Tout acces a `pages` doit donc etre protege — sans quoi
// deux ecritures simultanees dans la carte font paniquer Go, qui detecte
// l'acces concurrent et arrete le programme.
type config struct {
	pages   map[string]PageData
	baseURL *url.URL

	// Protege `pages`. Un pointeur, pour que la valeur copiee par le
	// recepteur de methode designe bien le meme verrou.
	mu *sync.Mutex

	// Canal tampon de jetons. Chaque goroutine en depose un en
	// commencant et le retire en finissant ; l'envoi bloque quand le
	// tampon est plein. La taille du tampon est donc exactement le
	// nombre de requetes simultanees autorisees. C'est l'equivalent
	// idiomatique du p-limit de la version TypeScript.
	concurrencyControl chan struct{}

	// Empeche main de rendre la main avant la fin des goroutines. Un
	// programme Go s'arrete des que main se termine, sans attendre
	// personne.
	wg *sync.WaitGroup

	maxPages int
}

// addPageVisit enregistre une visite et dit s'il faut aller chercher la
// page. Toute la logique se fait verrou tenu, en une seule section
// critique : verifier puis agir en deux temps laisserait la place a une
// autre goroutine entre les deux.
func (cfg *config) addPageVisit(normalizedURL, rawCurrentURL string) bool {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	// Plafond atteint : on cesse d'ouvrir de nouvelles pages. Les
	// goroutines deja lancees finissent leur travail.
	if len(cfg.pages) >= cfg.maxPages {
		return false
	}

	if _, deja := cfg.pages[normalizedURL]; deja {
		return false
	}

	// Fiche minimale posee tout de suite : elle reserve la place dans la
	// carte, ce qui empeche une autre goroutine de redemander la meme
	// page, et elle compte dans le plafond. Si la recuperation echoue,
	// cette fiche reste telle quelle — le rapport dira donc "ce lien
	// existe, mais je n'ai pas pu le lire", ce qui est une information
	// utile plutot qu'un silence.
	cfg.pages[normalizedURL] = PageData{URL: rawCurrentURL}
	return true
}

// enregistrerDonnees remplace la fiche minimale par les donnees reelles.
func (cfg *config) enregistrerDonnees(normalizedURL string, donnees PageData) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	cfg.pages[normalizedURL] = donnees
}

// plafondAtteint permet de renoncer tot, avant meme de normaliser l'URL
// ou de toucher au reseau.
func (cfg *config) plafondAtteint() bool {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	return len(cfg.pages) >= cfg.maxPages
}
