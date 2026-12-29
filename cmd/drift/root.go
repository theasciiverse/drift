// Package drift implements the drift CLI.
package drift

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/phlx0/drift/internal/config"
	"github.com/phlx0/drift/internal/engine"
	"github.com/phlx0/drift/internal/scene"
	"github.com/phlx0/drift/internal/scenes"
	"github.com/spf13/cobra"
)

var (
	buildVersion = "dev"
	buildCommit  = "none"
	buildDate    = "unknown"
)

// SetBuildInfo is called from main with values injected by goreleaser ldflags.
func SetBuildInfo(version, commit, date string) {
	buildVersion = version
	buildCommit = commit
	buildDate = date
}

func Execute() error {
	return rootCmd.Execute()
}

var (
	flagTheme       string
	flagScene       string
	flagFPS         int
	flagDuration    float64
	flagShowcase    bool
	flagExitOnMouse bool
)

var rootCmd = &cobra.Command{
	Use:   "drift",
	Short: "Terminal screensaver and quiet moving pictures",
	Long: `drift fills your terminal with quiet moving pictures: planets, waves, a
growing bonsai, plasma, rain.

'drift' plays them in a random order until you press any key.
'drift --showcase' plays them as a show that you steer with the keys.

Run 'drift list scenes' and 'drift list themes' to see what there is.`,
	RunE:         runEngine,
	SilenceUsage: true, // don't print usage on error, it obscures the message
}

func init() {
	f := rootCmd.PersistentFlags()
	f.StringVarP(&flagTheme, "theme", "t", "", "color theme (overrides config)")
	f.StringVarP(&flagScene, "scene", "s", "", "lock to a specific scene (overrides config)")
	f.IntVar(&flagFPS, "fps", 0, "target frame rate in Hz (overrides config)")
	f.Float64Var(&flagDuration, "duration", 0, "seconds per scene when cycling, 0 = no cycling (overrides config)")
	f.BoolVar(&flagShowcase, "showcase", false, "play the scenes as a show: n next, p previous, t theme, h hold, q quit")
	f.BoolVar(&flagExitOnMouse, "exit-on-mouse", false, "quit on mouse click (disables terminal text selection)")

	// no shell hooks of any kind, and started by a double click on Windows too
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	cobra.MousetrapHelpText = ""

	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(configCmd)
}

func runEngine(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not load config: %v\n", err)
		cfg = config.Default()
	}

	if flagTheme != "" {
		cfg.Engine.Theme = flagTheme
		cfg.Engine.ThemeSet = true
	}
	if flagScene != "" {
		cfg.Engine.Scenes = flagScene
		if !flagShowcase && !cfg.Engine.Showcase { // the showcase holds it instead
			cfg.Engine.CycleSeconds = 0
		}
		cfg.Engine.Shuffle = false
	}
	if flagFPS > 0 {
		cfg.Engine.FPS = flagFPS
	}
	if cmd.Flags().Changed("duration") {
		cfg.Engine.CycleSeconds = flagDuration
	}
	if flagShowcase {
		cfg.Engine.Showcase = true
	}
	if flagExitOnMouse {
		cfg.Engine.ExitOnMouse = true
	}

	e := engine.New(*cfg)
	return e.Run()
}

var listCmd = &cobra.Command{
	Use:   "list <scenes|themes>",
	Short: "List available scenes or themes",
	Args:  cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		switch args[0] {
		case "scenes":
			fmt.Println("Available scenes:")
			for _, name := range scenes.Names() {
				fmt.Printf("  %s\n", name)
			}
		case "themes":
			cfg, err := config.Load()
			if err != nil || cfg == nil {
				cfg = config.Default()
			}
			allThemes := cfg.AllThemes()
			names := make([]string, 0, len(allThemes))
			for k := range allThemes {
				names = append(names, k)
			}
			sort.Strings(names)
			fmt.Println("Available themes:")
			for _, name := range names {
				t := allThemes[name]
				swatches := make([]string, len(t.Palette))
				for i, c := range t.Palette {
					swatches[i] = colorSwatch(c, t.ANSI)
				}
				fmt.Printf("  %-14s  %s\n", name, strings.Join(swatches, " "))
			}
		default:
			return fmt.Errorf("unknown argument %q: use 'scenes' or 'themes'", args[0])
		}
		return nil
	},
}

func colorSwatch(c scene.RGBColor, ansi bool) string {
	if ansi {
		return fmt.Sprintf("\x1b[%dm██\x1b[0m", ansiSGR(scene.ANSIIndex(c)))
	}
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm██\x1b[0m", c.R, c.G, c.B)
}

func ansiSGR(idx int) int {
	if idx < 8 {
		return 30 + idx
	}
	return 90 + idx - 8
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Printf("drift %s (commit %s, built %s)\n", buildVersion, buildCommit, buildDate)
	},
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show or create the configuration file",
	Long: `Show the path to the active config file and print the effective configuration.

Use --init to write a default config file (will not overwrite an existing one).`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		initFlag, err := cmd.Flags().GetBool("init")
		if err != nil {
			return err
		}
		if initFlag {
			return initConfig()
		}
		return showConfig()
	},
}

func init() {
	configCmd.Flags().Bool("init", false, "write default config (no-op if file already exists)")
}

func showConfig() error {
	path, _ := config.Path() //nolint:errcheck

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config file: %s\n", path)
		return fmt.Errorf("failed to parse config: %w", err)
	}

	if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
		fmt.Printf("Config file: %s (not found, using defaults; run 'drift config --init' to create it)\n\n", path)
	} else {
		fmt.Printf("Config file: %s\n\n", path)
	}

	fmt.Printf("theme:            %s\n", cfg.Engine.Theme)
	fmt.Printf("fps:              %d\n", cfg.Engine.FPS)
	fmt.Printf("cycle_seconds:    %.0f\n", cfg.Engine.CycleSeconds)
	fmt.Printf("scenes:           %s\n", cfg.Engine.Scenes)
	fmt.Printf("shuffle:          %v\n", cfg.Engine.Shuffle)
	fmt.Printf("hide_tmux_status: %v\n", cfg.Engine.HideTmuxStatus)
	fmt.Printf("exit_on_mouse:    %v\n", cfg.Engine.ExitOnMouse)
	return nil
}

func initConfig() error {
	if err := config.WriteDefault(); err != nil {
		if os.IsExist(err) {
			path, _ := config.Path() //nolint:errcheck
			fmt.Printf("Config already exists at %s, left as it is.\n", path)
			return nil
		}
		return err
	}
	path, _ := config.Path() //nolint:errcheck
	fmt.Printf("Created default config at %s\n", path)
	return nil
}
