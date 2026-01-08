package cli

import (
	"github.com/eislab-cps/arrowhead-client-go/pkg/build"
	"github.com/muesli/termenv"
)

type VersionInfo struct {
	Version  string `json:"version"`
	BuildTime string `json:"buildTime"`
}

func printVersionTable() {
	if isJSONOutput() {
		versionInfo := VersionInfo{
			Version:   build.BuildVersion,
			BuildTime: formatTimestamp(build.BuildTime),
		}
		outputJSON(versionInfo)
		return
	}

	t, theme := createTable(1)

	row := []interface{}{
		termenv.String("CLI version").Foreground(theme.ColorCyan),
		termenv.String(build.BuildVersion).Foreground(theme.ColorGray),
	}
	t.AddRow(row)

	row = []interface{}{
		termenv.String("CLI buildtime").Foreground(theme.ColorCyan),
		termenv.String(formatTimestamp(build.BuildTime)).Foreground(theme.ColorGray),
	}
	t.AddRow(row)

	t.Render()
}
