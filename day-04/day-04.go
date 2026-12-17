package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	contenu, err := os.ReadFile("puzzle-input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "erreur lors de la lecture de puzzle-input.txt : %v\n", err)
		os.Exit(1)
	}

	lignes := strings.Split(strings.TrimRight(string(contenu), "\r\n"), "\n")
	for i := range lignes {
		lignes[i] = strings.TrimSuffix(lignes[i], "\r")
	}

	resultat_part1 := 0
	for _, ligne := range lignes {
		longueurMotif := longueurMotifMinimal(ligne)
		resultat_part1 += longueurMotif
		fmt.Printf("ligne=%q, cas=4, ajout=%d\n", ligne, longueurMotif)
	}

	fmt.Printf("resultat_part1=%d\n", resultat_part1)

	resultat_part2 := 0
	puzzleComplet := strings.Join(lignes, "")
	resultat_part2 = longueurMotifMinimal(puzzleComplet)

	fmt.Printf("resultat_part2=%d\n", resultat_part2)
}

func longueurMotifMinimal(ligne string) int {
	for longueurMotif := 1; longueurMotif < len(ligne); longueurMotif++ {
		motifValide := true
		for position := 0; position < longueurMotif && motifValide; position++ {
			lettre := byte('?')
			for index := position; index < len(ligne); index += longueurMotif {
				if ligne[index] == '?' {
					continue
				}
				if lettre != '?' && lettre != ligne[index] {
					motifValide = false
					break
				}
				lettre = ligne[index]
			}
		}

		if motifValide {
			return longueurMotif
		}
	}

	return len(ligne)
}
