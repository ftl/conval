package conval

import (
	"crypto/sha1"
	"fmt"
	"io"
	"log"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ftl/hamradio/callsign"
	"github.com/ftl/hamradio/locator"
	"github.com/ftl/hamradio/scp"
	"github.com/ftl/localcopy"
	"gopkg.in/yaml.v3"
)

// A ContestIdentifier aka. Cabrillo name is a unique identifier for a contest.
// See https://www.contestcalendar.com/cabnames.php
type ContestIdentifier string

// A Definition of a contest.
type Definition struct {
	Name                string                `yaml:"name"`
	Identifier          ContestIdentifier     `yaml:"identifier"`
	OfficialRules       string                `yaml:"official_rules"`
	ARRLCountryList     bool                  `yaml:"arrl_country_list"`
	UploadURL           string                `yaml:"upload_url"`
	UploadFormat        string                `yaml:"upload_format"`
	Duration            time.Duration         `yaml:"duration,omitempty"`
	DurationConstraints []ConstrainedDuration `yaml:"duration-constraints,omitempty"`
	Breaks              []ConstrainedDuration `yaml:"breaks,omitempty"`
	Categories          []Category            `yaml:"categories,omitempty"`
	Overlays            []Overlay             `yaml:"overlays,omitempty"`
	Modes               []Mode                `yaml:"modes,omitempty"`
	Bands               []ContestBand         `yaml:"bands,omitempty"`
	BandChangeRules     []BandChangeRule      `yaml:"band_change_rules,omitempty"`
	Properties          []PropertyDefinition  `yaml:"properties,omitempty"`
	Exchange            []ExchangeDefinition  `yaml:"exchange"`
	Scoring             Scoring               `yaml:"scoring"`
	Examples            []Example             `yaml:"examples,omitempty"`
}

func (d Definition) exchangeFieldCount() int {
	fieldCount := 0
	for _, definition := range d.Exchange {
		fieldCount = max(fieldCount, len(definition.Fields))
	}
	return fieldCount
}

// ExchangeFieldLengths returns one display hint in characters per column of
// ExchangeFields. The largest hint across exchanges wins. Zero means unspecified.
func (d Definition) ExchangeFieldLengths() []int {
	lengths := make([]int, d.exchangeFieldCount())
	for _, exchange := range d.Exchange {
		for i := range min(len(exchange.Fields), len(exchange.FieldLengths)) {
			lengths[i] = max(lengths[i], exchange.FieldLengths[i])
		}
	}
	return lengths
}

func (d Definition) ExchangeFields() []ExchangeField {
	fieldCount := d.exchangeFieldCount()
	result := make([]ExchangeField, fieldCount)
	usedProperties := make([]map[Property]bool, fieldCount)
	appendProperty := func(field ExchangeField, usedProperties map[Property]bool, property Property) (ExchangeField, map[Property]bool) {
		if usedProperties[property] {
			return field, usedProperties
		}
		usedProperties[property] = true
		field = append(field, property)
		return field, usedProperties
	}
	for _, definition := range d.Exchange {
		for i := range result {
			if usedProperties[i] == nil {
				usedProperties[i] = make(map[Property]bool)
			}
			if i >= len(definition.Fields) {
				result[i], usedProperties[i] = appendProperty(result[i], usedProperties[i], EmptyProperty)
				continue
			}

			field := definition.Fields[i]
			for _, property := range field {
				result[i], usedProperties[i] = appendProperty(result[i], usedProperties[i], property)
			}
		}
	}
	return result
}

func (d Definition) MyPropertyGetter(property Property) (PropertyGetter, bool) {
	getter, ok := myPropertyGetters[property]
	return getter, ok
}

func (d Definition) MyQTCPropertyGetter(property Property) (QTCPropertyGetter, bool) {
	getter, ok := myQTCPropertyGetters[property]
	return getter, ok
}

func (d Definition) PropertyGetter(property Property) (PropertyGetter, bool) {
	definition, ok := d.propertyDefinition(property)
	if ok {
		return definition, true
	}
	getter, ok := commonPropertyGetters[property]
	return getter, ok
}

func (d Definition) QTCPropertyGetter(property Property) (QTCPropertyGetter, bool) {
	definition, ok := d.propertyDefinition(property)
	if ok {
		return definition, true
	}
	getter, ok := commonQTCPropertyGetters[property]
	return getter, ok
}

func (d Definition) PropertyValidator(property Property) (PropertyValidator, bool) {
	definition, ok := d.propertyDefinition(property)
	if ok {
		return definition, true
	}
	validator, ok := commonPropertyValidators[property]
	return validator, ok
}

func (d Definition) propertyDefinition(property Property) (*PropertyDefinition, bool) {
	for i, definition := range d.Properties {
		if definition.Name == property {
			// use the address of the slice element to avoid copying
			return &d.Properties[i], true
		}
	}
	return nil, false
}

func (d Definition) HasQTCs() bool {
	return d.Scoring.HasQTCs()
}

type ConstrainedDuration struct {
	Constraint `yaml:",inline"`
	Duration   time.Duration          `yaml:"duration"`
	Mode       DurationConstraintMode `yaml:"constraint_mode,omitempty"`
}

type DurationConstraintMode string

const (
	// TotalTime counts from the timestamp of the first QSO until the timestamp of the last QSO without considering breaks.
	TotalTime DurationConstraintMode = "total_time"
	// OperationTime counts from the timestamp of the first QSO until the timestamp of the last QSO, breaks in between are subtracted.
	OperationTime DurationConstraintMode = "operation_time"
)

type BandChangeRule struct {
	Constraint          `yaml:",inline"`
	GracePeriod         time.Duration `yaml:"grace_period"`
	MultiplierException bool          `yaml:"multiplier_exception"`

	// see https://euhf.s5cc.eu/rules/euhfc_rules_latest.pdf, chapter 9 for more details
	ChangesPerHour     int  `yaml:"changes_per_hour"`
	IncludeModeChanges bool `yaml:"include_mode_changes"`
}

type Category struct {
	Name      string        `yaml:"name"`
	Operator  OperatorMode  `yaml:"operator_mode,omitempty"`
	TX        TXMode        `yaml:"tx,omitempty"`
	Power     PowerMode     `yaml:"power,omitempty"`
	BandCount BandCount     `yaml:"band_count"`
	Bands     []ContestBand `yaml:"bands,omitempty"`
	Modes     []Mode        `yaml:"modes,omitempty"`
	Assisted  bool          `yaml:"assisted,omitempty"`
	Overlay   Overlay       `yaml:"overlay,omitempty"`
	ScoreMode ScoreMode     `yaml:"score_mode,omitempty"`
	Duration  time.Duration `yaml:"duration,omitempty"`
}

type ScoreMode string

const (
	// StrictScore allows only the number of bands defined in the category (single, <any number>, all). If more bands were worked, the claimed score is zero.
	StrictScore ScoreMode = "strict"
	// BestScore counts only the best n bands, according to the number of bands defined in the category (single, <any number>, all).
	BestScore ScoreMode = "best"
)

type PropertyDefinition struct {
	Name       Property `yaml:"name"`
	Label      string   `yaml:"label,omitempty"`
	Values     []string `yaml:"values,omitempty"`
	Expression string   `yaml:"expression,omitempty"`
	Source     Property `yaml:"source,omitempty"`
	MemberOf   string   `yaml:"member_of,omitempty"`

	definition   *Definition
	re           *regexp.Regexp
	membersDB    *scp.Database
	membersCache map[string]string
}

func (d *PropertyDefinition) GetLabel() string {
	if d.Label != "" {
		return d.Label
	}
	return string(d.Name)
}

func (d *PropertyDefinition) ValidateProperty(value string, _ PrefixDatabase, _ CallsignParser) error {
	switch {
	case d.Expression != "":
		return d.validatePropertyExpression(value)
	case len(d.Values) > 0:
		return d.validatePropertyValue(value)
	case d.MemberOf != "":
		// MemberOf does not make use of the value, but of QSO.TheirCall; it does not matter if this is a valid callsign
		return nil
	default:
		return fmt.Errorf("%s is not defined properly", d.GetLabel())
	}
}

func (d *PropertyDefinition) validatePropertyExpression(value string) error {
	if d.re == nil {
		re, err := regexp.Compile(d.Expression)
		if err != nil {
			return err
		}
		d.re = re
	}

	sanitize := func(s string) string {
		return strings.ToUpper(strings.TrimSpace(s))
	}
	sanitizedValue := sanitize(value)

	match := d.re.FindString(sanitizedValue)
	if len(match) == 0 || len(match) != len(sanitizedValue) {
		return fmt.Errorf("%s is not a valid %s", value, d.GetLabel())
	}
	return nil
}

func (d *PropertyDefinition) validatePropertyValue(value string) error {
	sanitize := func(s string) string {
		return strings.ToLower(strings.TrimSpace(s))
	}
	sanitizedValue := sanitize(value)

	for _, v := range d.Values {
		if sanitizedValue == sanitize(v) {
			return nil
		}
	}

	return fmt.Errorf("%s is not a valid %s", value, d.GetLabel())
}

func (d *PropertyDefinition) GetProperty(qso QSO, setup Setup, prefixes PrefixDatabase) string {
	switch {
	case d.Source != "":
		return d.getPropertyFromSource(qso, setup, prefixes)
	case d.MemberOf != "":
		return d.getMemberOfProperty(qso, setup, prefixes)
	default:
		return qso.TheirExchange[d.Name]
	}
}

func (d *PropertyDefinition) getPropertyFromSource(qso QSO, setup Setup, prefixes PrefixDatabase) string {
	getter, getterOK := d.definition.PropertyGetter(d.Source)
	if !getterOK {
		return ""
	}

	sourceValue := getter.GetProperty(qso, setup, prefixes)

	sanitize := func(s string) string {
		return strings.ToUpper(strings.TrimSpace(s))
	}
	sourceValue = sanitize(sourceValue)
	if len(sourceValue) == 0 {
		return ""
	}

	if d.re == nil {
		re, err := regexp.Compile(d.Expression)
		if err != nil {
			return ""
		}
		d.re = re
	}

	matches := d.re.FindStringSubmatch(sourceValue)
	if len(matches) != 2 {
		return ""
	}

	return sanitize(matches[1])
}

func (d *PropertyDefinition) getMemberOfProperty(qso QSO, _ Setup, _ PrefixDatabase) string {
	result := "false"
	if d.membersDB == nil {
		return result
	}

	theirCall := qso.TheirCall.String()
	if fromCache, ok := d.membersCache[theirCall]; ok {
		return fromCache
	}

	defer func() {
		d.membersCache[theirCall] = result
	}()

	matches, err := d.membersDB.FindStrings(theirCall)
	if err != nil {
		return result
	}

	if slices.Contains(matches, theirCall) {
		result = "true"
	}
	return result
}

func (d *PropertyDefinition) GetQTCProperty(qtc QTC, setup Setup, prefixes PrefixDatabase) string {
	switch {
	case d.Source != "":
		return d.getQTCPropertyFromSource(qtc, setup, prefixes)
	case d.MemberOf != "":
		return d.getQTCMemberOfProperty(qtc, setup, prefixes)
	default:
		return ""
	}
}

func (d *PropertyDefinition) getQTCPropertyFromSource(qtc QTC, setup Setup, prefixes PrefixDatabase) string {
	getter, getterOK := d.definition.QTCPropertyGetter(d.Source)
	if !getterOK {
		return ""
	}

	sourceValue := getter.GetQTCProperty(qtc, setup, prefixes)

	sanitize := func(s string) string {
		return strings.ToUpper(strings.TrimSpace(s))
	}
	sourceValue = sanitize(sourceValue)
	if len(sourceValue) == 0 {
		return ""
	}

	if d.re == nil {
		re, err := regexp.Compile(d.Expression)
		if err != nil {
			return ""
		}
		d.re = re
	}

	matches := d.re.FindStringSubmatch(sourceValue)
	if len(matches) != 2 {
		return ""
	}

	return sanitize(matches[1])
}

func (d *PropertyDefinition) getQTCMemberOfProperty(qtc QTC, _ Setup, _ PrefixDatabase) string {
	result := "false"
	if d.membersDB == nil {
		return result
	}

	theirCall := qtc.TheirCall.String()
	if fromCache, ok := d.membersCache[theirCall]; ok {
		return fromCache
	}

	defer func() {
		d.membersCache[theirCall] = result
	}()

	matches, err := d.membersDB.FindStrings(theirCall)
	if err != nil {
		return result
	}

	if slices.Contains(matches, theirCall) {
		result = "true"
	}
	return result
}

type ExchangeDefinition struct {
	MyContinent           []Continent     `yaml:"my_continent,omitempty"`
	MyCountry             []DXCCEntity    `yaml:"my_country,omitempty"`
	TheirContinent        []Continent     `yaml:"their_continent,omitempty"`
	TheirCountry          []DXCCEntity    `yaml:"their_country,omitempty"`
	TheirWorkingCondition []string        `yaml:"their_working_condition,omitempty"`
	AdditionalWeight      int             `yaml:"additional_weight,omitempty"`
	Fields                []ExchangeField `yaml:"fields,omitempty"`
	FieldLengths          []int           `yaml:"field_lengths,omitempty"` // Optional input widths in characters, in Fields order.
}

type ExchangeField []Property

func (f ExchangeField) Strings() []string {
	result := make([]string, len(f))
	for i, p := range f {
		result[i] = string(p)
	}
	return result
}

func (f ExchangeField) Contains(property Property) bool {
	return slices.Contains(f, property)
}

type Scoring struct {
	QSORules       []ScoringRule  `yaml:"qsos,omitempty"`
	QSOBonusRules  []ScoringRule  `yaml:"qso_bonuses,omitempty"`
	QSOBandRule    BandRule       `yaml:"qso_band_rule,omitempty"`
	QTCRules       []ScoringRule  `yaml:"qtcs,omitempty"`
	MultiRules     []ScoringRule  `yaml:"multis,omitempty"`
	MultiOperation MultiOperation `yaml:"multi_operation,omitempty"`
}

func (s Scoring) HasQTCs() bool {
	return len(s.QTCRules) > 0
}

type ScoringRule struct {
	MyContinent           []Continent          `yaml:"my_continent,omitempty"`
	MyCountry             []DXCCEntity         `yaml:"my_country,omitempty"`
	MyPrefix              []string             `yaml:"my_prefix,omitempty"`
	MyWorkingCondition    []string             `yaml:"my_working_condition,omitempty"`
	TheirContinent        []Continent          `yaml:"their_continent,omitempty"`
	TheirCountry          []DXCCEntity         `yaml:"their_country,omitempty"`
	TheirPrefix           []string             `yaml:"their_prefix,omitempty"`
	TheirWorkingCondition []string             `yaml:"their_working_condition,omitempty"`
	Bands                 []ContestBand        `yaml:"bands,omitempty"`
	Property              Property             `yaml:"property,omitempty"` // only useful for multis
	Except                []string             `yaml:"except,omitempty"`   // only useful for multis
	PropertyConstraints   []PropertyConstraint `yaml:"property_constraints,omitempty"`
	BandRule              BandRule             `yaml:"band_rule,omitempty"`
	Time                  *TimeWindow          `yaml:"time,omitempty"`
	Count                 int                  `yaml:"count,omitempty"`  // only useful for multis: how often the same value counts, defaults to 1
	Factor                int                  `yaml:"factor,omitempty"` // only useful for QSO bonuses: multiplies the points of the QSO instead of adding to them
	AdditionalWeight      int                  `yaml:"additional_weight,omitempty"`
	Value                 int                  `yaml:"value,omitempty"`
	ValueOfProperty       Property             `yaml:"value_of_property,omitempty"`
	QTCKind               QTCKind              `yaml:"kind,omitempty"` // only useful for QTCs
}

type TimeWindow struct {
	From string `yaml:"from"` // HH:MM in UTC, inclusive
	To   string `yaml:"to"`   // HH:MM in UTC, inclusive
}

func (w TimeWindow) Matches(timestamp time.Time) bool {
	if timestamp.IsZero() {
		return false
	}
	from, fromOK := parseMinuteOfDay(w.From)
	to, toOK := parseMinuteOfDay(w.To)
	if !fromOK || !toOK {
		return false
	}

	utc := timestamp.UTC()
	minuteOfDay := utc.Hour()*60 + utc.Minute()
	if from <= to {
		return minuteOfDay >= from && minuteOfDay <= to
	}
	// the window spans midnight
	return minuteOfDay >= from || minuteOfDay <= to
}

var timeOfDayExpression = regexp.MustCompile(`^([0-9]{1,2}):([0-9]{2})$`)

func parseMinuteOfDay(value string) (int, bool) {
	matches := timeOfDayExpression.FindStringSubmatch(strings.TrimSpace(value))
	if matches == nil {
		return 0, false
	}
	hours, err := strconv.Atoi(matches[1])
	if err != nil || hours > 23 {
		return 0, false
	}
	minutes, err := strconv.Atoi(matches[2])
	if err != nil || minutes > 59 {
		return 0, false
	}
	return hours*60 + minutes, true
}

func (r ScoringRule) countPerValue() int {
	if r.Count < 1 {
		return 1
	}
	return r.Count
}

type MultiOperation string

const (
	DefaultMultiOperation MultiOperation = ""
	MultiplyMultis        MultiOperation = "multiply"
	AddMultis             MultiOperation = "add"
	MultiplyMultisPerBand MultiOperation = "multiply_per_band"
)

type PropertyConstraint struct {
	Name               Property `yaml:"name"`
	Min                string   `yaml:"min,omitempty"`
	Max                string   `yaml:"max,omitempty"`
	MyValue            string   `yaml:"my_value,omitempty"`
	MyValueEmpty       bool     `yaml:"my_value_empty,omitempty"`
	MyValueNotEmpty    bool     `yaml:"my_value_not_empty,omitempty"`
	TheirValue         string   `yaml:"their_value,omitempty"`
	TheirValueEmpty    bool     `yaml:"their_value_empty,omitempty"`
	TheirValueNotEmpty bool     `yaml:"their_value_not_empty,omitempty"`
	SameValue          bool     `yaml:"same,omitempty"`
	OtherValue         bool     `yaml:"other,omitempty"`
}

func (c PropertyConstraint) Matches(myValue string, theirValue string) bool {
	myValue = sanitizePropertyValue(myValue)
	theirValue = sanitizePropertyValue(theirValue)
	result := true
	if c.Min != "" || c.Max != "" {
		result = result && c.matchesMinMax(theirValue)
	}
	if c.MyValue != "" {
		result = result && myValue == c.MyValue
	}
	if c.MyValueEmpty {
		result = result && (myValue == "")
	} else if c.MyValueNotEmpty {
		result = result && (myValue != "")
	}
	if c.TheirValue != "" {
		result = result && (theirValue == c.TheirValue)
	}
	if c.TheirValueEmpty {
		result = result && (theirValue == "")
	} else if c.TheirValueNotEmpty {
		result = result && (theirValue != "")
	}
	if c.SameValue {
		result = result && myValue == theirValue
	} else if c.OtherValue {
		result = result && myValue != theirValue
	}
	return result
}

func (c PropertyConstraint) matchesMinMax(value string) bool {
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return false
	}
	if c.Min != "" && c.Max != "" {
		min, err := strconv.Atoi(c.Min)
		if err != nil {
			return false
		}
		max, err := strconv.Atoi(c.Max)
		if err != nil {
			return false
		}
		if intValue < min || intValue > max {
			return false
		}
	} else if c.Min != "" {
		min, err := strconv.Atoi(c.Min)
		if err != nil {
			return false
		}
		if intValue < min {
			return false
		}
	} else if c.Max != "" {
		max, err := strconv.Atoi(c.Max)
		if err != nil {
			return false
		}
		if intValue > max {
			return false
		}
	}
	return true
}

func sanitizePropertyValue(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

type Example struct {
	Setup SetupExample `yaml:"setup"`
	QSOs  []QSOExample `yaml:"qsos"`
	QTCs  []QTCExample `yaml:"qtcs,omitempty"`
	Score ScoreExample `yaml:"score"`
}

type SetupExample struct {
	MyCall      string     `yaml:"my_call,omitempty"`
	MyContinent Continent  `yaml:"my_continent,omitempty"`
	MyCountry   DXCCEntity `yaml:"my_country,omitempty"`

	GridLocator string   `yaml:"grid_locator,omitempty"`
	Operators   []string `yaml:"operators,omitempty"`

	OperatorMode OperatorMode  `yaml:"operator_mode,omitempty"`
	Overlay      Overlay       `yaml:"overlay,omitempty"`
	Power        PowerMode     `yaml:"power,omitempty"`
	Bands        []ContestBand `yaml:"bands,omitempty"`
	Modes        []Mode        `yaml:"modes,omitempty"`

	MyExchange QSOExchange `yaml:"my_exchange,omitempty"`
}

func (s SetupExample) ToSetup(parser CallsignParser) Setup {
	myCall, err := parser.Parse(s.MyCall)
	if err != nil {
		myCall = callsign.Callsign{}
	}
	gridLocator, err := locator.Parse(s.GridLocator)
	if err != nil {
		gridLocator = locator.Locator{}
	}
	operators := make([]callsign.Callsign, 0, len(s.Operators))
	for _, operator := range s.Operators {
		operatorCall, err := parser.Parse(operator)
		if err == nil {
			operators = append(operators, operatorCall)
		}
	}

	return Setup{
		MyCall:       myCall,
		MyContinent:  s.MyContinent,
		MyCountry:    s.MyCountry,
		GridLocator:  gridLocator,
		Operators:    operators,
		OperatorMode: s.OperatorMode,
		Overlay:      s.Overlay,
		Power:        s.Power,
		Bands:        s.Bands,
		Modes:        s.Modes,
		MyExchange:   s.MyExchange,
	}
}

type QSOExample struct {
	TheirCall      string     `yaml:"their_call,omitempty"`
	TheirContinent Continent  `yaml:"their_continent,omitempty"`
	TheirCountry   DXCCEntity `yaml:"their_country,omitempty"`

	Timestamp time.Time   `yaml:"time,omitempty"`
	Band      ContestBand `yaml:"band,omitempty"`
	Mode      Mode        `yaml:"mode,omitempty"`

	TheirExchange []string `yaml:"their_exchange,omitempty"`

	Score QSOScore `yaml:",inline"`
}

func (q QSOExample) ToQSO(fields []ExchangeField, myExchange QSOExchange, prefixes PrefixDatabase, parser CallsignParser, propertyValidators PropertyValidators) QSO {
	return QSO{
		TheirCall:      mustParseCallsign(parser, q.TheirCall),
		TheirContinent: q.TheirContinent,
		TheirCountry:   q.TheirCountry,
		Timestamp:      q.Timestamp,
		Band:           q.Band,
		Mode:           q.Mode,
		MyExchange:     myExchange,
		TheirExchange:  ParseExchange(fields, q.TheirExchange, prefixes, parser, propertyValidators),
	}
}

type QTCExample struct {
	Kind           string     `yaml:"kind,omitempty"`
	TheirCall      string     `yaml:"their_call,omitempty"`
	TheirContinent Continent  `yaml:"their_continent,omitempty"`
	TheirCountry   DXCCEntity `yaml:"their_country,omitempty"`

	Header string      `yaml:"header,omitempty"`
	Band   ContestBand `yaml:"band,omitempty"`
	Mode   Mode        `yaml:"mode,omitempty"`
	Count  int         `yaml:"count,omitempty"`

	Score QTCScore `yaml:",inline"`
}

func (q QTCExample) ToQTC(parser CallsignParser) QTC {
	return QTC{
		Kind:           QTCKind(q.Kind),
		TheirCall:      mustParseCallsign(parser, q.TheirCall),
		TheirContinent: q.TheirContinent,
		TheirCountry:   q.TheirCountry,
		Header:         q.Header,
		Band:           q.Band,
		Mode:           q.Mode,
		Count:          q.Count,
	}
}

type ScoreExample struct {
	QSOs   int `yaml:"qsos,omitempty"`
	QTCs   int `yaml:"qtcs,omitempty"`
	Points int `yaml:"points,omitempty"`
	Multis int `yaml:"multis,omitempty"`
	Total  int `yaml:"total,omitempty"`
}

func LoadDefinitionFromFile(filename string) (*Definition, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return LoadDefinitionYAML(file)
}

func LoadDefinitionYAML(r io.Reader) (*Definition, error) {
	decoder := yaml.NewDecoder(r)

	var result Definition
	err := decoder.Decode(&result)
	if err != nil {
		return nil, err
	}

	return initDefinition(&result), nil
}

func initDefinition(d *Definition) *Definition {
	for i, pd := range d.Properties {
		pd.definition = d

		if pd.MemberOf != "" {
			db, err := loadMembersDB(pd.MemberOf)
			if err != nil {
				log.Printf("failed to load members list from %s: %v", pd.MemberOf, err)
				pd.membersDB = scp.NewDatabase()
			} else {
				pd.membersDB = db
			}
			pd.membersCache = make(map[string]string)
		}

		d.Properties[i] = pd
	}
	return d
}

func loadMembersDB(url string) (*scp.Database, error) {
	filename, err := localMembersFilename(url)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate the local filename for %s: %w", url, err)
	}
	_, err = localcopy.Update(url, filename, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to update members database from %s: %w", url, err)
	}
	database, err := localcopy.LoadLocal(filename, func(r io.Reader) (any, error) {
		return scp.ReadCallHistory(r)
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load members database from %s: %w", url, err)
	}

	return database.(*scp.Database), nil
}

func localMembersFilename(url string) (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}
	path := filepath.Join(usr.HomeDir, ".cache", "conval")

	hash := sha1.New()
	_, err = hash.Write([]byte(url))
	if err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%x.txt", hash.Sum(nil))

	return filepath.Join(path, filename), nil
}

func SaveDefinitionYAML(w io.Writer, definition *Definition, withExamples bool) error {
	if definition == nil {
		return nil
	}

	encoder := yaml.NewEncoder(w)

	if withExamples {
		return encoder.Encode(definition)
	}

	definitionWithoutExamples := *definition
	definitionWithoutExamples.Examples = nil
	return encoder.Encode(definitionWithoutExamples)
}

func LoadSetupFromFile(filename string, parser CallsignParser) (*Setup, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return LoadSetupYAML(file, parser)
}

func LoadSetupYAML(r io.Reader, parser CallsignParser) (*Setup, error) {
	decoder := yaml.NewDecoder(r)

	var setup SetupExample
	err := decoder.Decode(&setup)
	if err != nil {
		return nil, err
	}

	result := setup.ToSetup(parser)
	return &result, nil
}
