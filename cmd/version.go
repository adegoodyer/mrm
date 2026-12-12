package cmd

import (
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"

	"github.com/adegoodyer/mrm/internal/view"
)

var flagShortVersion bool

var versionCmd = &cobra.Command{
	Use:     "version",
	Short:   "Print the version, commit and build date",
	Example: "  mrm version\n  mrm version --short",
	Args:    cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if flagShortVersion {
			v, _, _ := buildInfo()
			fmt.Println(v)
			return
		}
		fmt.Println(versionLine())
	},
}

// versionLine is what mrm version and mrm --version print. `go install
// ...@latest` builds don't know their commit and date, so those are left out.
func versionLine() string {
	v, c, d := buildInfo()
	var known []string
	if c != noCommit {
		known = append(known, "commit "+view.ShortSHA(c))
	}
	if d != noDate {
		known = append(known, "built "+d)
	}
	if len(known) == 0 {
		return "mrm " + v
	}
	return fmt.Sprintf("mrm %s (%s)", v, strings.Join(known, ", "))
}

func buildInfo() (version, commit, date string) {
	version, commit, date = buildVersion, buildCommit, buildDate
	if version != "dev" {
		return
	}
	// `go install` builds carry module and VCS info instead of ldflags.
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		version = bi.Main.Version
	}
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			commit = s.Value
		case "vcs.time":
			date = s.Value
		}
	}
	return
}

func init() {
	versionCmd.Flags().BoolVarP(&flagShortVersion, "short", "s", false, "version only")
	rootCmd.AddCommand(versionCmd)
}
