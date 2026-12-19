package main

import "net/url"

// PageData rassemble tout ce qu'on retient d'une page.
//
// Les etiquettes JSON sont en snake_case alors que les champs Go sont en
// CamelCase : les premieres fixent le format du rapport, les seconds
// doivent commencer par une majuscule pour etre exportes — sans quoi
// encoding/json ne les verrait meme pas.
type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

// extractPageData rassemble en une seule structure ce que les fonctions
// precedentes savent deja extraire. Aucune logique nouvelle ici,
// seulement une mise en forme — mais c'est cette forme que manipulera
// tout le reste du programme, jusqu'au rapport final.
//
// La signature ne rend pas d'erreur : une page illisible donne une fiche
// aux champs vides plutot que d'interrompre l'exploration. Un robot qui
// s'arrete au premier HTML malforme ne va pas loin.
func extractPageData(html, pageURL string) PageData {
	donnees := PageData{
		URL:            pageURL,
		Heading:        getHeadingFromHTML(html),
		FirstParagraph: getFirstParagraphFromHTML(html),
		OutgoingLinks:  []string{},
		ImageURLs:      []string{},
	}

	// Si l'URL de la page est inexploitable, on ne peut resoudre aucun
	// lien relatif : les listes restent vides, mais le titre et le
	// paragraphe sont conserves.
	base, err := url.Parse(pageURL)
	if err != nil {
		return donnees
	}

	if liens, err := getURLsFromHTML(html, base); err == nil {
		donnees.OutgoingLinks = liens
	}

	if images, err := getImagesFromHTML(html, base); err == nil {
		donnees.ImageURLs = images
	}

	return donnees
}
