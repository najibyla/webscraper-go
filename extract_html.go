package main

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// getHeadingFromHTML rend le titre principal de la page.
//
// Le <h1> est le premier choix ; a defaut, le <h2> sert de repli. Toutes
// les pages n'ont pas de <h1>, et un titre approximatif vaut mieux
// qu'aucun titre dans un rapport.
//
// Rend une chaine vide — et non une erreur — quand il n'y a ni l'un ni
// l'autre : l'appelant n'a pas a distinguer "absent" de "vide", un
// rapport affiche une case vide dans les deux cas.
func getHeadingFromHTML(html string) string {
	// goquery lit depuis un io.Reader ; strings.NewReader satisfait
	// cette interface sans copier la chaine.
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	// First() prend le premier element de la selection. On interroge h1
	// d'abord, h2 ensuite : l'ordre des appels porte la priorite, pas
	// l'ordre dans le document.
	if titre := doc.Find("h1").First(); titre.Length() > 0 {
		return strings.TrimSpace(titre.Text())
	}

	if titre := doc.Find("h2").First(); titre.Length() > 0 {
		return strings.TrimSpace(titre.Text())
	}

	return ""
}

// getFirstParagraphFromHTML rend le texte du premier <p> du document.
func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	paragraphe := doc.Find("p").First()
	if paragraphe.Length() == 0 {
		return ""
	}

	// Text() descend dans l'arbre et concatene le texte des elements
	// imbriques. TrimSpace retire l'indentation du source HTML, qui fait
	// partie du texte mais pas du contenu.
	return strings.TrimSpace(paragraphe.Text())
}
