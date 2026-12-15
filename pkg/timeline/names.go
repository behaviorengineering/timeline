package timeline

import (
	"os"
	"time"

	"github.com/behaviorengineering/timeline/pkg/timelineerr"
	"gopkg.in/yaml.v3"
)

// LoadNames reads a YAML file that maps actor codes to display names, such as "ANA: Ana Ruiz".
func LoadNames(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // the caller names the file
	if err != nil {
		return nil, timelineerr.Wrap(err, timelineerr.CodeIO, "timeline.LoadNames", "read the display-name file").WithPath(path)
	}
	names := map[string]string{}
	if err := yaml.Unmarshal(raw, &names); err != nil {
		return nil, timelineerr.Wrap(err, timelineerr.CodeInvalid, "timeline.LoadNames", "parse the display-name file").WithPath(path)
	}
	return names, nil
}

// LoadZone returns the named IANA time zone, or UTC for an empty name.
func LoadZone(name string) (*time.Location, error) {
	if name == "" {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, timelineerr.Wrap(err, timelineerr.CodeInvalid, "timeline.LoadZone", "load time zone "+name)
	}
	return loc, nil
}
