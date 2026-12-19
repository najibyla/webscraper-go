package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		input    string
		expected []string
	}{
		{
			name:     "absolute",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`,
			expected: []string{"https://crawler-test.com"},
		},
		// Le cas qui justifie le parametre baseURL : un chemin relatif
		// ne veut rien dire hors du contexte de la page qui le porte.
		{
			name:     "relative",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><a href="/path/one"><span>Boot.dev</span></a></body></html>`,
			expected: []string{"https://crawler-test.com/path/one"},
		},
		{
			name:     "finds all links",
			inputURL: "https://crawler-test.com",
			input: `<html><body>
				<a href="/path/one">Un</a>
				<a href="https://other.com/deux">Deux</a>
			</body></html>`,
			expected: []string{"https://crawler-test.com/path/one", "https://other.com/deux"},
		},
		// Un <a> sans href est un ancrage nomme, pas un lien.
		{
			name:     "skips anchors without href",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><a name="section">Ancrage</a><a href="/reel">Lien</a></body></html>`,
			expected: []string{"https://crawler-test.com/reel"},
		},
		{
			name:     "no links",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><p>Rien</p></body></html>`,
			expected: []string{},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("couldn't parse input URL: %v", err)
				return
			}

			actual, err := getURLsFromHTML(tc.input, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		input    string
		expected []string
	}{
		{
			name:     "relative",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><img src="/logo.png" alt="Logo"></body></html>`,
			expected: []string{"https://crawler-test.com/logo.png"},
		},
		{
			name:     "absolute",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><img src="https://cdn.other.com/logo.png"></body></html>`,
			expected: []string{"https://cdn.other.com/logo.png"},
		},
		{
			name:     "finds all images",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><img src="/un.png"><img src="/deux.jpg" alt="Deux"></body></html>`,
			expected: []string{"https://crawler-test.com/un.png", "https://crawler-test.com/deux.jpg"},
		},
		// Attribut manquant : l'image est ecartee, les autres sont
		// conservees. Une balise malformee ne doit pas faire perdre le
		// reste de la page.
		{
			name:     "skips images without src",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><img alt="sans source"><img src="/bonne.png"></body></html>`,
			expected: []string{"https://crawler-test.com/bonne.png"},
		},
		{
			name:     "no images",
			inputURL: "https://crawler-test.com",
			input:    `<html><body><p>Rien</p></body></html>`,
			expected: []string{},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("couldn't parse input URL: %v", err)
				return
			}

			actual, err := getImagesFromHTML(tc.input, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
