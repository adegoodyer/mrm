// Package cmd is mrm's command line.
package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	flagWorkspaces []string
	flagTags       []string
	flagFilter     string
	flagJSON       bool
	flagNoColor    bool
	flagConfig     string
	flagVerbose    bool

	buildVersion = "dev"
	buildCommit  = noCommit
	buildDate    = noDate
)

// What main.go passes when the ldflags didn't set them.
const (
	noCommit = "none"
	noDate   = "unknown"
)

// SetBuildInfo injects version metadata from main (GoReleaser ldflags).
func SetBuildInfo(version, commit, date string) {
	buildVersion, buildCommit, buildDate = version, commit, date
	rootCmd.Version = versionLine()
	rootCmd.SetVersionTemplate("{{.Version}}\n")
}

var rootCmd = &cobra.Command{
	Use:   "mrm",
	Short: "Mass repo manager - status and safe sync for every git repo you have",
	Long: `mrm finds every git repo under your workspace roots, keeps them current
safely and in parallel (fetch + fast-forward only, never touching work in
progress), and shows the state of all of them at once.

On its own, mrm opens the interactive view in the terminal. With --web it
serves the web UI on this machine only (127.0.0.1) and opens it in the
browser; Ctrl+C stops it.`,
	Example: `  mrm                           # interactive fleet view (on a terminal; ? for keys)
  mrm -w work -f "is:dirty"     # ...starting on a workspace and filter
  mrm --web                     # the web UI in your browser
  mrm status -w work            # every repo in the work workspace
  mrm status -f "is:dirty"      # only repos with uncommitted changes
  mrm sync -w work              # fetch + fast-forward what is safe to
  mrm sync --dry-run            # say what sync would do
  mrm open api --pr             # open api's pull requests
  mrm config init               # write a commented config`,
	SilenceUsage:  true,
	SilenceErrors: true,
	// On a terminal the bare command is the TUI; piped, or with --json, it
	// is status. --web is the web UI either way.
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagWeb {
			return runWeb(cmd.Context(), true)
		}
		if flagWebPort != 0 {
			return errors.New("--port needs --web")
		}
		if interactive() {
			return runTUI(cmd.Context())
		}
		return runStatus(cmd.Context(), false)
	},
}

// exitError carries an exit code; err may be nil for a silent exit.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string {
	if e.err == nil {
		return fmt.Sprintf("exit %d", e.code)
	}
	return e.err.Error()
}

// Execute runs the command line and exits with its code: 0 ok, 1 mrm
// failed, 2 some repos need attention.
func Execute() {
	err := rootCmd.Execute()
	if err == nil {
		return
	}
	code := 1
	var ee *exitError
	if errors.As(err, &ee) {
		code = ee.code
		if ee.err == nil {
			os.Exit(code)
		}
	}
	fmt.Fprintln(os.Stderr, "mrm: "+strings.TrimSpace(err.Error()))
	os.Exit(code)
}

// filterFlags gives a command that works on the filtered repos -f and -t.
// They and --json are not global, so a command that would ignore one
// rejects it instead.
func filterFlags(cmds ...*cobra.Command) {
	for _, c := range cmds {
		c.Flags().StringSliceVarP(&flagTags, "tag", "t", nil, "only repos with these tags")
		c.Flags().StringVarP(&flagFilter, "filter", "f", "", `filter query, e.g. "is:dirty -tag:archived"`)
		completeFlag(c, "tag", completeTags)
		completeFlag(c, "filter", completeFilter)
	}
}

// jsonFlag gives a command with JSON output --json.
func jsonFlag(cmds ...*cobra.Command) {
	for _, c := range cmds {
		c.Flags().BoolVar(&flagJSON, "json", false, "JSON output")
	}
}

// groupCmd is for a command that only holds others: on its own it prints its
// help, and an unknown subcommand is an error (cobra's default is the help
// and exit 0).
func groupCmd(c *cobra.Command) {
	c.Args = cobra.NoArgs
	c.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
	c.DisableFlagsInUseLine = true
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringSliceVarP(&flagWorkspaces, "workspace", "w", nil, "only these workspaces (repeatable or comma-separated)")
	pf.BoolVar(&flagNoColor, "no-color", false, "no colour (also NO_COLOR)")
	pf.StringVarP(&flagConfig, "config", "c", "", "config file (default $XDG_CONFIG_HOME/mrm/config.yaml, or $MRM_CONFIG)")
	pf.BoolVarP(&flagVerbose, "verbose", "v", false, "debug logging to the log file")

	filterFlags(rootCmd)
	jsonFlag(rootCmd)
	// Not persistent: only the bare command opens a UI.
	rootCmd.Flags().BoolVar(&flagWeb, "web", false, "open the web UI in the browser instead of the interactive view")
	rootCmd.Flags().IntVar(&flagWebPort, "port", 0, webPortUsage)
	registerCompletions()
}
