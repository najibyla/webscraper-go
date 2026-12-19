package main

import "testing"

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		expected string
	}{
		// Les quatre ecritures que l'enonce donne comme equivalentes :
		// ni le schema ni la barre finale ne distinguent deux pages.
		{
			name:     "remove scheme",
			inputURL: "https://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove trailing slash",
			inputURL: "https://www.boot.dev/blog/path/",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove http scheme",
			inputURL: "http://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove http scheme and trailing slash",
			inputURL: "http://www.boot.dev/blog/path/",
			expected: "www.boot.dev/blog/path",
		},
		// La racine d'un site se reduit a l'hote seul, sans barre.
		{
			name:     "root with trailing slash",
			inputURL: "https://blog.boot.dev/",
			expected: "blog.boot.dev",
		},
		{
			name:     "root without trailing slash",
			inputURL: "https://blog.boot.dev",
			expected: "blog.boot.dev",
		},
		// Les noms de domaine sont insensibles a la casse.
		{
			name:     "lowercase host",
			inputURL: "https://WWW.Boot.Dev/blog",
			expected: "www.boot.dev/blog",
		},
		// En revanche la casse du chemin est significative : un serveur
		// peut servir deux pages differentes sous /Blog et /blog.
		{
			name:     "preserve path case",
			inputURL: "https://www.boot.dev/Blog",
			expected: "www.boot.dev/Blog",
		},
		// Chaine de requete et fragment ne designent pas une autre page
		// au sens ou l'entend ce robot.
		{
			name:     "drop query string",
			inputURL: "https://www.boot.dev/blog?page=2",
			expected: "www.boot.dev/blog",
		},
		{
			name:     "drop fragment",
			inputURL: "https://www.boot.dev/blog#section",
			expected: "www.boot.dev/blog",
		},
		// Le port fait partie de l'identite du serveur.
		{
			name:     "keep port",
			inputURL: "http://localhost:8080/path",
			expected: "localhost:8080/path",
		},
		// Plusieurs barres finales doivent toutes disparaitre, pas
		// seulement la derniere.
		{
			name:     "remove repeated trailing slashes",
			inputURL: "https://www.boot.dev/blog///",
			expected: "www.boot.dev/blog",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

// Une chaine franchement malformee doit produire une erreur plutot qu'un
// resultat fantaisiste. En Go, url.Parse est permissif : il faut un cas
// vraiment invalide, comme un caractere de controle, pour le faire
// echouer.
func TestNormalizeURLError(t *testing.T) {
	if _, err := normalizeURL("https://exa\x7fmple.com"); err == nil {
		t.Errorf("expected an error for a malformed URL, got none")
	}
}
