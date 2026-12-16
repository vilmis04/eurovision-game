// Package scoring turns a player's predictions into points. It has no framework imports, so its rules are tested
// without a database.
package scoring

import (
	"cmp"
	"slices"
)

type Finalist struct {
	CountryID   int64
	FinalPoints int
	FinalOrder  int
}

type Pick struct {
	CountryID      int64
	PickedForFinal bool
	FinalPlace     *int
}

const (
	qualifierPoints   = 5
	exactWinnerPoints = 25
)

// placePointsByDistance holds the final's points for a placed country, by how far the predicted place is from the
// actual one. A distance past the end earns nothing.
var placePointsByDistance = []int{12, 8, 5, 3, 2, 1}

// Total scores the semi-final picks, and the final's places once the final has results.
func Total(finalists []Finalist, picks []Pick, isFinalScored bool) int {
	finalistIDs := make(map[int64]bool, len(finalists))
	for _, finalist := range finalists {
		finalistIDs[finalist.CountryID] = true
	}

	total := semiPoints(finalistIDs, picks)
	if isFinalScored {
		total += finalPoints(rankFinalists(finalists), picks)
	}

	return total
}

// rankFinalists orders finalists by their points in the final, breaking ties by running order, and returns each country's
// place, starting at 1.
func rankFinalists(finalists []Finalist) map[int64]int {
	ranked := slices.Clone(finalists)
	slices.SortFunc(ranked, func(first, second Finalist) int {
		return cmp.Or(
			cmp.Compare(second.FinalPoints, first.FinalPoints),
			cmp.Compare(first.FinalOrder, second.FinalOrder),
			cmp.Compare(first.CountryID, second.CountryID),
		)
	})

	placeByCountry := make(map[int64]int, len(ranked))
	for index, finalist := range ranked {
		placeByCountry[finalist.CountryID] = index + 1
	}

	return placeByCountry
}

func semiPoints(finalistIDs map[int64]bool, picks []Pick) int {
	points := 0
	for _, pick := range picks {
		if pick.PickedForFinal && finalistIDs[pick.CountryID] {
			points += qualifierPoints
		}
	}

	return points
}

func finalPoints(placeByCountry map[int64]int, picks []Pick) int {
	points := 0
	for _, pick := range picks {
		actualPlace, isFinalist := placeByCountry[pick.CountryID]
		if pick.FinalPlace == nil || !isFinalist {
			continue
		}

		points += placePoints(actualPlace, *pick.FinalPlace)
	}

	return points
}

func placePoints(actualPlace, predictedPlace int) int {
	distance := actualPlace - predictedPlace
	if distance < 0 {
		distance = -distance
	}

	if distance == 0 && actualPlace == 1 {
		return exactWinnerPoints
	}
	if distance >= len(placePointsByDistance) {
		return 0
	}

	return placePointsByDistance[distance]
}
