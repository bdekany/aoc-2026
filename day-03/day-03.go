package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const inputFile = "puzzle-input.txt"

// Carte compacte une grille ne contenant que des points et des dièses :
// un bit par case (1 pour '#', 0 pour '.').
type Carte struct {
	largeur int
	hauteur int
	cases   []uint64
}

func (c *Carte) definir(x, y int, valeur rune) error {
	if valeur != '.' && valeur != '#' {
		return fmt.Errorf("rune non prise en charge %q en (%d, %d)", valeur, x, y)
	}
	if valeur == '.' {
		return nil
	}

	index := y*c.largeur + x
	c.cases[index/64] |= uint64(1) << (index % 64)
	return nil
}

func (c Carte) runeEn(x, y int) rune {
	index := y*c.largeur + x
	if c.cases[index/64]&(uint64(1)<<(index%64)) != 0 {
		return '#'
	}
	return '.'
}

// compterCarres compte les carrés dont les côtés sont alignés sur la carte.
func compterCarres(carte Carte) int64 {
	var resultatPart1 int64

	for y := 0; y < carte.hauteur; y++ {
		for xGauche := 0; xGauche < carte.largeur; xGauche++ {
			if carte.runeEn(xGauche, y) != '#' {
				continue
			}

			for xDroite := xGauche + 1; xDroite < carte.largeur; xDroite++ {
				if carte.runeEn(xDroite, y) != '#' {
					continue
				}

				cote := xDroite - xGauche
				yBas := y + cote
				if yBas < carte.hauteur &&
					carte.runeEn(xGauche, yBas) == '#' &&
					carte.runeEn(xDroite, yBas) == '#' {
					resultatPart1++
				}
			}
		}
	}
	return resultatPart1
}

func lireCarte(nomFichier string) (Carte, error) {
	fichier, err := os.Open(nomFichier)
	if err != nil {
		return Carte{}, err
	}
	defer fichier.Close()

	scanner := bufio.NewScanner(fichier)
	buffer := make([]byte, 0, 128*1024)
	scanner.Buffer(buffer, 1024*1024)

	var lignes [][]rune
	largeur := -1
	for scanner.Scan() {
		ligne := []rune(scanner.Text())
		if largeur == -1 {
			largeur = len(ligne)
		} else if len(ligne) != largeur {
			return Carte{}, fmt.Errorf("la ligne %d a une largeur différente", len(lignes)+1)
		}
		lignes = append(lignes, ligne)
	}
	if err := scanner.Err(); err != nil {
		return Carte{}, err
	}
	if largeur <= 0 || len(lignes) == 0 {
		return Carte{}, fmt.Errorf("la carte est vide")
	}

	nombreCases := largeur * len(lignes)
	carte := Carte{
		largeur: largeur,
		hauteur: len(lignes),
		cases:   make([]uint64, (nombreCases+63)/64),
	}
	for y, ligne := range lignes {
		for x, valeur := range ligne {
			if err := carte.definir(x, y, valeur); err != nil {
				return Carte{}, err
			}
		}
	}
	return carte, nil
}

func main() {
	carte, err := lireCarte(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	resultatPart1 := compterCarres(carte)
	fmt.Printf("resultat_part1: %d\n", resultatPart1)
}
