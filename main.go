package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	foundItems := ParseSpheres()

	spoiler := ParseSpoiler()

	ignoreFile, _ := os.ReadFile("ignore.txt")
	ignoreList := strings.Split(string(ignoreFile), "\r\n")

	currentSphere := 0
	for {

		currentSphere++

		currentSpoilerItems := spoiler[currentSphere]

		foundItem := false
		for _, spoilerItem := range currentSpoilerItems {
			found := false
			if strings.Contains(spoilerItem.Location, "EVENT") {
				continue
			}

			if spoilerItem.Item == spoilerItem.Location {
				continue
			}

			if strings.Contains(spoilerItem.Receiver, "SMW") {
				if spoilerItem.Finder == "SMW" && spoilerItem.Item == "Boss Token" {
					continue
				}
			}

			if strings.Contains(spoilerItem.Receiver, "Clique") {
				if spoilerItem.Location == "In the Player's Mind" {
					continue
				}
			}

			if spoilerItem.Receiver == "SlaySpire" {
				if strings.Contains(spoilerItem.Item, "Act 1 Boss") || strings.Contains(spoilerItem.Item, "Act 2 Boss") || strings.Contains(spoilerItem.Item, "Act 3 Boss") {
					continue
				}
			}

			if spoilerItem.Receiver == "DLCQuest1" || spoilerItem.Receiver == "DLCQuest2" {
				if strings.Contains(spoilerItem.Item, "coins") {
					continue
				}
			}

			if spoilerItem.Receiver == "PKMN_RedBlue" {
				if strings.Contains(spoilerItem.Location, "Wild Pokemon") {
					continue
				}

				if strings.Contains(spoilerItem.Location, "Rod Pokemon") {
					continue
				}

				if strings.Contains(spoilerItem.Item, "Static ") {
					continue
				}

				if strings.Contains(spoilerItem.Location, "Evolution - ") {
					continue
				}
			}

			if spoilerItem.Receiver == "PKMN_Emerald" {
				if strings.Contains(spoilerItem.Item, "CATCH_") {
					continue
				}
				if strings.Contains(spoilerItem.Location, "_LOCATION") {
					continue
				}
			}

			if spoilerItem.Receiver == "Factorio" {
				if strings.Contains(spoilerItem.Item, "Automated ") {
					continue
				}
			}

			if spoilerItem.Receiver == "HollowKnight" {
				if strings.Contains(spoilerItem.Item, "[") {
					continue
				}
			}

			if spoilerItem.Receiver == "LTTP" {
				if spoilerItem.Location == "Floodgate" {
					continue
				}
			}

			if spoilerItem.Receiver == "Minecraft" {
				if spoilerItem.Item == "Blaze Rods" {
					continue
				}
			}

			if spoilerItem.Receiver == "Witness1" || spoilerItem.Receiver == "Witness2" {
				if strings.Contains(spoilerItem.Item, "+1 Laser") {
					continue
				}
			}

			if spoilerItem.Receiver == "Doom1993" {
				if strings.Contains(spoilerItem.Item, " - Complete") {
					continue
				}
			}

			for _, foundItem := range foundItems {
				if spoilerItem.Location == foundItem.Location {
					found = true
					break
				}
			}
			if !found {
				if ArrayContains(ignoreList, spoilerItem.Location) {
					continue
				}
				fmt.Printf("%s: %s\n", spoilerItem.Finder, spoilerItem.Location)
				foundItem = true
			}
		}

		println(currentSphere)
		if foundItem {
			break
		}
	}
}

func ArrayContains(array []string, val string) bool {
	for _, item := range array {
		if item == val {
			return true
		}
	}
	return false
}
