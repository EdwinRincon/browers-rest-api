package domain

import "slices"

// positions holds the places in which a player can play, from the goalkeeper to the forwards.
var positions = []string{
	"por",          // portero
	"lati", "latd", // laterales izquierdo y derecho
	"ceni", "cenm", "cend", // centrales izquierdo, medio y derecho
	"med",                 // mediocampista
	"deli", "del", "deld", // delanteros izquierdo, centro y derecho
}

func isPosition(position string) bool {
	return slices.Contains(positions, position)
}
