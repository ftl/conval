package conval

import (
	"bytes"
	"testing"
	"time"

	"github.com/ftl/hamradio/callsign"
	"github.com/ftl/hamradio/scp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefinition_ExchangeFields(t *testing.T) {
	tt := []struct {
		desc     string
		exchange []ExchangeDefinition
		expected []ExchangeField
	}{
		{
			desc: "one definition",
			exchange: []ExchangeDefinition{
				{
					Fields: []ExchangeField{
						{RSTProperty},
						{SerialNumberProperty},
					},
				},
			},
			expected: []ExchangeField{
				{RSTProperty},
				{SerialNumberProperty},
			},
		},
		{
			desc: "two definitions, common RST field",
			exchange: []ExchangeDefinition{
				{
					Fields: []ExchangeField{
						{RSTProperty},
						{SerialNumberProperty},
					},
				},
				{
					Fields: []ExchangeField{
						{RSTProperty},
						{NoMemberProperty, "wag_dok"},
					},
				},
			},
			expected: []ExchangeField{
				{RSTProperty},
				{SerialNumberProperty, NoMemberProperty, "wag_dok"},
			},
		},
		{
			desc: "two definitions, different field count",
			exchange: []ExchangeDefinition{
				{
					Fields: []ExchangeField{
						{RSTProperty},
						{SerialNumberProperty},
					},
				},
				{
					Fields: []ExchangeField{
						{RSTProperty},
						{NameProperty},
						{StateProvinceProperty},
					},
				},
			},
			expected: []ExchangeField{
				{RSTProperty},
				{SerialNumberProperty, NameProperty},
				{EmptyProperty, StateProvinceProperty},
			},
		},
	}
	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			definition := Definition{
				Exchange: tc.exchange,
			}
			actual := definition.ExchangeFields()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestFieldLengthsRoundTrip(t *testing.T) {
	const input = `exchange:
- fields: [[rst], [serial]]
  field_lengths: [3, 2]`
	definition, err := LoadDefinitionYAML(bytes.NewBufferString(input))
	require.NoError(t, err)

	var buffer bytes.Buffer
	require.NoError(t, SaveDefinitionYAML(&buffer, definition, false))
	require.Contains(t, buffer.String(), "field_lengths:")
	reloaded, err := LoadDefinitionYAML(&buffer)
	require.NoError(t, err)
	assert.Equal(t, definition.Exchange, reloaded.Exchange)

	// The length is a display hint, not a limit on valid exchange values.
	values := ParseExchange(reloaded.ExchangeFields(), []string{"599", "1234"}, nil, nil, reloaded)
	assert.Equal(t, "1234", values[SerialNumberProperty])
}

func TestDefinition_ExchangeFieldLengths(t *testing.T) {
	definition := Definition{Exchange: []ExchangeDefinition{
		{Fields: []ExchangeField{{RSTProperty}, {SerialNumberProperty}}, FieldLengths: []int{3, 4, 99}},
		{Fields: []ExchangeField{{RSTProperty}, {NameProperty}, {StateProvinceProperty}}, FieldLengths: []int{2, 12}},
	}}
	assert.Equal(t, []int{3, 12, 0}, definition.ExchangeFieldLengths())

	// Existing definitions need no hints and keep their original YAML shape.
	legacy := Definition{Exchange: []ExchangeDefinition{{Fields: []ExchangeField{{RSTProperty}}}}}
	assert.Equal(t, []int{0}, legacy.ExchangeFieldLengths())
	var buffer bytes.Buffer
	require.NoError(t, SaveDefinitionYAML(&buffer, &legacy, false))
	assert.NotContains(t, buffer.String(), "field_lengths:")
}

func TestLoadYAML(t *testing.T) {
	tt := []struct {
		desc     string
		yaml     string
		expected Definition
	}{
		{
			desc: "valid name, identifier, official rules",
			yaml: `name: Test Contest
identifier: TEST-CONTEST-VALID
official_rules: https://github.com/ftl/conval/testdata`,
			expected: Definition{
				Name:          "Test Contest",
				Identifier:    "TEST-CONTEST-VALID",
				OfficialRules: "https://github.com/ftl/conval/testdata",
			},
		},
		{
			desc: "constrained and unconstrained duration",
			yaml: `name: Test Contest
duration: 48h
duration-constraints:
- duration: 24h
  operator_mode: single`,
			expected: Definition{
				Name:     "Test Contest",
				Duration: 48 * time.Hour,
				DurationConstraints: []ConstrainedDuration{
					{OperatorMode: SingleOperator, Duration: 24 * time.Hour},
				},
			},
		},
		{
			desc: "constrained break",
			yaml: `name: Test Contest
breaks:
- operator_mode: single
  overlay: classic
  duration: 1h`,
			expected: Definition{
				Name: "Test Contest",
				Breaks: []ConstrainedDuration{
					{OperatorMode: SingleOperator, Overlay: ClassicOverlay, Duration: 1 * time.Hour},
				},
			},
		},
		{
			desc: "single mode, dual mode, all mode categories",
			yaml: `name: Test Contest
categories:
- name: Single Mode
  modes: [cw]
- name: Dual Mode
  modes: [cw, rtty]
- name: All Mode
  modes: [all]`,
			expected: Definition{
				Name: "Test Contest",
				Categories: []Category{
					{Name: "Single Mode", Modes: []Mode{"cw"}},
					{Name: "Dual Mode", Modes: []Mode{"cw", "rtty"}},
					{Name: "All Mode", Modes: []Mode{"all"}},
				},
			},
		},
		{
			desc: "known and unknown overlays",
			yaml: `name: Test Contest
overlays:
- tb_wires
- something_special`,
			expected: Definition{
				Name:     "Test Contest",
				Overlays: []Overlay{"tb_wires", "something_special"},
			},
		},
		{
			desc: "modes and bands",
			yaml: `name: Test Contest
modes:
- cw
- ssb
bands:
- 80m
- 40m
- 20m`,
			expected: Definition{
				Name:  "Test Contest",
				Modes: []Mode{"cw", "ssb"},
				Bands: []ContestBand{"80m", "40m", "20m"},
			},
		},
		{
			desc: "multiple band change rules",
			yaml: `name: Test Contest
band_change_rules:
- operator_mode: single
  overlay: classic
  grace_period: 10m
  multiplier_exception: false
- grace_period: 10m
  multiplier_exception: true`,
			expected: Definition{
				Name: "Test Contest",
				BandChangeRules: []BandChangeRule{
					{OperatorMode: SingleOperator, Overlay: ClassicOverlay, GracePeriod: 10 * time.Minute},
					{GracePeriod: 10 * time.Minute, MultiplierException: true},
				},
			},
		},
		{
			desc: "three exchange field, one with two alternatives",
			yaml: `name: Test Contest
exchange:
- fields:
  - [rst]
  - [serial]
  - [member_number, nm]`,
			expected: Definition{
				Name: "Test Contest",
				Exchange: []ExchangeDefinition{
					{
						Fields: []ExchangeField{
							{RSTProperty},
							{SerialNumberProperty},
							{MemberNumberProperty, NoMemberProperty},
						},
					},
				},
			},
		},
		{
			desc: "scoring rules",
			yaml: `name: Test Contest
scoring:
  qsos:
  - their_continent: [other]
    bands:
    - 10m
    - 15m
    - 20m
    value: 3
  - their_continent: [other]
    bands:
    - 40m
    - 80m
    - 160m
    value: 6
  - value: 1
  qtcs:
  - kind: received
    value: 1
  - kind: sent
    value: 2
  qso_band_rule: once_per_band
  multis:
  - property: dxcc_entity
    my_continent: [eu]
    band_rule: once_per_band
    value: 1
  - property: dxcc_entity
    my_continent: [af, an, as, na, oc, sa]
    band_rule: once_per_band
    value: 2`,
			expected: Definition{
				Name: "Test Contest",
				Scoring: Scoring{
					QSORules: []ScoringRule{
						{TheirContinent: []Continent{OtherContinent}, Bands: []ContestBand{Band10m, Band15m, Band20m}, Value: 3},
						{TheirContinent: []Continent{OtherContinent}, Bands: []ContestBand{Band40m, Band80m, Band160m}, Value: 6},
						{Value: 1},
					},
					QTCRules: []ScoringRule{
						{QTCKind: ReceivedQTC, Value: 1},
						{QTCKind: SentQTC, Value: 2},
					},
					QSOBandRule: OncePerBand,
					MultiRules: []ScoringRule{
						{Property: DXCCEntityProperty, MyContinent: []Continent{Europa}, BandRule: OncePerBand, Value: 1},
						{Property: DXCCEntityProperty, MyContinent: []Continent{Africa, Antarctica, Asia, NorthAmerica, Oceania, SouthAmerica}, BandRule: OncePerBand, Value: 2},
					},
				},
			},
		},
	}

	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			buffer := bytes.NewBufferString(tc.yaml)
			actual, err := LoadDefinitionYAML(buffer)
			assert.NoError(t, err)

			assert.Equal(t, tc.expected, *actual)
		})
	}
}

func TestSaveLoadYAMLRoundtrip(t *testing.T) {
	names, err := IncludedDefinitionNames()
	require.NoError(t, err)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			definition, err := IncludedDefinition(name)
			require.NoError(t, err)

			buffer := bytes.NewBuffer([]byte{})
			err = SaveDefinitionYAML(buffer, definition, true)
			assert.NoError(t, err, "save")

			loadedDefinition, err := LoadDefinitionYAML(buffer)
			assert.NoError(t, err, "load")

			assert.Equal(t, *definition, *loadedDefinition)
		})
	}
}

func TestSaveYAMLWithoutExamples(t *testing.T) {
	names, err := IncludedDefinitionNames()
	require.NoError(t, err)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			definition, err := IncludedDefinition(name)
			require.NoError(t, err)

			definitionWithoutExamples := *definition
			definitionWithoutExamples.Examples = nil
			for i := range definitionWithoutExamples.Properties {
				definitionWithoutExamples.Properties[i].definition = nil
				definitionWithoutExamples.Properties[i].re = nil
			}

			buffer := bytes.NewBuffer([]byte{})
			err = SaveDefinitionYAML(buffer, definition, false)
			require.NoError(t, err, "save")

			loadedDefinition, err := LoadDefinitionYAML(buffer)
			require.NoError(t, err, "load")
			for i := range loadedDefinition.Properties {
				loadedDefinition.Properties[i].definition = nil
				loadedDefinition.Properties[i].re = nil
			}

			assert.Equal(t, definitionWithoutExamples, *loadedDefinition)
		})
	}
}

func TestPropertyConstraint_Matches(t *testing.T) {
	tt := []struct {
		desc       string
		myValue    string
		theirValue string
		constraint PropertyConstraint
		expected   bool
	}{
		{
			desc:       "not empty, true",
			theirValue: "123",
			constraint: PropertyConstraint{
				TheirValueNotEmpty: true,
			},
			expected: true,
		},
		{
			desc:       "not empty, false",
			theirValue: "",
			constraint: PropertyConstraint{
				TheirValueNotEmpty: true,
			},
			expected: false,
		},
		{
			desc:       "same value, same true",
			myValue:    "123",
			theirValue: "123",
			constraint: PropertyConstraint{
				SameValue: true,
			},
			expected: true,
		},
		{
			desc:       "other value, same true",
			myValue:    "123",
			theirValue: "321",
			constraint: PropertyConstraint{
				SameValue: true,
			},
			expected: false,
		},
		{
			desc:       "same value, other true",
			myValue:    "123",
			theirValue: "123",
			constraint: PropertyConstraint{
				OtherValue: true,
			},
			expected: false,
		},
		{
			desc:       "other value, other true",
			myValue:    "123",
			theirValue: "321",
			constraint: PropertyConstraint{
				OtherValue: true,
			},
			expected: true,
		},
	}
	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			actual := tc.constraint.Matches(tc.myValue, tc.theirValue)

			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestPropertyDefinition_Validate(t *testing.T) {
	tt := []struct {
		desc   string
		yaml   string
		values []string
		valid  []bool
	}{
		{
			desc: "simple value list",
			yaml: `name: Test Contest
properties:
- name: pty
  values: [A, B, C]`,
			values: []string{"A", "a", "D"},
			valid:  []bool{true, true, false},
		},
		{
			desc: "regular expression",
			yaml: `name: Test Contest
properties:
- name: pty
  expression: "\\d*[A-Z][A-Z0-9]+"`,
			values: []string{"B36", "b36", "70DARC", "1A"},
			valid:  []bool{true, true, true, false},
		},
		{
			desc: "regular expression over value list",
			yaml: `name: Test Contest
properties:
- name: pty
  values: [1A, B, C]
  expression: "\\d*[A-Z][A-Z0-9]+"`,
			values: []string{"B36", "b36", "70DARC", "1A", "B", "C"},
			valid:  []bool{true, true, true, false, false, false},
		},
	}
	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			buffer := bytes.NewBufferString(tc.yaml)
			definition, err := LoadDefinitionYAML(buffer)
			assert.NoError(t, err)

			validator, ok := definition.PropertyValidator("pty")
			assert.True(t, ok)
			assert.NotNil(t, validator)

			for i, value := range tc.values {
				err := validator.ValidateProperty(value, nil, nil)
				if tc.valid[i] {
					assert.NoError(t, err, i)
				} else {
					assert.Error(t, err, i)
				}
			}
		})
	}
}

func TestPropertyDefinition_Get(t *testing.T) {
	tt := []struct {
		desc      string
		yaml      string
		theirCall string
		exchange  []string
		expected  []string
	}{
		{
			desc: "simple value list",
			yaml: `name: Test Contest
properties:
- name: pty
  values: [A, B, C]
exchange:
- fields:
  - [pty]`,
			exchange: []string{"A", "a", "D"},
			expected: []string{"A", "A", ""},
		},
		{
			desc: "regular expression",
			yaml: `name: Test Contest
properties:
- name: pty
  expression: "\\d*[A-Z][A-Z0-9]+"
exchange:
- fields:
  - [pty]`,
			exchange: []string{"B36", "b36", "70DARC", "1A"},
			expected: []string{"B36", "B36", "70DARC", ""},
		},
		{
			desc: "regular expression over value list",
			yaml: `name: Test Contest
properties:
- name: pty
  values: [1A, B, C]
  expression: "\\d*[A-Z][A-Z0-9]+"
exchange:
- fields:
  - [pty]`,
			exchange: []string{"B36", "b36", "70DARC", "1A", "B", "C"},
			expected: []string{"B36", "B36", "70DARC", "", "", ""},
		},
		{
			desc: "derived property",
			yaml: `name: Test Contest
properties:
- name: src
  expression: "\\d*[A-Z][A-Z0-9]+"
- name: pty
  source: src
  expression: "\\d*([A-Z]).*"
exchange:
- fields:
  - [src]`,
			exchange: []string{"B36", "b36", "70DARC", "1A", "B", "C"},
			expected: []string{"B", "B", "D", "", "", ""},
		},
		{
			desc: "property derived from their call",
			yaml: `name: Test Contest
properties:
- name: pty
  source: their_call
  expression: ".*([A-Z0-9])"`,
			theirCall: "DL1ABC",
			exchange:  []string{""},
			expected:  []string{"C"},
		},
	}

	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			buffer := bytes.NewBufferString(tc.yaml)
			definition, err := LoadDefinitionYAML(buffer)
			assert.NoError(t, err)
			prefixes, err := NewPrefixDatabase(definition.ARRLCountryList)
			require.NoError(t, err)

			getter, ok := definition.PropertyGetter("pty")
			assert.True(t, ok)
			assert.NotNil(t, getter)

			for i, exchange := range tc.exchange {
				parsedExchange := ParseExchange(definition.ExchangeFields(), []string{exchange}, nil, prefixes, definition)
				qso := QSO{
					TheirExchange: parsedExchange,
				}
				if tc.theirCall != "" {
					qso.TheirCall = callsign.MustParse(tc.theirCall)
				}

				actual := getter.GetProperty(qso, Setup{}, prefixes)
				assert.Equal(t, tc.expected[i], actual, i)
			}
		})
	}
}

func TestPropertyDefinition_getMemberOfProperty(t *testing.T) {
	qso := QSO{
		TheirCall: callsign.MustParse("DL1ABC"),
	}

	pd := PropertyDefinition{
		MemberOf:     "test",
		membersDB:    scp.NewDatabase(),
		membersCache: make(map[string]string),
	}

	actual := pd.getMemberOfProperty(qso, Setup{}, nil)
	assert.Equal(t, "false", actual, "empty database")

	qso.TheirCall = callsign.MustParse("DL2ABC")
	pd.membersDB.Add("DL2ABC")
	actual = pd.getMemberOfProperty(qso, Setup{}, nil)
	assert.Equal(t, "true", actual, "from database")

	qso.TheirCall = callsign.MustParse("DL3ABC")
	pd.membersCache["DL3ABC"] = "from cache"
	actual = pd.getMemberOfProperty(qso, Setup{}, nil)
	assert.Equal(t, "from cache", actual, "from cache")
}

func TestTimeWindow_Matches(t *testing.T) {
	utc := func(hour int, minute int, second int) time.Time {
		return time.Date(2026, time.December, 20, hour, minute, second, 0, time.UTC)
	}
	tt := []struct {
		desc      string
		window    TimeWindow
		timestamp time.Time
		expected  bool
	}{
		{"inside", TimeWindow{From: "23:00", To: "04:59"}, utc(23, 30, 0), true},
		{"inside after midnight", TimeWindow{From: "23:00", To: "04:59"}, utc(2, 0, 0), true},
		{"at the beginning", TimeWindow{From: "23:00", To: "04:59"}, utc(23, 0, 0), true},
		{"at the end", TimeWindow{From: "23:00", To: "04:59"}, utc(4, 59, 59), true},
		{"before the beginning", TimeWindow{From: "23:00", To: "04:59"}, utc(22, 59, 59), false},
		{"after the end", TimeWindow{From: "23:00", To: "04:59"}, utc(5, 0, 0), false},
		{"outside", TimeWindow{From: "23:00", To: "04:59"}, utc(14, 0, 0), false},
		{"within one day", TimeWindow{From: "08:00", To: "12:00"}, utc(10, 0, 0), true},
		{"outside one day", TimeWindow{From: "08:00", To: "12:00"}, utc(23, 0, 0), false},
		{"other timezone", TimeWindow{From: "23:00", To: "04:59"}, utc(23, 30, 0).In(time.FixedZone("UTC+2", 2*60*60)), true},
		{"no timestamp", TimeWindow{From: "23:00", To: "04:59"}, time.Time{}, false},
		{"invalid window", TimeWindow{From: "cq", To: "test"}, utc(23, 30, 0), false},
	}
	for _, tc := range tt {
		t.Run(tc.desc, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.window.Matches(tc.timestamp))
		})
	}
}
