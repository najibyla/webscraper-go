package main

import (
	"fmt"
	"net/url"
)

// crawlPage explore une page puis lance une goroutine par lien trouve.
//
// Elle est TOUJOURS appelee comme goroutine, et l'appelant a toujours
// fait wg.Add(1) avant de la lancer. Faire le Add a l'interieur serait
// une course : main pourrait atteindre wg.Wait() avant que la goroutine
// n'ait demarre, et s'arreter alors qu'il reste du travail.
func (cfg *config) crawlPage(rawCurrentURL string) {
	// Depot du jeton : bloque tant que le tampon est plein, ce qui borne
	// le nombre de requetes simultanees. Fait DANS la goroutine, pas
	// avant son lancement — sinon l'appelant serait bloque et la
	// recursion deviendrait sequentielle.
	cfg.concurrencyControl <- struct{}{}

	// Le defer couvre tous les chemins de sortie, y compris les retours
	// anticipes sur erreur. Oublier l'un d'eux figerait le robot : un
	// jeton jamais rendu reduit la concurrence d'un cran a chaque fois,
	// et un wg.Done() manquant fait attendre main indefiniment.
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()

	if cfg.plafondAtteint() {
		return
	}

	courante, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("error parsing URL %s: %v\n", rawCurrentURL, err)
		return
	}

	// On ne veut pas explorer tout l'internet : un lien vers un autre
	// domaine est laisse de cote.
	if courante.Hostname() != cfg.baseURL.Hostname() {
		return
	}

	normalisee, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("error normalizing URL %s: %v\n", rawCurrentURL, err)
		return
	}

	if !cfg.addPageVisit(normalisee, rawCurrentURL) {
		return
	}

	fmt.Printf("crawling %s\n", rawCurrentURL)

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		// La fiche minimale posee par addPageVisit reste en place : le
		// lien existe, il est simplement illisible.
		fmt.Println(err)
		return
	}

	// Les liens sont resolus par rapport a l'URL COURANTE et non a la
	// base : un chemin relatif se lit depuis la page qui le porte.
	donnees := extractPageData(html, rawCurrentURL)
	cfg.enregistrerDonnees(normalisee, donnees)

	for _, lien := range donnees.OutgoingLinks {
		// wg.Add AVANT le lancement, systematiquement.
		cfg.wg.Add(1)
		go cfg.crawlPage(lien)
	}
}
