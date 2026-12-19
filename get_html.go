package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// clientHTTP est partage par tous les appels. Le reutiliser permet de
// garder les connexions ouvertes entre deux requetes vers le meme hote,
// ce qui evite de refaire la poignee de main TLS a chaque page.
//
// Le delai d'expiration n'est pas un detail de confort : sans lui, un
// serveur qui accepte la connexion puis ne repond jamais bloquerait le
// robot indefiniment. http.Client n'en impose aucun par defaut.
var clientHTTP = &http.Client{
	Timeout: 10 * time.Second,
}

// getHTML recupere le HTML d'une page.
func getHTML(rawURL string) (string, error) {
	requete, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}

	// Beaucoup de serveurs refusent les clients sans identite, ou les
	// traitent differemment. S'annoncer est aussi une politesse envers
	// l'administrateur du site, qui peut ainsi nous reconnaitre dans
	// ses journaux.
	requete.Header.Set("User-Agent", "BootCrawler/1.0")

	reponse, err := clientHTTP.Do(requete)
	if err != nil {
		return "", err
	}
	// Fermer le corps meme quand on ne le lit pas : sinon la connexion
	// n'est pas rendue au pool et finit par fuir.
	defer reponse.Body.Close()

	// Do ne considere PAS un 404 ou un 500 comme une erreur : seul un
	// echec reseau en produit une. Sans ce controle, on analyserait la
	// page d'erreur du serveur comme si c'etait le contenu recherche.
	if reponse.StatusCode >= 400 {
		return "", fmt.Errorf("error: %d %s on %s", reponse.StatusCode, http.StatusText(reponse.StatusCode), rawURL)
	}

	// Le type est declare avec son encodage ("text/html; charset=utf-8"),
	// d'ou le HasPrefix plutot qu'une egalite. Un lien peut pointer vers
	// une image ou une archive : inutile d'y chercher des liens.
	contentType := reponse.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "text/html") {
		return "", fmt.Errorf("error: non-HTML content type %q on %s", contentType, rawURL)
	}

	corps, err := io.ReadAll(reponse.Body)
	if err != nil {
		return "", err
	}

	return string(corps), nil
}
