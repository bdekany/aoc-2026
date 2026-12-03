package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

type occurrence struct {
	valeur string
	compte int
}

func main() {
	file, err := os.Open("puzzle-input.txt")
	if err != nil {
		log.Fatalf("impossible d'ouvrir puzzle-input.txt : %v", err)
	}
	defer file.Close()

	occurrences := make(map[string]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		occurrences[scanner.Text()]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("erreur lors de la lecture de puzzle-input.txt : %v", err)
	}

	plusFrequentes := make([]occurrence, 0, len(occurrences))
	for valeur, compte := range occurrences {
		plusFrequentes = append(plusFrequentes, occurrence{valeur, compte})
	}
	sort.Slice(plusFrequentes, func(i, j int) bool {
		if plusFrequentes[i].compte == plusFrequentes[j].compte {
			return plusFrequentes[i].valeur < plusFrequentes[j].valeur
		}
		return plusFrequentes[i].compte > plusFrequentes[j].compte
	})

	if len(plusFrequentes) < 3 {
		log.Fatal("le fichier doit contenir au moins trois valeurs distinctes")
	}

	produit := 1
	for _, entree := range plusFrequentes[:3] {
		valeur, err := strconv.Atoi(entree.valeur)
		if err != nil {
			log.Fatalf("valeur invalide %q : %v", entree.valeur, err)
		}
		fmt.Printf("%s : %d occurrence(s)\n", entree.valeur, entree.compte)
		produit *= valeur
	}
	fmt.Printf("Produit des 3 valeurs les plus fréquentes : %d\n", produit)

	produitDernieres := 1
	for _, entree := range plusFrequentes[len(plusFrequentes)-3:] {
		valeur, err := strconv.Atoi(entree.valeur)
		if err != nil {
			log.Fatalf("valeur invalide %q : %v", entree.valeur, err)
		}
		produitDernieres *= valeur
	}
	fmt.Printf("Produit des 3 valeurs les moins fréquentes : %d\n", produitDernieres)
}
