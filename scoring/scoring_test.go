package scoring

import "testing"

// The 2024 entries of the old service's score/service_test.go, keyed by id: name, points in the final, and the
// player's pick and place.
const (
	serbia int64 = iota + 1
	ireland
	poland
	croatia
	iceland
	slovenia
	finland
	moldova
	azerbaijan
	australia
)

var portedEntries = []struct {
	finalist       Finalist
	isInFinal      bool
	pickedForFinal bool
	finalPlace     int
}{
	{Finalist{CountryID: serbia, FinalPoints: 5}, true, true, 2},
	{Finalist{CountryID: ireland, FinalPoints: 50}, true, false, 1},
	{Finalist{CountryID: poland, FinalPoints: 10}, true, true, 6},
	{Finalist{CountryID: croatia, FinalPoints: 45}, true, false, 7},
	{Finalist{CountryID: iceland, FinalPoints: 15}, true, true, 8},
	{Finalist{CountryID: slovenia, FinalPoints: 40}, false, false, 9},
	{Finalist{CountryID: finland, FinalPoints: 20}, false, true, 10},
	{Finalist{CountryID: moldova, FinalPoints: 35}, false, false, 4},
	{Finalist{CountryID: azerbaijan, FinalPoints: 25}, false, true, 3},
	{Finalist{CountryID: australia, FinalPoints: 30}, false, false, 5},
}

func portedCountries(isOnlyFinalists bool) []Finalist {
	finalists := []Finalist{}
	for _, entry := range portedEntries {
		if entry.isInFinal || !isOnlyFinalists {
			finalists = append(finalists, entry.finalist)
		}
	}

	return finalists
}

func portedPicks() []Pick {
	picks := make([]Pick, 0, len(portedEntries))
	for _, entry := range portedEntries {
		picks = append(picks, Pick{
			CountryID:      entry.finalist.CountryID,
			PickedForFinal: entry.pickedForFinal,
			FinalPlace:     &entry.finalPlace,
		})
	}

	return picks
}

func TestRankFinalistsPlacesEveryCountryByPoints(t *testing.T) {
	placeByCountry := rankFinalists(portedCountries(false))

	expectedPlaces := map[int64]int{
		ireland: 1, croatia: 2, slovenia: 3, moldova: 4, australia: 5,
		azerbaijan: 6, finland: 7, iceland: 8, poland: 9, serbia: 10,
	}
	if len(placeByCountry) != len(expectedPlaces) {
		t.Fatalf("ranked %d countries, want %d", len(placeByCountry), len(expectedPlaces))
	}
	for countryID, expectedPlace := range expectedPlaces {
		if placeByCountry[countryID] != expectedPlace {
			t.Errorf("country %d placed %d, want %d", countryID, placeByCountry[countryID], expectedPlace)
		}
	}
}

func TestPortedSemiPoints(t *testing.T) {
	finalistIDs := map[int64]bool{}
	for _, finalist := range portedCountries(true) {
		finalistIDs[finalist.CountryID] = true
	}

	if points := semiPoints(finalistIDs, portedPicks()); points != 15 {
		t.Errorf("semi points = %d, want 15", points)
	}
}

func TestPortedFinalPoints(t *testing.T) {
	if points := finalPoints(rankFinalists(portedCountries(false)), portedPicks()); points != 71 {
		t.Errorf("final points = %d, want 71", points)
	}
}

// Semi: Serbia, Poland and Iceland qualified as picked = 15. Final, ranked by points: Ireland 1 (placed 1: winner
// 25), Croatia 2 (placed 7: 1), Iceland 3 (placed 8: 1), Poland 4 (placed 6: 5), Serbia 5 (placed 2: 3) = 35.
func TestPortedTotal(t *testing.T) {
	if total := Total(portedCountries(true), portedPicks(), true); total != 50 {
		t.Errorf("total = %d, want 50", total)
	}
}

func TestScoringRules(t *testing.T) {
	threeFinalists := []Finalist{
		{CountryID: 1, FinalPoints: 300, FinalOrder: 2},
		{CountryID: 2, FinalPoints: 200, FinalOrder: 1},
		{CountryID: 3, FinalPoints: 100, FinalOrder: 3},
	}
	sevenFinalists := []Finalist{
		{CountryID: 1, FinalPoints: 70}, {CountryID: 2, FinalPoints: 60}, {CountryID: 3, FinalPoints: 50},
		{CountryID: 4, FinalPoints: 40}, {CountryID: 5, FinalPoints: 30}, {CountryID: 6, FinalPoints: 20},
		{CountryID: 7, FinalPoints: 10},
	}
	tiedFinalists := []Finalist{
		{CountryID: 1, FinalPoints: 100, FinalOrder: 9},
		{CountryID: 2, FinalPoints: 100, FinalOrder: 4},
	}

	cases := []struct {
		rule          string
		finalists     []Finalist
		picks         []Pick
		isFinalScored bool
		expected      int
	}{
		{"a Top 10 pick that qualified earns 5", threeFinalists, []Pick{{CountryID: 2, PickedForFinal: true}}, false, 5},
		{"a Top 10 pick that didn't qualify earns nothing", threeFinalists, []Pick{{CountryID: 9, PickedForFinal: true}}, false, 0},
		{"the winner placed first earns 25", threeFinalists, []Pick{place(1, 1)}, true, 25},
		{"another exact place earns 12", threeFinalists, []Pick{place(2, 2)}, true, 12},
		{"one place off earns 8", sevenFinalists, []Pick{place(1, 2)}, true, 8},
		{"two places off earns 5", sevenFinalists, []Pick{place(1, 3)}, true, 5},
		{"three places off earns 3", sevenFinalists, []Pick{place(1, 4)}, true, 3},
		{"four places off earns 2", sevenFinalists, []Pick{place(1, 5)}, true, 2},
		{"five places off earns 1", sevenFinalists, []Pick{place(1, 6)}, true, 1},
		{"six places off earns nothing", sevenFinalists, []Pick{place(1, 7)}, true, 0},
		{"a pick without a place earns nothing in the final", threeFinalists, []Pick{{CountryID: 1}}, true, 0},
		{"a place on a non-finalist earns nothing", threeFinalists, []Pick{place(9, 1)}, true, 0},
		{"tied points rank by running order", tiedFinalists, []Pick{place(2, 1), place(1, 2)}, true, 25 + 12},
		{"before the final is scored only semi points count", threeFinalists, []Pick{{CountryID: 1, PickedForFinal: true, FinalPlace: new(1)}}, false, 5},
		{"once the final is scored both count", threeFinalists, []Pick{{CountryID: 1, PickedForFinal: true, FinalPlace: new(1)}}, true, 5 + 25},
	}

	for _, testCase := range cases {
		t.Run(testCase.rule, func(t *testing.T) {
			if total := Total(testCase.finalists, testCase.picks, testCase.isFinalScored); total != testCase.expected {
				t.Errorf("total = %d, want %d", total, testCase.expected)
			}
		})
	}
}

func place(countryID int64, finalPlace int) Pick {
	return Pick{CountryID: countryID, FinalPlace: &finalPlace}
}
