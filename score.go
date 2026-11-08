package conval

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ftl/hamradio/callsign"
)

type BandAndMode struct {
	Band ContestBand
	Mode Mode
}

type Counter struct {
	definition Definition
	setup      Setup
	prefixes   PrefixDatabase

	qsos                    []ScoredQSO
	qtcs                    []ScoredQTC
	callsignsPerBandAndMode map[BandAndMode]map[callsign.Callsign]bool
	multisPerBandAndMode    map[BandAndMode]map[Property]map[string]int
	scorePerBand            map[ContestBand]BandScore
}

type ScoredQSO struct {
	QSO
	QSOScore
}

type QSOScore struct {
	Points            int                      `yaml:"points" json:"points"`
	Multis            int                      `yaml:"multis" json:"multis"`
	MultisPerProperty map[Property]int         `yaml:"-" json:"-"`
	MultiValues       map[Property]string      `yaml:"-" json:"-"`
	MultiBandAndMode  map[Property]BandAndMode `yaml:"-" json:"-"`
	Duplicate         bool                     `yaml:"duplicate" json:"duplicate"`
}

func (s QSOScore) Equal(other QSOScore) bool {
	return s.Points == other.Points && s.Multis == other.Multis && s.Duplicate == other.Duplicate
}

type BandScore struct {
	QSOs              int              `yaml:"qsos" json:"qsos"`
	QTCs              int              `yaml:"qtcs" json:"qtcs"`
	Points            int              `yaml:"points" json:"points"`
	Multis            int              `yaml:"multis" json:"multis"`
	MultisPerProperty map[Property]int `yaml:"-" json:"-"`
}

func (s *BandScore) addMultisPerProperty(multisPerProperty map[Property]int) {
	if len(multisPerProperty) == 0 {
		return
	}
	// a band score must not share its map with another band score
	if s.MultisPerProperty == nil {
		s.MultisPerProperty = make(map[Property]int, len(multisPerProperty))
	}
	for property, multis := range multisPerProperty {
		s.MultisPerProperty[property] += multis
	}
}

func NewCounter(definition Definition, setup Setup, prefixes PrefixDatabase) *Counter {
	return &Counter{
		definition: definition,
		setup:      setup,
		prefixes:   prefixes,

		qsos:                    make([]ScoredQSO, 0, 10000),
		qtcs:                    make([]ScoredQTC, 0, 10000),
		callsignsPerBandAndMode: make(map[BandAndMode]map[callsign.Callsign]bool),
		multisPerBandAndMode:    make(map[BandAndMode]map[Property]map[string]int),
		scorePerBand:            make(map[ContestBand]BandScore),
	}
}

func (c *Counter) SetTrace(trace bool) {
	traceActive = trace
}

func (c Counter) UsedBands() []ContestBand {
	result := make([]ContestBand, 0, len(c.scorePerBand)-1)
	for band := range c.scorePerBand {
		if band == BandAll {
			continue
		}
		result = append(result, band)
	}
	return result
}

func (d Definition) MultiProperties(setup Setup) []Property {
	// the multiplier properties that a station with this setup can count, in contrast to
	// Counter.MultiProperties, which tells which properties were counted already
	result := make([]Property, 0, len(d.Scoring.MultiRules))
	found := make(map[Property]bool, len(d.Scoring.MultiRules))
	for _, rule := range d.Scoring.MultiRules {
		if rule.Property == "" || found[rule.Property] {
			continue
		}
		if _, matches := matchesStation(rule, setup.MyContinent, setup.MyCountry, setup.MyPrefix()); !matches {
			continue
		}
		found[rule.Property] = true
		result = append(result, rule.Property)
	}
	return result
}

func (c Counter) MultiProperties() []Property {
	properties := make(map[Property]bool)
	for _, multisPerProperty := range c.multisPerBandAndMode {
		for property := range multisPerProperty {
			properties[property] = true
		}
	}
	result := make([]Property, 0, len(properties))
	for property := range properties {
		result = append(result, property)
	}
	return result
}

func (c Counter) MultisPerBand(property Property, band ContestBand) []string {
	multis := make(map[string]bool)
	for bam, multisPerProperty := range c.multisPerBandAndMode {
		if bam.Band != band {
			continue
		}
		for multi := range multisPerProperty[property] {
			multis[multi] = true
		}
	}

	result := make([]string, 0, len(multis))
	for multi := range multis {
		result = append(result, multi)
	}
	sort.Strings(result)
	return result
}

func (c Counter) MultisPerProperty(property Property) []string {
	multis := make(map[string]bool)
	for _, multisPerProperty := range c.multisPerBandAndMode {
		for multi := range multisPerProperty[property] {
			multis[multi] = true
		}
	}

	result := make([]string, 0, len(multis))
	for multi := range multis {
		result = append(result, multi)
	}
	sort.Strings(result)
	return result
}

func (c Counter) BandsPerMulti(property Property, multi string) []ContestBand {
	bands := make(map[ContestBand]bool)
	for bam, multisPerProperty := range c.multisPerBandAndMode {
		multis := multisPerProperty[property]
		if multis[multi] > 0 {
			bands[bam.Band] = true
		}
	}
	result := make([]ContestBand, 0, len(bands))
	for band := range bands {
		result = append(result, band)
	}
	// TODO sort the bands
	return result
}

func (c Counter) BandScore(band ContestBand) BandScore {
	return c.scorePerBand[band]
}

func (c Counter) TotalScore() BandScore {
	return c.scorePerBand[BandAll]
}

func (c Counter) Total(score BandScore) int {
	points := score.Points
	if c.definition.HasQTCs() {
		points += score.QTCs
	}

	switch c.definition.Scoring.MultiOperation {
	case AddMultis:
		return points + score.Multis
	case MultiplyMultisPerBand:
		return c.totalPerBand()
	default:
		if score.Multis == 0 {
			return points
		}
		return points * score.Multis
	}
}

func (c Counter) totalPerBand() int {
	hasQTCs := c.definition.HasQTCs()
	result := 0
	for band, score := range c.scorePerBand {
		if band == BandAll {
			continue
		}
		points := score.Points
		if hasQTCs {
			points += score.QTCs
		}
		result += points * score.Multis
	}
	return result
}

func (c *Counter) EffectiveExchangeFields(theirCall callsign.Callsign) []ExchangeField {
	theirContinent, theirCountry, _, _, ok := c.prefixes.Find(theirCall.String())
	tracef("filtering exchange fields for %s on continent %s in country %s (found: %t)", theirCall, theirContinent, theirCountry, ok)
	if !ok {
		theirContinent = ""
		theirCountry = ""
	}
	return c.filterExchangeFields(c.definition.Exchange, c.setup.MyContinent, c.setup.MyCountry, theirContinent, theirCountry, theirCall.WorkingCondition)
}

func (c *Counter) Add(qso QSO) QSOScore {
	result := c.Probe(qso)
	c.qsos = append(c.qsos, ScoredQSO{QSO: qso, QSOScore: result})

	// apply the QSO band rule
	bandAndMode := effectiveBandAndMode(qso.Band, qso.Mode, c.definition.Scoring.QSOBandRule)

	// update the callsign registry
	var callsigns map[callsign.Callsign]bool
	var callsignsOK bool
	callsigns, callsignsOK = c.callsignsPerBandAndMode[bandAndMode]
	if !callsignsOK {
		callsigns = make(map[callsign.Callsign]bool)
	}
	callsigns[qso.TheirCall] = true
	c.callsignsPerBandAndMode[bandAndMode] = callsigns

	// update the multi registry
	for property, value := range result.MultiValues {
		bandAndMode := result.MultiBandAndMode[property]
		properties, propertiesOK := c.multisPerBandAndMode[bandAndMode]
		if !propertiesOK {
			properties = make(map[Property]map[string]int)
		}
		values, valuesOK := properties[property]
		if !valuesOK {
			values = make(map[string]int)
		}
		values[value] += 1
		properties[property] = values
		c.multisPerBandAndMode[bandAndMode] = properties
	}

	// update the scores
	totalScore := c.scorePerBand[BandAll]
	scorePerBand := c.scorePerBand[qso.Band]

	totalScore.QSOs += 1
	scorePerBand.QSOs += 1
	if !result.Duplicate {
		totalScore.Points += result.Points
		totalScore.Multis += result.Multis
		totalScore.addMultisPerProperty(result.MultisPerProperty)

		scorePerBand.Points += result.Points
		scorePerBand.Multis += result.Multis
		scorePerBand.addMultisPerProperty(result.MultisPerProperty)
	}

	c.scorePerBand[BandAll] = totalScore
	c.scorePerBand[qso.Band] = scorePerBand

	return result
}

func (c Counter) Probe(qso QSO) QSOScore {
	tracef("probing %+v", qso)

	result := QSOScore{
		MultisPerProperty: make(map[Property]int),
		MultiValues:       make(map[Property]string),
		MultiBandAndMode:  make(map[Property]BandAndMode),
	}

	getMyProperty := func(property Property) string {
		getter, getterOK := c.definition.MyPropertyGetter(property)
		if !getterOK {
			return qso.MyExchange[property]
		}
		return getter.GetProperty(qso, c.setup, c.prefixes)
	}

	getTheirProperty := func(property Property) string {
		getter, getterOK := c.definition.PropertyGetter(property)
		if !getterOK {
			tracef("no property getter for %s", property)
			return ""
		}
		return getter.GetProperty(qso, c.setup, c.prefixes)
	}

	// find the relevant QSO rules
	tracef("filtering %d QSO scoring rules", len(c.definition.Scoring.QSORules))
	qsoRules := c.filterScoringRules(c.definition.Scoring.QSORules, mostRelevantRule, c.setup.MyContinent, c.setup.MyCountry, c.setup.MyPrefix(), qso.TheirContinent, qso.TheirCountry, qso.TheirPrefix(), qso.Band, qso.Timestamp, "" /* qtcKind */, getMyProperty, getTheirProperty)
	tracef("found %d relevant QSO rules: %+v", len(qsoRules), qsoRules)
	if len(qsoRules) == 1 {
		result.Points = valueOfRule(qsoRules[0], getTheirProperty)
	} else if len(qsoRules) > 1 {
		value := valueOfRule(qsoRules[0], getTheirProperty)
		allEqual := true
		for _, rule := range qsoRules {
			if value != valueOfRule(rule, getTheirProperty) {
				allEqual = false
				break
			}
		}
		if allEqual {
			result.Points = value
		} else {
			tracef("inconsistent QSO rules for QSO with %s (%s, %s) at %v: %+v", qso.TheirCall, qso.TheirContinent, qso.TheirCountry, qso.Timestamp, qsoRules)
		}
	}

	// add the bonus points
	tracef("filtering %d QSO bonus rules", len(c.definition.Scoring.QSOBonusRules))
	bonusRules := c.filterScoringRules(c.definition.Scoring.QSOBonusRules, allMatchingRules, c.setup.MyContinent, c.setup.MyCountry, c.setup.MyPrefix(), qso.TheirContinent, qso.TheirCountry, qso.TheirPrefix(), qso.Band, qso.Timestamp, "" /* qtcKind */, getMyProperty, getTheirProperty)
	tracef("found %d relevant QSO bonus rules", len(bonusRules))
	bonus := 0
	factor := 1
	for _, rule := range bonusRules {
		if rule.Factor > 0 {
			factor *= rule.Factor
			continue
		}
		bonus += valueOfRule(rule, getTheirProperty)
	}
	result.Points = (result.Points + bonus) * factor

	// apply the QSO band rule
	bandAndMode := effectiveBandAndMode(qso.Band, qso.Mode, c.definition.Scoring.QSOBandRule)

	// check the callsign registry for duplicate
	var callsigns map[callsign.Callsign]bool
	var bandOK bool
	callsigns, bandOK = c.callsignsPerBandAndMode[bandAndMode]
	if bandOK {
		_, result.Duplicate = callsigns[qso.TheirCall]
	}

	// find the relevant multi rules
	tracef("filtering %d multi rules", len(c.definition.Scoring.MultiRules))
	multiRules := c.filterScoringRules(c.definition.Scoring.MultiRules, mostRelevantRulePerProperty, c.setup.MyContinent, c.setup.MyCountry, c.setup.MyPrefix(), qso.TheirContinent, qso.TheirCountry, qso.TheirPrefix(), qso.Band, qso.Timestamp, "" /* qtcKind */, getMyProperty, getTheirProperty)
	tracef("found %d relevant multi rules", len(multiRules))
	for i, rule := range multiRules {
		if rule.Property == "" {
			result.Multis += valueOfRule(rule, getTheirProperty)
			continue
		}

		// get the property value
		value := getTheirProperty(rule.Property)
		if value == "" {
			tracef("rule #%d: value is empty", i+1)
			continue
		}
		if contains(rule.Except, value) {
			tracef("rule #%d: value %s is excluded", i+1, value)
			continue
		}

		// apply the band rule
		bandAndMode := effectiveBandAndMode(qso.Band, qso.Mode, rule.BandRule)

		// check how often the value was already counted
		valueCount := 0
		properties, propertiesOK := c.multisPerBandAndMode[bandAndMode]
		if propertiesOK {
			tracef("rule #%d: multis for band and mode %v already exist: %v", i+1, bandAndMode, properties)
			values, propertyOK := properties[rule.Property]
			if propertyOK {
				valueCount = values[value]
			}
		}

		// count the multi if the value did not reach its count yet
		if valueCount < rule.countPerValue() {
			multis := valueOfRule(rule, getTheirProperty)
			result.Multis += multis
			result.MultisPerProperty[rule.Property] += multis
			result.MultiValues[rule.Property] = value
			result.MultiBandAndMode[rule.Property] = bandAndMode
		}
	}

	return result
}

func valueOfRule(rule ScoringRule, getProperty propertyProvider) int {
	if rule.ValueOfProperty == "" {
		return rule.Value
	}

	tracef("parsing int value of property %s", rule.ValueOfProperty)
	value, err := strconv.Atoi(getProperty(rule.ValueOfProperty))
	if err != nil {
		tracef("cannot parse property %s as int value: %v", rule.ValueOfProperty, err)
		return 0
	}
	return value
}

func effectiveBandAndMode(band ContestBand, mode Mode, rule BandRule) BandAndMode {
	switch rule {
	case Once:
		return BandAndMode{BandAll, ModeALL}
	case OncePerBand:
		return BandAndMode{band, ModeALL}
	case OncePerBandAndMode:
		return BandAndMode{band, mode}
	default:
		return BandAndMode{}
	}
}

type propertyProvider func(property Property) string

type ruleSelection int

const (
	mostRelevantRulePerProperty ruleSelection = iota
	mostRelevantRule
	allMatchingRules
)

func matchesStation(rule ScoringRule, myContinent Continent, myCountry DXCCEntity, myPrefix string) (int, bool) {
	result := 0

	if myContinent != "" && len(rule.MyContinent) > 0 {
		if len(rule.MyContinent) > 1 && rule.MyContinent[0] == NotContinent {
			if contains(rule.MyContinent, myContinent) {
				return 0, false
			}
		} else if !contains(rule.MyContinent, myContinent) {
			tracef("not my continent %s %v", myContinent, rule.MyContinent)
			return 0, false
		}
		result++
	}
	if myCountry != "" && len(rule.MyCountry) > 0 {
		if len(rule.MyCountry) > 1 && rule.MyCountry[0] == NotCountry {
			if contains(rule.MyCountry, myCountry) {
				return 0, false
			}
		} else if !contains(rule.MyCountry, myCountry) {
			tracef("not my country %s %v", myCountry, rule.MyCountry)
			return 0, false
		}
		result++
	}
	if myPrefix != "" && len(rule.MyPrefix) > 0 {
		if len(rule.MyPrefix) > 1 && rule.MyPrefix[0] == NotPrefix {
			if contains(rule.MyPrefix, myPrefix) {
				return 0, false
			}
		} else if !contains(rule.MyPrefix, myPrefix) {
			tracef("not my prefix %s %v", myPrefix, rule.MyPrefix)
			return 0, false
		}
		result++
	}

	return result, true
}

func (c *Counter) filterScoringRules(rules []ScoringRule, selection ruleSelection, myContinent Continent, myCountry DXCCEntity, myPrefix string, theirContinent Continent, theirCountry DXCCEntity, theirPrefix string, band ContestBand, timestamp time.Time, qtcKind QTCKind, getMyProperty propertyProvider, getTheirProperty propertyProvider) []ScoringRule {
	matchingRules := make([]ScoringRule, 0, len(rules))
	ruleScores := make([]int, 0, len(matchingRules))
	maxRuleScores := make(map[Property]int)
	maxRuleScore := 0
	for i, rule := range rules {
		tracef("evaluating rule #%d:", i+1)
		ruleScore := 0

		stationScore, stationMatches := matchesStation(rule, myContinent, myCountry, myPrefix)
		if !stationMatches {
			continue
		}
		ruleScore += stationScore
		if theirContinent != "" && len(rule.TheirContinent) > 0 {
			if len(rule.TheirContinent) == 1 &&
				((rule.TheirContinent[0] == SameContinent && myContinent == theirContinent) ||
					(rule.TheirContinent[0] == OtherContinent && myContinent != theirContinent)) {
				ruleScore++
			} else if len(rule.TheirContinent) > 1 && rule.TheirContinent[0] == NotContinent {
				if !contains(rule.TheirContinent, theirContinent) {
					ruleScore++
				} else {
					continue
				}
			} else if contains(rule.TheirContinent, theirContinent) {
				ruleScore++
			} else {
				tracef("not their continent %s %v", theirContinent, rule.TheirContinent)
				continue
			}
		}
		if theirCountry != "" && len(rule.TheirCountry) > 0 {
			if len(rule.TheirCountry) == 1 &&
				((rule.TheirCountry[0] == SameCountry && myCountry == theirCountry) ||
					(rule.TheirCountry[0] == OtherCountry && myCountry != theirCountry)) {
				ruleScore++
			} else if len(rule.TheirCountry) > 1 && rule.TheirCountry[0] == NotCountry {
				if !contains(rule.TheirCountry, theirCountry) {
					ruleScore++
				} else {
					continue
				}
			} else if contains(rule.TheirCountry, theirCountry) {
				ruleScore++
			} else {
				continue
			}
		}
		if theirPrefix != "" && len(rule.TheirPrefix) > 0 {
			if len(rule.TheirPrefix) == 1 &&
				((rule.TheirPrefix[0] == SamePrefix && myPrefix == theirPrefix) ||
					(rule.TheirPrefix[0] == OtherPrefix && myPrefix != theirPrefix)) {
				ruleScore++
			} else if len(rule.TheirPrefix) > 1 && rule.TheirPrefix[0] == NotPrefix {
				if !contains(rule.TheirPrefix, theirPrefix) {
					ruleScore++
				} else {
					continue
				}
			} else if contains(rule.TheirPrefix, theirPrefix) {
				ruleScore++
			} else {
				continue
			}
		}
		if band != "" && len(rule.Bands) > 0 {
			if contains(rule.Bands, band) {
				ruleScore++
			} else {
				tracef("not a valid band %s %v", band, rule.Bands)
				continue
			}
		}
		if rule.Time != nil {
			if !rule.Time.Matches(timestamp) {
				tracef("not in the time window %v-%v", rule.Time.From, rule.Time.To)
				continue
			}
			ruleScore++
		}
		if qtcKind != "" && rule.QTCKind != "" {
			if qtcKind == rule.QTCKind {
				ruleScore++
			} else {
				tracef("expected QTC of kind %s but got %s", rule.QTCKind, qtcKind)
				continue
			}
		}
		if len(rule.MyWorkingCondition) > 0 {
			value := strings.ToLower(strings.TrimSpace(getMyProperty(WorkingConditionProperty)))
			tracef("evaluating my working condition %s %v", value, rule.MyWorkingCondition)
			if len(rule.MyWorkingCondition) == 1 && value == rule.MyWorkingCondition[0] {
				tracef("my working condition exact match")
				ruleScore++
			} else if len(rule.MyWorkingCondition) > 1 && rule.MyWorkingCondition[0] == NotPrefix {
				if !contains(rule.MyWorkingCondition, value) {
					tracef("my working condition match with not")
					ruleScore++
				} else {
					tracef("my working condition NO match with not")
					continue
				}
			} else if contains(rule.MyWorkingCondition, value) {
				tracef("my working condition match")
				ruleScore++
			} else {
				tracef("my working condition NO match")
				continue
			}
		}
		if len(rule.TheirWorkingCondition) > 0 {
			value := strings.ToLower(strings.TrimSpace(getTheirProperty(WorkingConditionProperty)))
			tracef("evaluating their working condition %s %v", value, rule.TheirWorkingCondition)
			if len(rule.TheirWorkingCondition) == 1 && value == rule.TheirWorkingCondition[0] {
				tracef("their working condition exact match")
				ruleScore++
			} else if len(rule.TheirWorkingCondition) > 1 && rule.TheirWorkingCondition[0] == NotPrefix {
				if !contains(rule.TheirWorkingCondition, value) {
					tracef("their working condition match with not")
					ruleScore++
				} else {
					tracef("their working condition NO match with not")
					continue
				}
			} else if contains(rule.TheirWorkingCondition, value) {
				tracef("their working condition match")
				ruleScore++
			} else {
				tracef("their working condition NO match")
				continue
			}
		}
		if rule.Property != "" {
			value := getTheirProperty(rule.Property)
			if value == "" {
				tracef("empty property %s", rule.Property)
				continue
			}
			ruleScore++
		}
		if len(rule.PropertyConstraints) > 0 {
			tracef("rule #%d has %d property constraints", i, len(rule.PropertyConstraints))
			propertyConstraintsMatched := 0

			for _, constraint := range rule.PropertyConstraints {
				myValue := getMyProperty(constraint.Name)
				theirValue := getTheirProperty(constraint.Name)
				if constraint.Matches(myValue, theirValue) {
					tracef("property constraint on %s matched: my %q their %q", constraint.Name, myValue, theirValue)
					propertyConstraintsMatched++
				} else {
					tracef("property constraint on %s NO match: my %q their %q", constraint.Name, myValue, theirValue)
				}
			}
			if propertyConstraintsMatched != len(rule.PropertyConstraints) {
				tracef("only %d of %d property constraints matched", propertyConstraintsMatched, len(rule.PropertyConstraints))
				continue
			}

			ruleScore++
		}

		ruleScore += rule.AdditionalWeight

		matchingRules = append(matchingRules, rule)
		ruleScores = append(ruleScores, ruleScore)
		if maxRuleScores[rule.Property] < ruleScore {
			maxRuleScores[rule.Property] = ruleScore
		}
		if maxRuleScore < ruleScore {
			maxRuleScore = ruleScore
		}
	}

	tracef("%d matching rules with a max score of %d", len(matchingRules), maxRuleScore)

	if selection != allMatchingRules && maxRuleScore == 0 && len(matchingRules) > 1 {
		return []ScoringRule{}
	}

	result := make([]ScoringRule, 0, len(matchingRules))
	for i, rule := range matchingRules {
		switch selection {
		case allMatchingRules:
			result = append(result, rule)
		case mostRelevantRule:
			if ruleScores[i] == maxRuleScore {
				result = append(result, rule)
			}
		default:
			if ruleScores[i] == maxRuleScores[rule.Property] {
				result = append(result, rule)
			}
		}
	}

	return result
}

func (c *Counter) filterExchangeFields(definitions []ExchangeDefinition, myContinent Continent, myCountry DXCCEntity, theirContinent Continent, theirCountry DXCCEntity, theirWorkingCondition string) []ExchangeField {
	theirWorkingCondition = strings.ToLower(theirWorkingCondition)
	matchingDefinitions := make([]ExchangeDefinition, 0, len(definitions))
	definitionScores := make([]int, 0, len(matchingDefinitions))
	maxDefinitionScore := 0

	for _, definition := range definitions {
		definitionScore := 0

		if myContinent != "" && len(definition.MyContinent) > 0 {
			if len(definition.MyContinent) > 1 && definition.MyContinent[0] == NotContinent {
				if contains(definition.MyContinent, myContinent) {
					continue
				}
			} else if !contains(definition.MyContinent, myContinent) {
				tracef("not my continent %s %v", myContinent, definition.MyContinent)
				continue
			}
			definitionScore++
		}
		if myCountry != "" && len(definition.MyCountry) > 0 {
			if len(definition.MyCountry) > 1 && definition.MyCountry[0] == NotCountry {
				if contains(definition.MyCountry, myCountry) {
					continue
				}
			} else if !contains(definition.MyCountry, myCountry) {
				tracef("not my country %s %v", myCountry, definition.MyCountry)
				continue
			}
			definitionScore++
		}
		if theirContinent != "" && len(definition.TheirContinent) > 0 {
			if len(definition.TheirContinent) == 1 &&
				((definition.TheirContinent[0] == SameContinent && myContinent == theirContinent) ||
					(definition.TheirContinent[0] == OtherContinent && myContinent != theirContinent)) {
				definitionScore++
			} else if len(definition.TheirContinent) > 1 && definition.TheirContinent[0] == NotContinent {
				if !contains(definition.TheirContinent, theirContinent) {
					definitionScore++
				} else {
					continue
				}
			} else if contains(definition.TheirContinent, theirContinent) {
				definitionScore++
			} else {
				tracef("not their continent %s %v", theirContinent, definition.TheirContinent)
				continue
			}
		}
		if theirCountry != "" && len(definition.TheirCountry) > 0 {
			if len(definition.TheirCountry) == 1 &&
				((definition.TheirCountry[0] == SameCountry && myCountry == theirCountry) ||
					(definition.TheirCountry[0] == OtherCountry && myCountry != theirCountry)) {
				definitionScore++
			} else if len(definition.TheirCountry) > 1 && definition.TheirCountry[0] == NotCountry {
				if !contains(definition.TheirCountry, theirCountry) {
					definitionScore++
				} else {
					continue
				}
			} else if contains(definition.TheirCountry, theirCountry) {
				definitionScore++
			} else {
				tracef("not their country %s %v", theirCountry, definition.TheirCountry)
				continue
			}
		}
		if len(definition.TheirWorkingCondition) > 0 {
			tracef("evaluating working condition %s %v", theirWorkingCondition, definition.TheirWorkingCondition)
			if len(definition.TheirWorkingCondition) == 1 && theirWorkingCondition == definition.TheirWorkingCondition[0] {
				tracef("working condition exact match")
				definitionScore++
			} else if len(definition.TheirWorkingCondition) > 1 && definition.TheirWorkingCondition[0] == NotPrefix {
				if !contains(definition.TheirWorkingCondition, theirWorkingCondition) {
					tracef("working condition match with not")
					definitionScore++
				} else {
					tracef("working condition NO match with not")
					continue
				}
			} else if contains(definition.TheirWorkingCondition, theirWorkingCondition) {
				tracef("working condition match")
				definitionScore++
			} else {
				tracef("working condition NO match")
				continue
			}
		}

		definitionScore += definition.AdditionalWeight

		matchingDefinitions = append(matchingDefinitions, definition)
		definitionScores = append(definitionScores, definitionScore)
		if maxDefinitionScore < definitionScore {
			maxDefinitionScore = definitionScore
		}
	}

	for i, definition := range matchingDefinitions {
		if definitionScores[i] == maxDefinitionScore {
			return definition.Fields
		}
	}
	return nil
}

func contains[T comparable](elems []T, v T) bool {
	return slices.Contains(elems, v)
}
