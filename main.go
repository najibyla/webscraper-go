package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

// Valeurs par defaut quand l'utilisateur ne precise rien. Volontairement
// modestes : un robot trop empresse se fait bloquer.
const (
	concurrenceParDefaut = 3
	pagesParDefaut       = 10
)

// lireEntier lit un argument numerique, ou rend la valeur par defaut
// s'il est absent. Un argument present mais absurde est refuse
// franchement : il vaut mieux s'arreter que d'explorer un site entier
// parce qu'un "dix" mal tape a ete silencieusement remplace.
func lireEntier(args []string, indice int, defaut int, nom string) int {
	if len(args) <= indice {
		return defaut
	}

	valeur, err := strconv.Atoi(args[indice])
	if err != nil || valeur < 1 {
		fmt.Printf("%s must be a positive integer, got %q\n", nom, args[indice])
		os.Exit(1)
	}

	return valeur
}

func main() {
	// os.Args contient d'abord le chemin du programme ; les arguments de
	// l'utilisateur ne commencent qu'a l'indice 1.
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	// usage: ./crawler URL maxConcurrency maxPages
	if len(args) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	rawBaseURL := args[0]
	maxConcurrency := lireEntier(args, 1, concurrenceParDefaut, "maxConcurrency")
	maxPages := lireEntier(args, 2, pagesParDefaut, "maxPages")

	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("error parsing base URL %s: %v\n", rawBaseURL, err)
		os.Exit(1)
	}

	fmt.Printf("starting crawl of: %s\n", rawBaseURL)

	cfg := &config{
		pages:              map[string]PageData{},
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)

	// Un seul Wait suffit : toutes les goroutines recursives partagent
	// le meme groupe d'attente.
	cfg.wg.Wait()

	fmt.Println()
	for normalisee, donnees := range cfg.pages {
		fmt.Printf("%s - %s\n", normalisee, donnees.Heading)
	}

	if err := writeJSONReport(cfg.pages, "report.json"); err != nil {
		fmt.Printf("error writing report: %v\n", err)
		os.Exit(1)
	}
}
