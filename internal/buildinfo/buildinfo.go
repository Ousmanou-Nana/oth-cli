package buildinfo

import (
	"fmt"
	"runtime/debug"
	"time"
)


var Version string

const UnknownVersion = "dev"

// Info holds the build information for the binary.
type Info struct {
	Version   string
	Commit    string
	BuildDate string
}

func Get() Info {
	info := Info{
		Version: UnknownVersion,
	}

	
	if Version != "" {
		info.Version = Version
		return info
	}

	
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}

	if buildInfo.Main.Version != "" &&
		buildInfo.Main.Version != "(devel)" {
		info.Version = buildInfo.Main.Version
	}

	
	for _, setting := range buildInfo.Settings {
		switch setting.Key {
		case "vcs.revision":
			info.Commit = setting.Value

		case "vcs.time":
			if t, err := time.Parse(time.RFC3339, setting.Value); err == nil {
				info.BuildDate = t.Format(time.RFC3339)
			}
		}
	}

	return info
}

func (i Info) String() string {
	return fmt.Sprintf(
		"oth version: %s\ncommit: %s\nbuilt: %s",
		i.Version,
		i.Commit,
		i.BuildDate,
	)
}