package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const nombrePressionsMax = 3

type typeBouton int

const (
	boutonAjout typeBouton = iota
	boutonMultiplication
	boutonDivision
	boutonRemplacement
	boutonOctal
	boutonRetour
)

type bouton struct {
	typeBouton typeBouton
	valeur     int
	ancien     string
	nouveau    string
}

func main() {
	contenu, err := os.ReadFile("puzzle-input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "erreur lors de la lecture de puzzle-input.txt : %v\n", err)
		os.Exit(1)
	}

	boutons, err := analyserBoutons(string(contenu))
	if err != nil {
		fmt.Fprintf(os.Stderr, "entrée invalide : %v\n", err)
		os.Exit(1)
	}

	// Un ensemble évite de compter plusieurs fois une même valeur atteinte par
	// des séquences différentes. L'exploration exhaustive est petite : au plus
	// trois niveaux et autant de branches que de boutons.
	atteignables := map[int]struct{}{0: {}}
	frontiere := map[int]struct{}{0: {}}
	for pression := 0; pression < nombrePressionsMax; pression++ {
		suivante := make(map[int]struct{})
		for valeur := range frontiere {
			for _, bouton := range boutons {
				resultat := appliquerBouton(valeur, bouton)
				suivante[resultat] = struct{}{}
				atteignables[resultat] = struct{}{}
			}
		}
		frontiere = suivante
	}

	resultat_part1 := 0
	for valeur := range atteignables {
		resultat_part1 += valeur
	}

	fmt.Printf("resultat_part1=%d\n", resultat_part1)
}

func analyserBoutons(entree string) ([]bouton, error) {
	champs := strings.Fields(entree)
	boutons := make([]bouton, 0, len(champs))
	for _, champ := range champs {
		if len(champ) < 3 || champ[0] != '[' || champ[len(champ)-1] != ']' {
			return nil, fmt.Errorf("bouton mal formé : %q", champ)
		}
		texte := champ[1 : len(champ)-1]
		boutonCourant := bouton{}

		switch {
		case texte == "oct":
			boutonCourant.typeBouton = boutonOctal
		case texte == "bksp":
			boutonCourant.typeBouton = boutonRetour
		case strings.Contains(texte, "->"):
			parties := strings.Split(texte, "->")
			if len(parties) != 2 || parties[0] == "" || parties[1] == "" {
				return nil, fmt.Errorf("remplacement invalide : %q", champ)
			}
			boutonCourant.typeBouton = boutonRemplacement
			boutonCourant.ancien = parties[0]
			boutonCourant.nouveau = parties[1]
		case strings.HasPrefix(texte, "*"):
			valeur, err := strconv.Atoi(texte[1:])
			if err != nil {
				return nil, fmt.Errorf("multiplication invalide : %q", champ)
			}
			boutonCourant.typeBouton = boutonMultiplication
			boutonCourant.valeur = valeur
		case strings.HasPrefix(texte, "/"):
			valeur, err := strconv.Atoi(texte[1:])
			if err != nil || valeur == 0 {
				return nil, fmt.Errorf("division invalide : %q", champ)
			}
			boutonCourant.typeBouton = boutonDivision
			boutonCourant.valeur = valeur
		default:
			valeur, err := strconv.Atoi(texte)
			if err != nil {
				return nil, fmt.Errorf("ajout invalide : %q", champ)
			}
			boutonCourant.typeBouton = boutonAjout
			boutonCourant.valeur = valeur
		}
		boutons = append(boutons, boutonCourant)
	}
	return boutons, nil
}

func appliquerBouton(valeur int, bouton bouton) int {
	// Les transformations de chiffres utilisent une chaîne, puis Atoi normalise
	// les éventuels zéros initiaux pour conserver la valeur affichée comme int.
	affichage := strconv.Itoa(valeur)
	switch bouton.typeBouton {
	case boutonAjout:
		if valeur == 0 {
			return bouton.valeur
		}
		resultat, _ := strconv.Atoi(affichage + strconv.Itoa(bouton.valeur))
		return resultat
	case boutonMultiplication:
		return valeur * bouton.valeur
	case boutonDivision:
		return valeur / bouton.valeur
	case boutonRemplacement:
		resultat, _ := strconv.Atoi(strings.ReplaceAll(affichage, bouton.ancien, bouton.nouveau))
		return resultat
	case boutonOctal:
		resultat, _ := strconv.Atoi(strconv.FormatInt(int64(valeur), 8))
		return resultat
	case boutonRetour:
		if len(affichage) == 1 {
			return 0
		}
		resultat, _ := strconv.Atoi(affichage[:len(affichage)-1])
		return resultat
	default:
		panic("type de bouton inconnu")
	}
}
