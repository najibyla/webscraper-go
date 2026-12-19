package main

import (
	"reflect"
	"testing"
)

func TestExtractPageData(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com",
		Heading:        "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/link1"},
		ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

// Une page vide doit rendre des champs vides et des tranches vides —
// pas nil. La difference compte : en JSON, une tranche nil se serialise
// en "null" alors qu'une tranche vide donne "[]", et un lecteur du
// rapport n'a pas a distinguer les deux.
func TestExtractPageDataEmpty(t *testing.T) {
	actual := extractPageData(`<html><body></body></html>`, "https://a.com/page")

	expected := PageData{
		URL:            "https://a.com/page",
		Heading:        "",
		FirstParagraph: "",
		OutgoingLinks:  []string{},
		ImageURLs:      []string{},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

// Le champ URL reprend l'adresse fournie telle quelle, sans
// normalisation : c'est la page reellement visitee qui interesse le
// rapport.
func TestExtractPageDataKeepsURLAsGiven(t *testing.T) {
	actual := extractPageData(`<html><body><h1>T</h1></body></html>`, "https://A.com/Page/")

	if actual.URL != "https://A.com/Page/" {
		t.Errorf("expected the URL to be kept as given, got %q", actual.URL)
	}
}
