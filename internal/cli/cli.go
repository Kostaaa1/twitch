package cli

import (
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/Kostaaa1/twitch/internal/downloader"
	"github.com/Kostaaa1/twitch/internal/downloader/unit"
	"github.com/Kostaaa1/twitch/pkg/kick"
	"github.com/Kostaaa1/twitch/pkg/spinner"
	"github.com/google/uuid"
)

type Unit struct {
	Input   string        `json:"input"`
	Output  string        `json:"output"`
	Quality string        `json:"quality"`
	Start   time.Duration `json:"start"`
	End     time.Duration `json:"end"`
}

func (p *Unit) UnmarshalJSON(b []byte) error {
	type Alias Unit
	aux := &struct {
		Start string `json:"start"`
		End   string `json:"end"`
		*Alias
	}{
		Alias: (*Alias)(p),
	}

	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}

	var err error
	if aux.Start != "" {
		p.Start, err = time.ParseDuration(aux.Start)
		if err != nil {
			return err
		}
	}
	if aux.End != "" {
		p.End, err = time.ParseDuration(aux.End)
		if err != nil {
			return err
		}
	}

	return nil
}

func isKickUnit(input string) bool {
	return strings.Contains(input, "kick.com") || uuid.Validate(input) == nil
}

func handleUnitInput(
	spinnerUnits *[]*spinner.Unit,
	units *[]interface{},
	input string,
	quality string,
	start, end time.Duration,
	dirPath string,
	output string,
) {
	if isKickUnit(input) {
		u := kick.NewUnit(
			input,
			quality,
			kick.WithTimestamps(start, end),
			kick.WithPathname(dirPath),
		)
		*units = append(*units, u)
	} else {
		u, err := unit.New(
			input,
			unit.WithTimestamps(start, end),
			unit.WithPath(dirPath),
			unit.WithQuality(quality),
		)
		if err != nil {
			*spinnerUnits = append(*spinnerUnits, &spinner.Unit{
				ID:    input,
				Label: "",
				Err:   err,
			})
		} else {
			if output == "-" {
				u.SetWriter(os.Stdout)
			}
			*units = append(*units, u)
			*spinnerUnits = append(*spinnerUnits, &spinner.Unit{
				ID:    u.ID.String(),
				Label: u.Label(),
				Err:   nil,
			})
		}
	}
}

func parseUnitsFile(path string) ([]*Unit, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var units []*Unit
	if err := json.Unmarshal(b, &units); err != nil {
		return nil, err
	}
	return units, nil
}

func sort(units []interface{}) ([]*unit.Unit, []*kick.Unit) {
	twitchUnits := make([]*unit.Unit, 0)
	kickUnits := make([]*kick.Unit, 0)
	for _, u := range units {
		if u, ok := u.(*unit.Unit); ok {
			twitchUnits = append(twitchUnits, u)
			continue
		}
		if u, ok := u.(*kick.Unit); ok {
			kickUnits = append(kickUnits, u)
			continue
		}
	}
	return twitchUnits, kickUnits
}

type ParseUnit struct {
	Inputs     []string
	Quality    string
	Start, End time.Duration
	Output     string
	Path       string
	templates  downloader.FilenameTemplate
}

type inputKind int

const (
	inputOther inputKind = iota
	inputURL
	inputUnitsFile
)

func classifyInput(i string) inputKind {
	if u, err := url.Parse(i); err == nil && (u.Scheme == "https" || u.Scheme == "http") {
		return inputURL
	}
	if info, err := os.Stat(i); err == nil && info.Mode().IsRegular() {
		return inputUnitsFile
	}
	return inputOther
}

func ParseUnits(pu ParseUnit) ([]*unit.Unit, []*kick.Unit, []*spinner.Unit, error) {
	units := make([]interface{}, 0)
	spinnerUnits := make([]*spinner.Unit, 0)

	for _, input := range pu.Inputs {
		switch classifyInput(input) {
		case inputUnitsFile:
			// TODO: experiment with file input at the end
			// inputUnits, err := parseUnitsFile(input)
			// if err != nil {
			// 	return nil, nil, nil, err
			// }
			// for _, unit := range inputUnits {
			// 	if unit.Output == "" {
			// 		unit.Output = pu.DirPath
			// 	}
			// 	handleUnitInput(&spinnerUnits, &units, unit.Input, unit.Quality, unit.Start, unit.End, unit.Output)
			// }
		case inputOther, inputURL:
			handleUnitInput(&spinnerUnits, &units, input, pu.Quality, pu.Start, pu.End, pu.Path, pu.Output)
		}
	}

	twitch, kick := sort(units)

	return twitch, kick, spinnerUnits, nil
}
