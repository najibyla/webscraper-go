package main

import (
	"fmt"
	"net/url"
)

// crawlPage parcourt un site de proche en proche, en comptant combien de
// fois chaque page interne est citee.
//
// La carte `pages` est passee a chaque appel recursif et modifiee sur
// place. Elle joue deux roles a la fois : le resultat recherche, et la
// memoire de ce qui a deja ete visite — sans elle, deux pages qui se
// citent mutuellement feraient tourner la recursion indefiniment.
//
// En Go, une carte est un type reference : la passer par valeur suffit a
// ce que les modifications soient vues par l'appelant. Nul besoin d'un
// pointeur, ni de rendre la carte comme le fait la version TypeScript.
func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	base, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("error parsing base URL %s: %v\n", rawBaseURL, err)
		return
	}

	courante, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("error parsing current URL %s: %v\n", rawCurrentURL, err)
		return
	}

	// On ne veut pas explorer tout l'internet : un lien vers un autre
	// domaine est laisse de cote.
	if courante.Hostname() != base.Hostname() {
		return
	}

	normalisee, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("error normalizing URL %s: %v\n", rawCurrentURL, err)
		return
	}

	// Deja vue : on incremente et on s'arrete la. C'est ce retour
	// anticipe qui garantit que la recursion termine, puisque chaque
	// page n'est developpee qu'une fois.
	if _, deja := pages[normalisee]; deja {
		pages[normalisee]++
		return
	}

	pages[normalisee] = 1

	fmt.Printf("crawling %s\n", rawCurrentURL)

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		// La page reste comptee — le lien existe bel et bien — mais il
		// n'y a rien a en extraire.
		fmt.Println(err)
		return
	}

	// Les liens sont resolus par rapport a l'URL COURANTE et non a la
	// base : un chemin relatif se lit depuis la page qui le porte. Les
	// resoudre depuis la racine donnerait des adresses fausses des
	// qu'on descend dans l'arborescence.
	liens, err := getURLsFromHTML(html, courante)
	if err != nil {
		fmt.Printf("error getting URLs from %s: %v\n", rawCurrentURL, err)
		return
	}

	for _, lien := range liens {
		crawlPage(rawBaseURL, lien, pages)
	}
}
