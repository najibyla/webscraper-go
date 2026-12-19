package main

import (
	"fmt"
	"os"
)

func main() {
	// os.Args contient d'abord le chemin du programme ; les arguments de
	// l'utilisateur ne commencent qu'a l'indice 1.
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	// Trop d'arguments est refuse plutot qu'ignore en silence : si
	// l'utilisateur en a passe deux, c'est qu'il attendait quelque chose
	// que le programme ne sait pas faire.
	if len(args) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	baseURL := args[0]
	fmt.Printf("starting crawl of: %s\n", baseURL)

	pages := map[string]int{}
	crawlPage(baseURL, baseURL, pages)

	fmt.Println()
	for normalisee, compte := range pages {
		fmt.Printf("%d - %s\n", compte, normalisee)
	}
}
