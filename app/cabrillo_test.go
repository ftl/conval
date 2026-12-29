package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ftl/cabrillo"
	"github.com/ftl/hamradio/callsign"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ftl/conval"
)

func TestReadCabrilloLogFromFileUsesTheCallsignParser(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "test.cabrillo")
	require.NoError(t, os.WriteFile(filename, []byte("START-OF-LOG: 3.0\nCALLSIGN: DL1ABC\nEND-OF-LOG:\n"), 0644))

	logfile, err := ReadCabrilloLogFromFile(filename, nil, conval.CallsignParserFunc(callsign.Parse))
	require.NoError(t, err)
	assert.Equal(t, "DL1ABC", logfile.log.Callsign.String())

	_, err = ReadCabrilloLogFromFile(filename, nil, conval.CallsignParserFunc(func(string) (callsign.Callsign, error) {
		return callsign.Callsign{}, errors.New("failing parser")
	}))
	assert.Error(t, err)
}

func TestCabrilloToOverlay(t *testing.T) {
	tt := []struct {
		value    cabrillo.CategoryOverlay
		expected conval.Overlay
	}{
		{"", conval.NoOverlay},
		{cabrillo.ClassicOverlay, conval.ClassicOverlay},
		{cabrillo.TBWiresOverlay, conval.ThreeBandAndWiresOverlay},
		{cabrillo.WireOnlyOverlay, conval.WireOnlyOverlay},
		{cabrillo.RookieOverlay, conval.RookieOverlay},
		{cabrillo.YouthOverlay, conval.YouthOverlay},
		{cabrillo.YLOverlay, conval.YLOverlay},
		{cabrillo.YNOverlay, conval.YNOverlay},
		{cabrillo.TeenOverlay, conval.TeenOverlay},
		{cabrillo.NewcomerOverlay, conval.NewcomerOverlay},
		{cabrillo.DXpeditionOverlay, conval.DXpeditionOverlay},
		{cabrillo.SingleElementOverlay, conval.SingleElementOverlay},
		{cabrillo.TwelveHourOverlay, conval.TwelveHourOverlay},
		{cabrillo.NoviceTechOverlay, conval.NoviceTechOverlay},
		{cabrillo.Over50Overlay, conval.Over50Overlay},
	}
	for _, tc := range tt {
		t.Run(string(tc.value), func(t *testing.T) {
			assert.Equal(t, tc.expected, cabrilloToOverlay(tc.value))
		})
	}
}
