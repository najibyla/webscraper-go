package main

import "testing"

func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "h1",
			input:    `<html><body><h1>Welcome to Boot.dev</h1></body></html>`,
			expected: "Welcome to Boot.dev",
		},
		// Le h2 ne sert que de repli : une page sans h1 garde un titre.
		{
			name:     "h2 fallback",
			input:    `<html><body><h2>Un sous-titre</h2></body></html>`,
			expected: "Un sous-titre",
		},
		// Quand les deux sont presents, le h1 l'emporte — meme place
		// APRES le h2 dans le document. C'est l'ordre des appels qui
		// decide, pas l'ordre du source.
		{
			name:     "h1 wins even when it comes after h2",
			input:    `<html><body><h2>Secondaire</h2><h1>Principal</h1></body></html>`,
			expected: "Principal",
		},
		{
			name:     "no heading",
			input:    `<html><body><p>Pas de titre ici.</p></body></html>`,
			expected: "",
		},
		// Text() descend dans l'arbre, contrairement a un decoupage naif
		// sur les chevrons.
		{
			name:     "nested elements",
			input:    `<html><body><h1>Bienvenue sur <span>Boot.dev</span></h1></body></html>`,
			expected: "Bienvenue sur Boot.dev",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if actual := getHeadingFromHTML(tc.input); actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected: %q, actual: %q", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "first of several",
			input: `<html><body><main>
				<p>Learn to code by building real projects.</p>
				<p>This is the second paragraph.</p>
			</main></body></html>`,
			expected: "Learn to code by building real projects.",
		},
		{
			name:     "no paragraph",
			input:    `<html><body><h1>Titre seul</h1></body></html>`,
			expected: "",
		},
		// Le premier paragraphe du DOCUMENT, ou qu'il se trouve dans
		// l'arbre — ici dans un en-tete, avant le corps du texte.
		{
			name: "first in document order",
			input: `<html><body>
				<header><p>Un entrefilet</p></header>
				<main><p>Le corps du texte</p></main>
			</body></html>`,
			expected: "Un entrefilet",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if actual := getFirstParagraphFromHTML(tc.input); actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected: %q, actual: %q", i, tc.name, tc.expected, actual)
			}
		})
	}
}
