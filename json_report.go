package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// writeJSONReport ecrit le rapport sur disque, sous forme d'un tableau
// JSON.
//
// Un tableau plutot que la carte telle quelle : les cles de la carte
// sont des URL normalisees, redondantes avec le champ URL de chaque
// fiche — et surtout, une carte Go ne garantit AUCUN ordre de parcours.
// Le langage le randomise meme deliberement, pour empecher d'en
// dependre par accident.
func writeJSONReport(pages map[string]PageData, filename string) error {
	// Tri des cles, pour que deux explorations du meme site produisent
	// le meme fichier. Sans cela le rapport changerait a chaque passage
	// sans qu'aucune page n'ait bouge — illisible dans un diff, et
	// impossible a comparer d'une semaine sur l'autre.
	cles := make([]string, 0, len(pages))
	for cle := range pages {
		cles = append(cles, cle)
	}
	sort.Strings(cles)

	triees := make([]PageData, 0, len(cles))
	for _, cle := range cles {
		triees = append(triees, pages[cle])
	}

	// Indentation de 2 espaces : le fichier est destine a etre lu et
	// versionne, pas seulement analyse par un programme.
	donnees, err := json.MarshalIndent(triees, "", "  ")
	if err != nil {
		return err
	}

	// 0644 : lisible par tous, modifiable par son seul proprietaire.
	if err := os.WriteFile(filename, donnees, 0644); err != nil {
		return err
	}

	fmt.Printf("Wrote %d page records to %s\n", len(triees), filename)
	return nil
}
