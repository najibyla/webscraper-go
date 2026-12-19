package main

import (
	"net/url"
	"strings"
)

// normalizeURL ramene une URL a une forme canonique, pour que deux
// ecritures differentes de la MEME page se comparent comme egales.
//
// Ce qui est conserve : l'hote et le chemin.
// Ce qui est ecarte : le schema, la chaine de requete, le fragment.
//
// Le resultat ne sert jamais a faire une requete — seulement a decider
// si deux liens menent au meme endroit.
func normalizeURL(rawURL string) (string, error) {
	// url.Parse est tres permissif : il accepte des chaines qui ne sont
	// pas des URL absolues. L'erreur rendue ici ne couvre donc que les
	// cas franchement malformes ; c'est a l'appelant de verifier qu'il
	// a bien un hote s'il en attend un.
	parsee, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	// Host, et non Hostname() : Host inclut le port. localhost:8080 et
	// localhost sont deux serveurs differents, les confondre serait
	// faux. Les noms de domaine sont insensibles a la casse, d'ou le
	// passage en minuscules.
	hote := strings.ToLower(parsee.Host)

	// Une barre oblique finale ne change pas la page servie. La casse du
	// chemin, elle, est conservee : un serveur a parfaitement le droit
	// de distinguer /Blog de /blog.
	chemin := strings.TrimRight(parsee.Path, "/")

	return hote + chemin, nil
}
