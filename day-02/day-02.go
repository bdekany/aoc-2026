package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

var resultat_part1 int
var resultat_part2 int

func positionDansSlice(char rune, champ []rune) int {
	for position, valeur := range champ {
		if valeur == char {
			fmt.Printf("DEBUG - caractère recherché : %q, champ : %q, position trouvée : %d\n", char, string(champ), position)
			return position
		}
	}
	return -1
}

func main() {
	champ := []rune("roygbv")
	occurrences := make(map[rune]int)
	debut := 0

	file, err := os.Open("puzzle-input.txt")
	if err != nil {
		log.Fatalf("impossible d'ouvrir puzzle-input.txt : %v", err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	for {
		char, _, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("erreur de lecture : %v", err)
		}

		ordre := append([]rune{}, champ[debut:]...)
		ordre = append(ordre, champ[:debut]...)
		positionDansOrdre := positionDansSlice(char, ordre)
		if positionDansOrdre == -1 {
			log.Fatalf("caractère %q absent du champ", char)
		}
		occurrences[char]++

		if positionDansOrdre == 0 {
			resultat_part1 += len(champ)
		} else {
			resultat_part1 += positionDansOrdre
		}
		fmt.Printf("DEBUG: Resulat %d\n", resultat_part1)

		position := (debut + positionDansOrdre) % len(champ)
		debut = position
	}

	for _, valeur := range occurrences {
		resultat_part2 += valeur * 6
	}

	fmt.Printf("Résultat partie 1 : %d\n", resultat_part1)
	fmt.Printf("Résultat partie 2 : %d\n", resultat_part2 - 5)
}
