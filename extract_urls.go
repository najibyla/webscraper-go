package main

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// versURLAbsolue fabrique une URL absolue a partir d'une valeur
// d'attribut, qui peut etre relative ("/logo.png"), absolue, ou
// carrement invalide.
//
// Le booleen dit si la valeur est exploitable. Une page reelle contient
// toutes sortes de href douteux — "javascript:void(0)", "#", des
// guillemets mal fermes — et un seul d'entre eux ne doit pas faire
// echouer l'extraction de toute la page.
func versURLAbsolue(valeur string, baseURL *url.URL) (string, bool) {
	valeur = strings.TrimSpace(valeur)
	if valeur == "" {
		return "", false
	}

	relative, err := url.Parse(valeur)
	if err != nil {
		return "", false
	}

	// ResolveReference applique la regle des navigateurs : si la valeur
	// est deja absolue elle l'emporte, sinon elle est resolue par
	// rapport a la base.
	return baseURL.ResolveReference(relative).String(), true
}

// getURLsFromHTML rend tous les liens cliquables de la page, en URL
// absolues et NON normalisees — la normalisation viendra au moment de
// comparer.
func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	urls := []string{}
	doc.Find("a").Each(func(_ int, selection *goquery.Selection) {
		// Un <a> sans href est un ancrage nomme, pas un lien : Attr rend
		// alors false et la valeur est ecartee.
		href, existe := selection.Attr("href")
		if !existe {
			return
		}

		if absolue, ok := versURLAbsolue(href, baseURL); ok {
			urls = append(urls, absolue)
		}
	})

	return urls, nil
}

// getImagesFromHTML rend toutes les images de la page, meme traitement
// que les liens.
func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	urls := []string{}
	doc.Find("img").Each(func(_ int, selection *goquery.Selection) {
		src, existe := selection.Attr("src")
		if !existe {
			return
		}

		if absolue, ok := versURLAbsolue(src, baseURL); ok {
			urls = append(urls, absolue)
		}
	})

	return urls, nil
}
