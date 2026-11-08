package conval

import (
	"testing"
	"time"

	"github.com/ftl/hamradio/callsign"
	"github.com/stretchr/testify/assert"
)

func TestCounter_SimplestHappyPath(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules:    []ScoringRule{{Value: 1}},
			QSOBandRule: OncePerBand,
			MultiRules:  []ScoringRule{{Value: 2}},
		},
	}
	setup := Setup{}
	qso := QSO{}

	counter := NewCounter(definition, setup, nil)

	qsoScore := counter.Add(qso)

	assert.Equal(t, 1, qsoScore.Points, "points")
	assert.Equal(t, 2, qsoScore.Multis, "multis")
}

func TestFilterScoringRules(t *testing.T) {
	tt := []struct {
		desc           string
		rules          []ScoringRule
		myContinent    Continent
		myCountry      DXCCEntity
		myPrefix       string
		theirContinent Continent
		theirCountry   DXCCEntity
		theirPrefix    string
		band           ContestBand
		timestamp      time.Time
		qtcKind        QTCKind
		myExchange     QSOExchange
		theirExchange  QSOExchange
		selection      ruleSelection
		expected       []ScoringRule
	}{
		{
			desc:     "one simple unspecific rule",
			rules:    []ScoringRule{{Value: 1}},
			expected: []ScoringRule{{Value: 1}},
		},
		{
			desc: "my continent matching the specified continent",
			rules: []ScoringRule{
				{MyContinent: []Continent{Europa}, Value: 2},
				{Value: 1},
			},
			myContinent: Europa,
			expected: []ScoringRule{
				{MyContinent: []Continent{Europa}, Value: 2},
			},
		},
		{
			desc: "my continent not matching the excluded continent",
			rules: []ScoringRule{
				{MyContinent: []Continent{NotContinent, Europa}, Value: 2},
				{Value: 1},
			},
			myContinent: Africa,
			expected: []ScoringRule{
				{MyContinent: []Continent{NotContinent, Europa}, Value: 2},
			},
		},
		{
			desc: "my country matching the specified country",
			rules: []ScoringRule{
				{MyCountry: []DXCCEntity{"dl"}, Value: 2},
				{Value: 1},
			},
			myContinent: Europa,
			myCountry:   "dl",
			expected: []ScoringRule{
				{MyCountry: []DXCCEntity{"dl"}, Value: 2},
			},
		},
		{
			desc: "my country not matching the excluded country",
			rules: []ScoringRule{
				{MyCountry: []DXCCEntity{"not", "dl"}, Value: 2},
				{Value: 1},
			},
			myContinent: Europa,
			myCountry:   "f",
			expected: []ScoringRule{
				{MyCountry: []DXCCEntity{"not", "dl"}, Value: 2},
			},
		},
		{
			desc: "their continent matching the specified continent",
			rules: []ScoringRule{
				{TheirContinent: []Continent{Africa, Antarctica, Asia, NorthAmerica, Oceania, SouthAmerica}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Africa,
			theirCountry:   "zs",
			expected: []ScoringRule{
				{TheirContinent: []Continent{Africa, Antarctica, Asia, NorthAmerica, Oceania, SouthAmerica}, Value: 2},
			},
		},
		{
			desc: "their continent not matching the excluded continent",
			rules: []ScoringRule{
				{TheirContinent: []Continent{NotContinent, Africa, Antarctica, Asia, NorthAmerica, Oceania, SouthAmerica}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Europa,
			theirCountry:   "dl",
			expected: []ScoringRule{
				{TheirContinent: []Continent{NotContinent, Africa, Antarctica, Asia, NorthAmerica, Oceania, SouthAmerica}, Value: 2},
			},
		},
		{
			desc: "their country matching the specified country",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{"f"}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Europa,
			theirCountry:   "f",
			expected: []ScoringRule{
				{TheirCountry: []DXCCEntity{"f"}, Value: 2},
			},
		},
		{
			desc: "their country not matching the excluded country",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{"not", "f"}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Europa,
			theirCountry:   "dl",
			expected: []ScoringRule{
				{TheirCountry: []DXCCEntity{"not", "f"}, Value: 2},
			},
		},
		{
			desc: "their continent is the same as my continent",
			rules: []ScoringRule{
				{TheirContinent: []Continent{SameContinent}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Europa,
			theirCountry:   "f",
			expected: []ScoringRule{
				{TheirContinent: []Continent{SameContinent}, Value: 2},
			},
		},
		{
			desc: "their continent is other than my continent",
			rules: []ScoringRule{
				{TheirContinent: []Continent{OtherContinent}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Africa,
			theirCountry:   "zs",
			expected: []ScoringRule{
				{TheirContinent: []Continent{OtherContinent}, Value: 2},
			},
		},
		{
			desc: "their country is the same as my country",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{SameCountry}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Europa,
			theirCountry:   "dl",
			expected: []ScoringRule{
				{TheirCountry: []DXCCEntity{SameCountry}, Value: 2},
			},
		},
		{
			desc: "their country is other than my country",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{OtherCountry}, Value: 2},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Africa,
			theirCountry:   "zs",
			expected: []ScoringRule{
				{TheirCountry: []DXCCEntity{OtherCountry}, Value: 2},
			},
		},
		{
			desc: "band matching the specified band",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{"dl"}, Value: 2},
				{Bands: []ContestBand{Band10m, Band15m, Band20m}, Value: 3},
				{Bands: []ContestBand{Band40m, Band80m, Band160m}, Value: 4},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Africa,
			theirCountry:   "zs",
			band:           Band10m,
			expected: []ScoringRule{
				{Bands: []ContestBand{Band10m, Band15m, Band20m}, Value: 3},
			},
		},
		{
			desc: "band not matching the specified band",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{"dl"}, Value: 2},
				{Bands: []ContestBand{Band10m, Band15m, Band20m}, Value: 3},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Africa,
			theirCountry:   "zs",
			band:           Band40m,
			expected: []ScoringRule{
				{Value: 1},
			},
		},
		{
			desc: "exchange contains a specified property",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{"dl"}, Value: 2},
				{Property: MemberNumberProperty, Value: 3},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Africa,
			theirCountry:   "zs",
			theirExchange: QSOExchange{
				MemberNumberProperty: "1234",
			},
			selection: mostRelevantRule,
			expected: []ScoringRule{
				{Property: MemberNumberProperty, Value: 3},
			},
		},
		{
			desc: "exchange does not contain a specified property",
			rules: []ScoringRule{
				{TheirCountry: []DXCCEntity{"dl"}, Value: 2},
				{Property: MemberNumberProperty, Value: 3},
				{Value: 1},
			},
			myContinent:    Europa,
			myCountry:      "dl",
			theirContinent: Africa,
			theirCountry:   "zs",
			theirExchange:  QSOExchange{},
			expected: []ScoringRule{
				{Value: 1},
			},
		},
		{
			desc: "use additional weight to override a more specific rule",
			rules: []ScoringRule{
				{MyContinent: []Continent{NorthAmerica}, TheirContinent: []Continent{NorthAmerica}, Value: 1},
				{TheirCountry: []DXCCEntity{SameCountry}, AdditionalWeight: 10, Value: 0},
			},
			myContinent:    NorthAmerica,
			myCountry:      "k",
			theirContinent: NorthAmerica,
			theirCountry:   "k",
			expected: []ScoringRule{
				{TheirCountry: []DXCCEntity{SameCountry}, AdditionalWeight: 10, Value: 0},
			},
		},
		{
			desc: "find multiple matching rules for multis",
			rules: []ScoringRule{
				{Property: CQZoneProperty, BandRule: OncePerBand, Value: 1},
				{Property: DXCCEntityProperty, BandRule: OncePerBand, Value: 1},
			},
			myContinent:    NorthAmerica,
			myCountry:      "k",
			theirContinent: NorthAmerica,
			theirCountry:   "k",
			theirExchange: QSOExchange{
				CQZoneProperty:     "5",
				DXCCEntityProperty: "k",
			},
			expected: []ScoringRule{
				{Property: CQZoneProperty, BandRule: OncePerBand, Value: 1},
				{Property: DXCCEntityProperty, BandRule: OncePerBand, Value: 1},
			},
		},
		{
			desc: "minimum age",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "23"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "29"},
					},
					Value: 2,
				},
			},
			theirExchange: QSOExchange{
				AgeProperty: "28",
			},
			expected: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "23"},
					},
					Value: 1,
				},
			},
		},
		{
			desc: "maximum age",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Max: "23"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Max: "29"},
					},
					Value: 2,
				},
			},
			theirExchange: QSOExchange{
				AgeProperty: "28",
			},
			expected: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Max: "29"},
					},
					Value: 2,
				},
			},
		},
		{
			desc: "age in range",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "23", Max: "29"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "13", Max: "19"},
					},
					Value: 2,
				},
			},
			theirExchange: QSOExchange{
				AgeProperty: "28",
			},
			expected: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "23", Max: "29"},
					},
					Value: 1,
				},
			},
		},
		{
			desc: "age out of range",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "23", Max: "29"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "13", Max: "19"},
					},
					Value: 2,
				},
			},
			theirExchange: QSOExchange{
				AgeProperty: "20",
			},
			expected: []ScoringRule{},
		},
		{
			desc: "age below gap",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Min: "23"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Max: "19"},
					},
					Value: 2,
				},
			},
			theirExchange: QSOExchange{
				AgeProperty: "18",
			},
			expected: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: AgeProperty, Max: "19"},
					},
					Value: 2,
				},
			},
		},
		{
			desc: "only my class equals",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "my"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, TheirValue: "their"},
					},
					Value: 2,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "my", TheirValue: "their"},
					},
					Value: 3,
				},
			},
			myExchange: QSOExchange{
				ClassProperty: "my",
			},
			theirExchange: QSOExchange{},
			expected: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "my"},
					},
					Value: 1,
				},
			},
		},
		{
			desc: "no values matches all",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty},
					},
					Value: 4,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "my"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, TheirValue: "their"},
					},
					Value: 2,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "my", TheirValue: "their"},
					},
					Value: 3,
				},
			},
			myExchange: QSOExchange{
				ClassProperty: "my",
			},
			theirExchange: QSOExchange{},
			expected: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty},
					},
					Value: 4,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "my"},
					},
					Value: 1,
				},
			},
		},
		{
			desc: "only my class equals",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "v1", TheirValue: "v1"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "v2", TheirValue: "v2"},
					},
					Value: 2,
				},
				{
					Value: 3,
				},
			},
			myExchange: QSOExchange{
				ClassProperty: "v1",
			},
			theirExchange: QSOExchange{
				ClassProperty: "v2",
			},
			expected: []ScoringRule{
				{
					Value: 3,
				},
			},
		},
		{
			desc: "only the most relevant per property",
			rules: []ScoringRule{
				{
					Property: DXCCEntityProperty,
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "v1"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, TheirValue: "v2"},
					},
					Value: 2,
				},
				{
					Property: DXCCEntityProperty,
					Value:    3,
				},
			},
			myExchange: QSOExchange{
				ClassProperty: "v1",
			},
			theirExchange: QSOExchange{
				ClassProperty:      "v2",
				DXCCEntityProperty: "dl",
			},
			expected: []ScoringRule{
				{
					Property: DXCCEntityProperty,
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, MyValue: "v1"},
					},
					Value: 1,
				},
				{
					PropertyConstraints: []PropertyConstraint{
						{Name: ClassProperty, TheirValue: "v2"},
					},
					Value: 2,
				},
			},
		},
		{
			desc: "only my special prefix included (1)",
			rules: []ScoringRule{
				{
					MyCountry: []DXCCEntity{"k", "ve"},
					MyPrefix:  []string{"kh6", "kl7", "cy9", "cy0"},
					Value:     3,
				},
				{
					MyCountry: []DXCCEntity{"not", "k", "ve"},
					Value:     3,
				},
			},
			myCountry: "k",
			myPrefix:  "kh6",
			expected: []ScoringRule{
				{
					MyCountry: []DXCCEntity{"k", "ve"},
					MyPrefix:  []string{"kh6", "kl7", "cy9", "cy0"},
					Value:     3,
				},
			},
		},
		{
			desc: "only my special prefix included (2)",
			rules: []ScoringRule{
				{
					MyCountry: []DXCCEntity{"k", "ve"},
					MyPrefix:  []string{"kh6", "kl7", "cy9", "cy0"},
					Value:     3,
				},
				{
					MyCountry: []DXCCEntity{"not", "k", "ve"},
					Value:     3,
				},
			},
			myCountry: "k",
			myPrefix:  "w6",
			expected:  []ScoringRule{},
		},
		{
			desc: "only my special prefix excluded (1)",
			rules: []ScoringRule{
				{
					MyCountry: []DXCCEntity{"k", "ve"},
					MyPrefix:  []string{"not", "kh6", "kl7", "cy9", "cy0"},
					Value:     3,
				},
				{
					MyCountry: []DXCCEntity{"not", "k", "ve"},
					Value:     3,
				},
			},
			myCountry: "k",
			myPrefix:  "kh6",
			expected:  []ScoringRule{},
		},
		{
			desc: "only my special prefix excluded (2)",
			rules: []ScoringRule{
				{
					MyCountry: []DXCCEntity{"k", "ve"},
					MyPrefix:  []string{"not", "kh6", "kl7", "cy9", "cy0"},
					Value:     3,
				},
				{
					MyCountry: []DXCCEntity{"not", "k", "ve"},
					Value:     3,
				},
			},
			myCountry: "k",
			myPrefix:  "w",
			expected: []ScoringRule{
				{
					MyCountry: []DXCCEntity{"k", "ve"},
					MyPrefix:  []string{"not", "kh6", "kl7", "cy9", "cy0"},
					Value:     3,
				},
			},
		},
		{
			desc: "only their special prefix included (1)",
			rules: []ScoringRule{
				{
					TheirCountry: []DXCCEntity{"k", "ve"},
					TheirPrefix:  []string{"kh6", "kl7", "cy9", "cy0"},
					Value:        3,
				},
				{
					TheirCountry: []DXCCEntity{"not", "k", "ve"},
					Value:        3,
				},
			},
			theirCountry: "k",
			theirPrefix:  "kh6",
			expected: []ScoringRule{
				{
					TheirCountry: []DXCCEntity{"k", "ve"},
					TheirPrefix:  []string{"kh6", "kl7", "cy9", "cy0"},
					Value:        3,
				},
			},
		},
		{
			desc: "only their special prefix included (2)",
			rules: []ScoringRule{
				{
					TheirCountry: []DXCCEntity{"k", "ve"},
					TheirPrefix:  []string{"kh6", "kl7", "cy9", "cy0"},
					Value:        3,
				},
				{
					TheirCountry: []DXCCEntity{"not", "k", "ve"},
					Value:        3,
				},
			},
			theirCountry: "k",
			theirPrefix:  "w6",
			expected:     []ScoringRule{},
		},
		{
			desc: "only their special prefix excluded (1)",
			rules: []ScoringRule{
				{
					TheirCountry: []DXCCEntity{"k", "ve"},
					TheirPrefix:  []string{"not", "kh6", "kl7", "cy9", "cy0"},
					Value:        3,
				},
				{
					TheirCountry: []DXCCEntity{"not", "k", "ve"},
					Value:        3,
				},
			},
			theirCountry: "k",
			theirPrefix:  "kh6",
			expected:     []ScoringRule{},
		},
		{
			desc: "only their special prefix excluded (2)",
			rules: []ScoringRule{
				{
					TheirCountry: []DXCCEntity{"k", "ve"},
					TheirPrefix:  []string{"not", "kh6", "kl7", "cy9", "cy0"},
					Value:        3,
				},
				{
					TheirCountry: []DXCCEntity{"not", "k", "ve"},
					Value:        3,
				},
			},
			theirCountry: "k",
			theirPrefix:  "w6",
			expected: []ScoringRule{
				{
					TheirCountry: []DXCCEntity{"k", "ve"},
					TheirPrefix:  []string{"not", "kh6", "kl7", "cy9", "cy0"},
					Value:        3,
				},
			},
		},
		{
			desc: "count their_call if the hq property has a value",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{
							Name:               "hq",
							TheirValueNotEmpty: true,
						},
					},
					Value: 1,
				},
			},
			theirExchange: QSOExchange{
				"hq": "HQ",
			},
			expected: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{
							Name:               "hq",
							TheirValueNotEmpty: true,
						},
					},
					Value: 1,
				},
			},
		},
		{
			desc: "do not count their_call if the hq property is empty",
			rules: []ScoringRule{
				{
					PropertyConstraints: []PropertyConstraint{
						{
							Name:               "hq",
							TheirValueNotEmpty: true,
						},
					},
					Value: 1,
				},
			},
			theirExchange: QSOExchange{
				"rst":       "599",
				"continent": "EU",
			},
			expected: []ScoringRule{},
		},
	}

	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			getMyProperty := func(property Property) string {
				return tc.myExchange[property]
			}
			getTheirProperty := func(property Property) string {
				return tc.theirExchange[property]
			}
			counter := Counter{}

			actual := counter.filterScoringRules(tc.rules, tc.selection, tc.myContinent, tc.myCountry, tc.myPrefix, tc.theirContinent, tc.theirCountry, tc.theirPrefix, tc.band, tc.timestamp, tc.qtcKind, getMyProperty, getTheirProperty)

			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestFilterExchangeFields(t *testing.T) {
	tt := []struct {
		desc           string
		definitions    []ExchangeDefinition
		myContinent    Continent
		myCountry      DXCCEntity
		theirContinent Continent
		theirCountry   DXCCEntity
		expected       []ExchangeField
	}{
		{
			desc: "single definition, no constraints",
			definitions: []ExchangeDefinition{
				{Fields: []ExchangeField{{RSTProperty}, {SerialNumberProperty}}},
			},
			expected: []ExchangeField{{RSTProperty}, {SerialNumberProperty}},
		},
		{
			desc: "one country-specific, one general, get specific",
			definitions: []ExchangeDefinition{
				{TheirCountry: []DXCCEntity{"f"}, Fields: []ExchangeField{{RSTProperty}, {SerialNumberProperty}}},
				{Fields: []ExchangeField{{RSTProperty}, {CQZoneProperty}}},
			},
			theirCountry: "f",
			expected:     []ExchangeField{{RSTProperty}, {SerialNumberProperty}},
		},
		{
			desc: "one country-specific, one general, get general",
			definitions: []ExchangeDefinition{
				{TheirCountry: []DXCCEntity{"f"}, Fields: []ExchangeField{{RSTProperty}, {SerialNumberProperty}}},
				{Fields: []ExchangeField{{RSTProperty}, {CQZoneProperty}}},
			},
			theirCountry: "dl",
			expected:     []ExchangeField{{RSTProperty}, {CQZoneProperty}},
		},
	}
	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			counter := Counter{}

			actual := counter.filterExchangeFields(tc.definitions, tc.myContinent, tc.myCountry, tc.theirContinent, tc.theirCountry, "")

			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestCounter_Add_Points_Once(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules:    []ScoringRule{{Value: 1}},
			QSOBandRule: Once,
			MultiRules:  []ScoringRule{{Property: GenericTextProperty, Value: 2}},
		},
	}
	setup := Setup{}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), TheirExchange: QSOExchange{GenericTextProperty: "1"}},
		{TheirCall: callsign.MustParse("DL2ABC"), TheirExchange: QSOExchange{GenericTextProperty: "2"}},
		{TheirCall: callsign.MustParse("DL1ABC"), TheirExchange: QSOExchange{GenericTextProperty: "3"}},
	}
	expectedScores := []QSOScore{
		{Points: 1, Multis: 2, Duplicate: false, MultisPerProperty: map[Property]int{GenericTextProperty: 2}, MultiValues: map[Property]string{GenericTextProperty: "1"}, MultiBandAndMode: map[Property]BandAndMode{GenericTextProperty: {}}},
		{Points: 1, Multis: 2, Duplicate: false, MultisPerProperty: map[Property]int{GenericTextProperty: 2}, MultiValues: map[Property]string{GenericTextProperty: "2"}, MultiBandAndMode: map[Property]BandAndMode{GenericTextProperty: {}}},
		{Points: 1, Multis: 2, Duplicate: true, MultisPerProperty: map[Property]int{GenericTextProperty: 2}, MultiValues: map[Property]string{GenericTextProperty: "3"}, MultiBandAndMode: map[Property]BandAndMode{GenericTextProperty: {}}},
	}
	expectedTotalScore := BandScore{QSOs: 3, Points: 2, Multis: 4, MultisPerProperty: map[Property]int{GenericTextProperty: 4}}

	counter := NewCounter(definition, setup, nil)

	for i, qso := range qsos {
		actualScore := counter.Add(qso)
		assert.Equal(t, expectedScores[i], actualScore, i)
	}
	actualTotalScore := counter.TotalScore()
	assert.Equal(t, expectedTotalScore, actualTotalScore, "total score")
	assert.Equal(t, expectedTotalScore.Points*expectedTotalScore.Multis, counter.Total(actualTotalScore))
}

func TestCounter_Add_Points_OncePerBand(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules:    []ScoringRule{{Value: 1}},
			QSOBandRule: OncePerBand,
		},
	}
	setup := Setup{}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band40m},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m},
	}
	expectedScores := []QSOScore{
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: true, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: true, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
	}
	expectedTotalScore := BandScore{QSOs: 6, Points: 4}

	counter := NewCounter(definition, setup, nil)

	for i, qso := range qsos {
		actualScore := counter.Add(qso)
		assert.Equal(t, expectedScores[i], actualScore)
	}
	actualTotalScore := counter.TotalScore()
	assert.Equal(t, expectedTotalScore, actualTotalScore)
}

func TestCounter_Add_Points_OncePerBandAndMode(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules:    []ScoringRule{{Value: 1}},
			QSOBandRule: OncePerBandAndMode,
		},
	}
	setup := Setup{}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, Mode: ModeCW},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m, Mode: ModeCW},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, Mode: ModeCW},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, Mode: ModeSSB},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m, Mode: ModeSSB},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, Mode: ModeSSB},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, Mode: ModeCW},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band40m, Mode: ModeCW},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, Mode: ModeCW},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, Mode: ModeSSB},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band40m, Mode: ModeSSB},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, Mode: ModeSSB},
	}
	expectedScores := []QSOScore{
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: true, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: true, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: true, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: false, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Points: 1, Duplicate: true, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
	}
	expectedTotalScore := BandScore{QSOs: 12, Points: 8}

	counter := NewCounter(definition, setup, nil)

	for i, qso := range qsos {
		actualScore := counter.Add(qso)
		assert.Equal(t, expectedScores[i], actualScore)
	}
	actualTotalScore := counter.TotalScore()
	assert.Equal(t, expectedTotalScore, actualTotalScore)
}

func TestCounter_Add_Multis_Once(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			MultiRules: []ScoringRule{{Property: "cq_zone", BandRule: Once, Value: 1}},
		},
	}
	setup := Setup{}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), TheirExchange: QSOExchange{"cq_zone": "14"}},
		{TheirCall: callsign.MustParse("AB1C"), TheirExchange: QSOExchange{"cq_zone": "5"}},
		{TheirCall: callsign.MustParse("DL2ABC"), TheirExchange: QSOExchange{"cq_zone": "14"}},
	}
	expectedScores := []QSOScore{
		{Multis: 1, MultisPerProperty: map[Property]int{"cq_zone": 1}, MultiValues: map[Property]string{"cq_zone": "14"}, MultiBandAndMode: map[Property]BandAndMode{"cq_zone": {BandAll, ModeALL}}},
		{Multis: 1, MultisPerProperty: map[Property]int{"cq_zone": 1}, MultiValues: map[Property]string{"cq_zone": "5"}, MultiBandAndMode: map[Property]BandAndMode{"cq_zone": {BandAll, ModeALL}}},
		{Multis: 0, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
	}
	expectedTotalScore := BandScore{QSOs: 3, Multis: 2, MultisPerProperty: map[Property]int{"cq_zone": 2}}

	counter := NewCounter(definition, setup, nil)

	for i, qso := range qsos {
		actualScore := counter.Add(qso)
		assert.Equal(t, expectedScores[i], actualScore, "%d", i)
	}
	actualTotalScore := counter.TotalScore()
	assert.Equal(t, expectedTotalScore, actualTotalScore)
}

func TestCounter_Add_Multis_OncePerBand(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSOBandRule: OncePerBand,
			MultiRules:  []ScoringRule{{Property: "cq_zone", BandRule: OncePerBand, Value: 1}},
		},
	}
	setup := Setup{}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, TheirExchange: QSOExchange{"cq_zone": "14"}},
		{TheirCall: callsign.MustParse("AB1C"), Band: Band80m, TheirExchange: QSOExchange{"cq_zone": "5"}},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m, TheirExchange: QSOExchange{"cq_zone": "14"}},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, TheirExchange: QSOExchange{"cq_zone": "14"}},
		{TheirCall: callsign.MustParse("AB1C"), Band: Band40m, TheirExchange: QSOExchange{"cq_zone": "5"}},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band40m, TheirExchange: QSOExchange{"cq_zone": "14"}},
	}
	expectedScores := []QSOScore{
		{Multis: 1, MultisPerProperty: map[Property]int{"cq_zone": 1}, MultiValues: map[Property]string{"cq_zone": "14"}, MultiBandAndMode: map[Property]BandAndMode{"cq_zone": {Band80m, ModeALL}}},
		{Multis: 1, MultisPerProperty: map[Property]int{"cq_zone": 1}, MultiValues: map[Property]string{"cq_zone": "5"}, MultiBandAndMode: map[Property]BandAndMode{"cq_zone": {Band80m, ModeALL}}},
		{Multis: 0, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
		{Multis: 1, MultisPerProperty: map[Property]int{"cq_zone": 1}, MultiValues: map[Property]string{"cq_zone": "14"}, MultiBandAndMode: map[Property]BandAndMode{"cq_zone": {Band40m, ModeALL}}},
		{Multis: 1, MultisPerProperty: map[Property]int{"cq_zone": 1}, MultiValues: map[Property]string{"cq_zone": "5"}, MultiBandAndMode: map[Property]BandAndMode{"cq_zone": {Band40m, ModeALL}}},
		{Multis: 0, MultisPerProperty: map[Property]int{}, MultiValues: map[Property]string{}, MultiBandAndMode: map[Property]BandAndMode{}},
	}
	expectedTotalScore := BandScore{QSOs: 6, Multis: 4, MultisPerProperty: map[Property]int{"cq_zone": 4}}

	counter := NewCounter(definition, setup, nil)

	for i, qso := range qsos {
		actualScore := counter.Add(qso)
		assert.Equal(t, expectedScores[i], actualScore, "%d", i)
	}
	actualTotalScore := counter.TotalScore()
	assert.Equal(t, expectedTotalScore, actualTotalScore)
}

func TestCounter_BandsPerMulti(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSOBandRule: OncePerBand,
			MultiRules:  []ScoringRule{{Property: CQZoneProperty, BandRule: OncePerBand, Value: 1}},
		},
	}
	setup := Setup{}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, TheirExchange: QSOExchange{"cq_zone": "14"}},
		{TheirCall: callsign.MustParse("AB1C"), Band: Band80m, TheirExchange: QSOExchange{"cq_zone": "5"}},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m, TheirExchange: QSOExchange{"cq_zone": "14"}},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, TheirExchange: QSOExchange{"cq_zone": "14"}},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band40m, TheirExchange: QSOExchange{"cq_zone": "14"}},
	}

	counter := NewCounter(definition, setup, nil)
	for _, qso := range qsos {
		counter.Add(qso)
	}

	bandsPerZone8 := counter.BandsPerMulti(CQZoneProperty, "8")
	assert.ElementsMatch(t, []ContestBand{}, bandsPerZone8)
	bandsPerZone5 := counter.BandsPerMulti(CQZoneProperty, "5")
	assert.ElementsMatch(t, []ContestBand{Band80m}, bandsPerZone5)
	bandsPerZone14 := counter.BandsPerMulti(CQZoneProperty, "14")
	assert.ElementsMatch(t, []ContestBand{Band80m, Band40m}, bandsPerZone14)
}

func TestCounter_Total_MultiplyPerBand(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules:       []ScoringRule{{Value: 1}},
			QSOBandRule:    OncePerBand,
			MultiRules:     []ScoringRule{{Property: GenericTextProperty, BandRule: OncePerBand, Value: 1}},
			MultiOperation: MultiplyMultisPerBand,
		},
	}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "1"}},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "2"}},
		{TheirCall: callsign.MustParse("DL3ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "1"}},
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, TheirExchange: QSOExchange{GenericTextProperty: "1"}},
	}

	counter := NewCounter(definition, Setup{}, nil)
	for _, qso := range qsos {
		counter.Add(qso)
	}

	assert.Equal(t, BandScore{QSOs: 3, Points: 3, Multis: 2, MultisPerProperty: map[Property]int{GenericTextProperty: 2}}, counter.BandScore(Band80m), "80m")
	assert.Equal(t, BandScore{QSOs: 1, Points: 1, Multis: 1, MultisPerProperty: map[Property]int{GenericTextProperty: 1}}, counter.BandScore(Band40m), "40m")
	assert.Equal(t, BandScore{QSOs: 4, Points: 4, Multis: 3, MultisPerProperty: map[Property]int{GenericTextProperty: 3}}, counter.TotalScore(), "total score")
	assert.Equal(t, 3*2+1*1, counter.Total(counter.TotalScore()), "total")
}

func TestCounter_Add_Multis_Count(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules:       []ScoringRule{{Value: 1}},
			QSOBandRule:    OncePerBand,
			MultiRules:     []ScoringRule{{Property: GenericTextProperty, BandRule: OncePerBand, Count: 3, Value: 20}},
			MultiOperation: AddMultis,
		},
	}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "A"}},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "A"}},
		{TheirCall: callsign.MustParse("DL3ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "A"}},
		{TheirCall: callsign.MustParse("DL4ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "A"}},
		{TheirCall: callsign.MustParse("DL5ABC"), Band: Band40m, TheirExchange: QSOExchange{GenericTextProperty: "A"}},
	}
	expectedMultis := []int{20, 20, 20, 0, 20}

	counter := NewCounter(definition, Setup{}, nil)
	for i, qso := range qsos {
		assert.Equal(t, expectedMultis[i], counter.Add(qso).Multis, "QSO %d", i+1)
	}

	assert.Equal(t, BandScore{QSOs: 5, Points: 5, Multis: 80, MultisPerProperty: map[Property]int{GenericTextProperty: 80}}, counter.TotalScore(), "total score")
	assert.Equal(t, 85, counter.Total(counter.TotalScore()), "total")
}

func TestCounter_Add_Points_Bonus(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules:      []ScoringRule{{Value: 6}},
			QSOBonusRules: []ScoringRule{{Time: &TimeWindow{From: "23:00", To: "04:59"}, Value: 2}},
			QSOBandRule:   OncePerBand,
		},
	}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band80m, Timestamp: time.Date(2026, time.December, 20, 22, 0, 0, 0, time.UTC)},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band80m, Timestamp: time.Date(2026, time.December, 20, 23, 30, 0, 0, time.UTC)},
		{TheirCall: callsign.MustParse("DL3ABC"), Band: Band80m, Timestamp: time.Date(2026, time.December, 21, 2, 0, 0, 0, time.UTC)},
		{TheirCall: callsign.MustParse("DL4ABC"), Band: Band80m, Timestamp: time.Date(2026, time.December, 21, 6, 0, 0, 0, time.UTC)},
	}
	expectedPoints := []int{6, 8, 8, 6}

	counter := NewCounter(definition, Setup{}, nil)
	for i, qso := range qsos {
		assert.Equal(t, expectedPoints[i], counter.Add(qso).Points, "QSO %d", i+1)
	}

	assert.Equal(t, BandScore{QSOs: 4, Points: 28}, counter.TotalScore(), "total score")
}

func TestCounter_Add_Points_BonusFactor(t *testing.T) {
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			QSORules: []ScoringRule{{Value: 4}},
			QSOBonusRules: []ScoringRule{
				{Time: &TimeWindow{From: "01:00", To: "04:59"}, Factor: 2},
				{Bands: []ContestBand{Band80m}, Value: 1},
			},
			QSOBandRule: OncePerBand,
		},
	}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("DL1ABC"), Band: Band40m, Timestamp: time.Date(2026, time.April, 25, 13, 0, 0, 0, time.UTC)},
		{TheirCall: callsign.MustParse("DL2ABC"), Band: Band40m, Timestamp: time.Date(2026, time.April, 26, 2, 0, 0, 0, time.UTC)},
		{TheirCall: callsign.MustParse("DL3ABC"), Band: Band80m, Timestamp: time.Date(2026, time.April, 25, 13, 0, 0, 0, time.UTC)},
		{TheirCall: callsign.MustParse("DL4ABC"), Band: Band80m, Timestamp: time.Date(2026, time.April, 26, 2, 0, 0, 0, time.UTC)},
	}
	// the additive bonus is applied before the factor
	expectedPoints := []int{4, 8, 5, 10}

	counter := NewCounter(definition, Setup{}, nil)
	for i, qso := range qsos {
		assert.Equal(t, expectedPoints[i], counter.Add(qso).Points, "QSO %d", i+1)
	}

	assert.Equal(t, BandScore{QSOs: 4, Points: 27}, counter.TotalScore(), "total score")
}

func TestMatchesStation(t *testing.T) {
	tt := []struct {
		desc          string
		rule          ScoringRule
		myContinent   Continent
		myCountry     DXCCEntity
		myPrefix      string
		expectedScore int
		expectedMatch bool
	}{
		{desc: "a rule without constraints matches", rule: ScoringRule{}, myCountry: "dl", expectedMatch: true},
		{desc: "my country matching the specified country", rule: ScoringRule{MyCountry: []DXCCEntity{"dl"}}, myCountry: "dl", expectedScore: 1, expectedMatch: true},
		{desc: "my country not matching the specified country", rule: ScoringRule{MyCountry: []DXCCEntity{"dl"}}, myCountry: "oe"},
		{desc: "my country matching the excluded country", rule: ScoringRule{MyCountry: []DXCCEntity{NotCountry, "dl"}}, myCountry: "dl"},
		{desc: "my country not matching the excluded country", rule: ScoringRule{MyCountry: []DXCCEntity{NotCountry, "dl"}}, myCountry: "oe", expectedScore: 1, expectedMatch: true},
		{desc: "an unknown country restricts nothing", rule: ScoringRule{MyCountry: []DXCCEntity{"dl"}}, expectedMatch: true},
		{desc: "my continent matching the specified continent", rule: ScoringRule{MyContinent: []Continent{"eu"}}, myContinent: "eu", expectedScore: 1, expectedMatch: true},
		{desc: "my continent matching the excluded continent", rule: ScoringRule{MyContinent: []Continent{NotContinent, "eu"}}, myContinent: "eu"},
		{desc: "my prefix matching the specified prefix", rule: ScoringRule{MyPrefix: []string{"dl1"}}, myPrefix: "dl1", expectedScore: 1, expectedMatch: true},
		{desc: "my prefix matching the excluded prefix", rule: ScoringRule{MyPrefix: []string{NotPrefix, "dl1"}}, myPrefix: "dl1"},
		{
			desc:          "every matching constraint counts",
			rule:          ScoringRule{MyContinent: []Continent{"eu"}, MyCountry: []DXCCEntity{"dl"}, MyPrefix: []string{"dl1"}},
			myContinent:   "eu",
			myCountry:     "dl",
			myPrefix:      "dl1",
			expectedScore: 3,
			expectedMatch: true,
		},
	}
	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			actualScore, actualMatch := matchesStation(tc.rule, tc.myContinent, tc.myCountry, tc.myPrefix)

			assert.Equal(t, tc.expectedMatch, actualMatch, "match")
			assert.Equal(t, tc.expectedScore, actualScore, "score")
		})
	}
}

func TestDefinition_MultiProperties(t *testing.T) {
	// WAG counts the entities for a german station and the districts for all other stations
	wag := Definition{Scoring: Scoring{MultiRules: []ScoringRule{
		{Property: DXCCEntityProperty, MyCountry: []DXCCEntity{"dl"}},
		{Property: "wag_district", MyCountry: []DXCCEntity{NotCountry, "dl"}},
	}}}
	// CQ WW counts zones and entities for every station
	cqww := Definition{Scoring: Scoring{MultiRules: []ScoringRule{
		{Property: CQZoneProperty},
		{Property: DXCCEntityProperty},
	}}}
	perBand := Definition{Scoring: Scoring{MultiRules: []ScoringRule{
		{Property: DXCCEntityProperty, Bands: []ContestBand{Band80m}},
		{Property: DXCCEntityProperty, Bands: []ContestBand{Band40m}},
	}}}

	tt := []struct {
		desc       string
		definition Definition
		setup      Setup
		expected   []Property
	}{
		{desc: "the own country counts the entities", definition: wag, setup: Setup{MyCountry: "dl"}, expected: []Property{DXCCEntityProperty}},
		{desc: "another country counts the districts", definition: wag, setup: Setup{MyCountry: "oe"}, expected: []Property{"wag_district"}},
		{desc: "an unknown country counts both", definition: wag, setup: Setup{}, expected: []Property{DXCCEntityProperty, "wag_district"}},
		{desc: "rules without a constraint count for every station", definition: cqww, setup: Setup{MyCountry: "dl"}, expected: []Property{CQZoneProperty, DXCCEntityProperty}},
		{desc: "one property in several rules gives one entry", definition: perBand, setup: Setup{}, expected: []Property{DXCCEntityProperty}},
		{desc: "a definition without multi rules", definition: Definition{}, setup: Setup{}, expected: []Property{}},
	}
	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			actual := tc.definition.MultiProperties(tc.setup)

			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestCounter_Add_MultisPerProperty(t *testing.T) {
	// one property is worth 5 multiplier points, the other 1, like the districts and the
	// entities in the Portugal Day Contest
	definition := Definition{
		Exchange: []ExchangeDefinition{{Fields: []ExchangeField{}}},
		Scoring: Scoring{
			MultiRules: []ScoringRule{
				{Property: GenericTextProperty, BandRule: Once, Value: 5},
				{Property: CQZoneProperty, BandRule: Once, Value: 1},
			},
		},
	}
	qsos := []QSO{
		{TheirCall: callsign.MustParse("CT1ABC"), Band: Band80m, TheirExchange: QSOExchange{GenericTextProperty: "LI", CQZoneProperty: "14"}},
		{TheirCall: callsign.MustParse("CT2ABC"), Band: Band40m, TheirExchange: QSOExchange{GenericTextProperty: "PO", CQZoneProperty: "14"}},
	}
	counter := NewCounter(definition, Setup{}, nil)

	firstScore := counter.Add(qsos[0])
	secondScore := counter.Add(qsos[1])

	assert.Equal(t, map[Property]int{GenericTextProperty: 5, CQZoneProperty: 1}, firstScore.MultisPerProperty, "the first QSO brings both multis")
	assert.Equal(t, map[Property]int{GenericTextProperty: 5}, secondScore.MultisPerProperty, "the zone was counted already")

	totalScore := counter.TotalScore()
	assert.Equal(t, map[Property]int{GenericTextProperty: 10, CQZoneProperty: 1}, totalScore.MultisPerProperty, "total")
	assert.Equal(t, map[Property]int{GenericTextProperty: 5, CQZoneProperty: 1}, counter.BandScore(Band80m).MultisPerProperty, "80m")
	assert.Equal(t, map[Property]int{GenericTextProperty: 5}, counter.BandScore(Band40m).MultisPerProperty, "40m")

	sum := 0
	for _, multis := range totalScore.MultisPerProperty {
		sum += multis
	}
	assert.Equal(t, totalScore.Multis, sum, "the properties sum up to the multis")
}
