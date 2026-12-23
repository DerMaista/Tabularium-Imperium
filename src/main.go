package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"blueshell/internal/backend"

	"github.com/AvengeMedia/dankgo/app"
	"github.com/AvengeMedia/dankgo/ipc"
	"github.com/AvengeMedia/dankgo/log"
	"github.com/AvengeMedia/dankgo/shellapp"
	"github.com/spf13/cobra"
)

var Version = "dev"

const appID = "blueshell"

const qsAppID = "com.tabularium.blueshell"

var shellApp = shellapp.New(shellapp.Config{
	ID:        appID,       // socket + pidfile + XDG identity
	EnvPrefix: "BLUESHELL", // BLUESHELL_SOCKET, BLUESHELL_SHELL_DIR, ...
	QSAppID:   qsAppID,
	Version:   Version,
	Embedded:  embeddedShell{}, // the QML tree, go:embed'd into this binary
	Boot:      bootBackend,
	PreLaunch: ensureDesktopEntry, // so the xdg portal can resolve qsAppID
	ExtraEnv:  extraEnv,
	OnUIExit:  onUIExit,
})

func bootBackend(ctx context.Context) (shellapp.Backend, error) {
	b, err := backend.Boot(ctx)
	if err != nil {
		return nil, err
	}
	diag.start(ctx, b.Bus())
	return b, nil
}

func extraEnv(string) []string {
	var env []string

	if self, err := os.Executable(); err == nil {
		env = append(env, "BLUESHELL_EXECUTABLE="+self)
	}

	if os.Getenv("QSG_USE_SIMPLE_ANIMATION_DRIVER") == "" {
		env = append(env, "QSG_USE_SIMPLE_ANIMATION_DRIVER=1")
	}

	if diag.tracing() {
		env = append(env, "WAYLAND_DEBUG=client")
	}

	return env
}

func onUIExit(exitCode int, uptime time.Duration, stderrTail string) {
	logStartupFailure(exitCode, uptime, stderrTail)
	diag.onUIExit(exitCode, uptime, stderrTail)
}

func logStartupFailure(exitCode int, uptime time.Duration, stderrTail string) {
	if uptime >= 5*time.Second || exitCode == 0 || exitCode > 128 {
		return
	}
	log.Errorf("UI failed to start (exit %d after %s). Last stderr:\n%s",
		exitCode, uptime.Round(time.Millisecond), stderrTail)
}

func main() {
	root := &cobra.Command{
		Use:   appID,
		Short: "The blueshell desktop shell",
		Long: "blueshell runs a Go backend daemon and a quickshell UI as its child.\n" +
			"The backend owns /proc, NetworkManager and the compositor socket;\n" +
			"the UI only draws.",
		SilenceUsage: false,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	root.PersistentFlags().StringVarP(shellApp.CustomConfigVar(), "config", "c", "",
		"Path to the quickshell config dir (overrides the embedded UI)")
	root.PersistentFlags().StringVar(&socketOverride, "socket", "",
		"Backend socket to talk to (default: this Wayland session's instance)")

	root.AddCommand(shellApp.Commands()...)
	root.AddCommand(callCommand())
	root.AddCommand(serveCommand())
	root.AddCommand(themeCommand())
	root.AddCommand(logoutCommand())
	root.AddCommand(notificationsCommand())
	root.AddCommand(dndCommand())
	root.AddCommand(snapCommand())
	root.AddCommand(lockCommand())
	root.AddCommand(sigilCommand())
	root.AddCommand(wallpaperCommand())
	root.AddCommand(caffeineCommand())
	root.AddCommand(brightnessCommand())

	var a *app.App
	withoutTerminalQueries(func() {
		a = app.New(app.Info{Name: "blueshell", ID: appID, Version: Version}, root)
	})
	a.Execute()
}

// withoutTerminalQueries runs fn with TERM=dumb so termenv skips OSC 10/11 colour queries that leak into the prompt or stall 10s.
func withoutTerminalQueries(fn func()) {
	term, had := os.LookupEnv("TERM")
	_ = os.Setenv("TERM", "dumb")
	defer func() {
		if had {
			_ = os.Setenv("TERM", term)
		} else {
			_ = os.Unsetenv("TERM")
		}
	}()
	fn()
}

func logoutCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Open or close the logout panel",
		Long: "Drives the panel of power actions — lock, sleep, exit, reboot,\n" +
			"shutdown — that the running shell draws over the desktop.\n" +
			"The actions themselves go through logind; see `blueshell call power.list`.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(logoutPanelCommands()...)

	return cmd
}

func notificationsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notifications",
		Short: "Open or close the notification centre",
		Long: "Drives the history panel the running shell draws in the top-right\n" +
			"corner. The notification server itself lives in the UI process, not in\n" +
			"the backend: org.freedesktop.Notifications is event-driven already, so\n" +
			"there is no polling for a Go daemon to remove.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(notificationCenterCommands()...)

	return cmd
}

func dndCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dnd",
		Short: "Turn do not disturb on or off",
		Long: "While do not disturb is on, the running shell keeps notification popups\n" +
			"off the screen. Notifications still land in the notification centre,\n" +
			"and critical ones still pop up.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(doNotDisturbCommands()...)

	return cmd
}

func snapCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "snap",
		Short: "Snap the chips to the monitor's top and bottom edges",
		Long: "In snap mode the running shell moves the chips up and down until their\n" +
			"outer edges sit on the monitor's top and bottom edges, with no gap; the\n" +
			"frame's top and bottom lines follow them through their middle. The\n" +
			"bar.snap config key sets the mode the shell starts in.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(snapCommands()...)

	return cmd
}

func lockCommand() *cobra.Command {
	var wait bool
	var timeout time.Duration

	cmd := &cobra.Command{
		Use:          "lock",
		SilenceUsage: true,
		Short:        "Lock the session",
		Long: "Raises the lock screen the running shell draws over every output.\n" +
			"Unlocking needs your password: there is no unlock subcommand, because\n" +
			"anything that could call one could also be a process that is not you.\n\n" +
			"Suspend does not need this — the backend holds a logind sleep inhibitor\n" +
			"and locks on its own before the machine goes down.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return withBackend(func(client *ipc.Client) error {
				if _, err := callBackend(client, "lock.lock", nil); err != nil {
					return err
				}
				if !wait {
					return nil
				}

				deadline := time.Now().Add(timeout)
				for time.Now().Before(deadline) {
					status, err := callBackend(client, "lock.status", nil)
					if err != nil {
						return err
					}
					if secure, _ := status["secure"].(bool); secure {
						return nil
					}
					time.Sleep(100 * time.Millisecond)
				}
				return fmt.Errorf("lock screen not confirmed within %s", timeout)
			})
		},
	}

	cmd.Flags().BoolVar(&wait, "wait", false, "Block until the lock screen is confirmed up")
	cmd.Flags().DurationVar(&timeout, "timeout", 5*time.Second, "How long --wait waits")

	cmd.AddCommand(lockScreenCommands()...)

	return cmd
}

func sigilCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "sigil [name]",
		SilenceUsage: true,
		Short:        "List the SVGs the wallpaper can show, or pick one",
		Long: "The emblem in the middle of the wallpaper. Built-in SVGs ship inside\n" +
			"the binary; drop your own into ~/.config/tabularium-imperium/svgs and\n" +
			"they appear alongside them, overriding a built-in of the same name.\n\n" +
			"toggle, show and hide drive the GUI picker in the running shell.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return withBackend(func(client *ipc.Client) error {
					result, err := callBackend(client, "sigil.list", nil)
					if err != nil {
						return err
					}
					current, _ := result["current"].(string)
					sigils, _ := result["sigils"].([]any)
					if len(sigils) == 0 {
						fmt.Printf("no svgs found — put one in %v\n", result["userDir"])
						return nil
					}
					for _, entry := range sigils {
						sigil, ok := entry.(map[string]any)
						if !ok {
							continue
						}
						name, _ := sigil["name"].(string)
						marker := " "
						if name == current {
							marker = "*"
						}
						origin := "user"
						if builtin, _ := sigil["builtin"].(bool); builtin {
							origin = "built-in"
						}
						fmt.Printf("%s %-32s %s\n", marker, name, origin)
					}
					return nil
				})
			}

			return withBackend(func(client *ipc.Client) error {
				result, err := callBackend(client, "sigil.apply", map[string]any{"name": args[0]})
				if err != nil {
					return err
				}
				fmt.Printf("%v\n", result["current"])
				return nil
			})
		},
	}

	cmd.AddCommand(sigilPickerCommands()...)

	return cmd
}

func themeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "theme [name]",
		SilenceUsage: true,
		Short:        "List Chromarium themes, or apply one",
		Long: "With no argument, lists the themes blueshell can see and marks the\n" +
			"active one. With a name, runs Chromarium to apply it; the shell\n" +
			"cross-fades to the new palette without restarting.\n\n" +
			"toggle, show and hide drive the GUI picker in the running shell.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return withBackend(func(client *ipc.Client) error {
					result, err := callBackend(client, "theme.list", nil)
					if err != nil {
						return err
					}
					current, _ := result["current"].(string)
					themes, _ := result["themes"].([]any)
					if reason, _ := result["reason"].(string); reason != "" {
						fmt.Fprintf(os.Stderr, "warning: cannot apply themes — %s\n", reason)
					}
					if len(themes) == 0 {
						fmt.Println("no themes found")
						return nil
					}
					for _, entry := range themes {
						theme, ok := entry.(map[string]any)
						if !ok {
							continue
						}
						name, _ := theme["name"].(string)
						marker := " "
						if name == current {
							marker = "*"
						}
						fmt.Printf("%s %-16s %s %s %s\n", marker, name,
							theme["background"], theme["primary"], theme["accent"])
					}
					return nil
				})
			}

			return withBackend(func(client *ipc.Client) error {
				_, err := callBackend(client, "theme.apply", map[string]any{"name": args[0]})
				if err != nil {
					return err
				}
				fmt.Printf("applied %s\n", args[0])
				return nil
			})
		},
	}

	cmd.AddCommand(themePickerCommands()...)

	return cmd
}

var socketOverride string

func resolveSocket() (string, error) {
	if socketOverride != "" {
		return socketOverride, nil
	}
	if path, ok := shellApp.SessionSocketPath(); ok && socketAlive(path) {
		return path, nil
	}
	path, err := ipc.FindRunningSocket(appID)
	if err != nil {
		return "", fmt.Errorf("no running blueshell backend: %w", err)
	}
	return path, nil
}

func socketAlive(path string) bool {
	conn, err := net.DialTimeout("unix", path, 500*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func withBackend(fn func(*ipc.Client) error) error {
	socketPath, err := resolveSocket()
	if err != nil {
		return err
	}
	client, err := ipc.Dial(socketPath)
	if err != nil {
		return err
	}
	defer client.Close()
	return fn(client)
}

func callBackend(client *ipc.Client, method string, params map[string]any) (map[string]any, error) {
	resp, err := client.Call(ipc.Request{ID: 1, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	if resp.Result == nil {
		return map[string]any{}, nil
	}
	result, ok := (*resp.Result).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected result shape from %s", method)
	}
	return result, nil
}

func serveCommand() *cobra.Command {
	return &cobra.Command{
		Use:          "serve",
		SilenceUsage: true,
		Short:        "Run the backend only, without launching the UI",
		Long: "Runs the daemon in the foreground and prints its socket path.\n" +
			"Useful for developing backend methods before there is any QML for them:\n\n" +
			"  printf '{\"id\":1,\"method\":\"getServerInfo\"}\\n' | socat - UNIX-CONNECT:$SOCKET",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			b, err := backend.Boot(ctx)
			if err != nil {
				return err
			}
			defer b.Close()

			log.Infof("backend ready, no UI attached (socket=%s)", b.SocketPath())

			select {
			case <-ctx.Done():
				log.Infof("shutting down")
				return nil
			case err := <-b.Done():
				return err
			}
		},
	}
}

func callCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "call <method> [json-params]",
		SilenceUsage: true,
		Short:        "Call a backend method on the running instance",
		Example: "  blueshell call getServerInfo\n" +
			`  blueshell call metrics.get '{"modules":["cpu","memory"]}'` + "\n" +
			`  blueshell call workspaces.dispatch '{"command":"view,3,0"}'`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(_ *cobra.Command, args []string) error {
			params := map[string]any{}
			if len(args) == 2 {
				if err := json.Unmarshal([]byte(args[1]), &params); err != nil {
					return fmt.Errorf("params must be a JSON object: %w", err)
				}
			}

			socketPath, err := resolveSocket()
			if err != nil {
				return err
			}
			client, err := ipc.Dial(socketPath)
			if err != nil {
				return err
			}
			defer client.Close()

			resp, err := client.Call(ipc.Request{ID: 1, Method: args[0], Params: params})
			if err != nil {
				return err
			}
			if resp.Error != "" {
				return fmt.Errorf("%s", resp.Error)
			}

			out, err := json.MarshalIndent(resp.Result, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	return cmd
}

func caffeineCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "caffeine",
		SilenceUsage: true,
		Short:        "Keep the session awake, or stop keeping it awake",
		Long: "Holds off the idle timers while it is on: this shell's idle lock, the\n" +
			"compositor's blanking through the wayland idle-inhibit protocol, and\n" +
			"logind's own IdleAction.\n\n" +
			"Suspend itself is untouched — the logout panel, a keybind or a closing\n" +
			"lid still put the machine down, and the lock screen still comes up\n" +
			"first. What caffeine disables is the timer, not the verb.\n\n" +
			"With no argument, prints whether it is on.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return withBackend(func(client *ipc.Client) error {
				result, err := callBackend(client, "caffeine.status", nil)
				if err != nil {
					return err
				}
				printCaffeine(result)
				return nil
			})
		},
	}

	cmd.AddCommand(caffeineSetCommands()...)

	return cmd
}

func caffeineSetCommands() []*cobra.Command {
	set := func(method string, params map[string]any) error {
		return withBackend(func(client *ipc.Client) error {
			result, err := callBackend(client, method, params)
			if err != nil {
				return err
			}
			printCaffeine(result)
			return nil
		})
	}

	return []*cobra.Command{
		{
			Use:          "on",
			Short:        "Keep the session awake",
			SilenceUsage: true,
			Args:         cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				return set("caffeine.set", map[string]any{"active": true})
			},
		},
		{
			Use:          "off",
			Short:        "Let the idle timers run again",
			SilenceUsage: true,
			Args:         cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				return set("caffeine.set", map[string]any{"active": false})
			},
		},
		{
			Use:          "toggle",
			Short:        "Flip caffeine, for a keybind or the widget",
			SilenceUsage: true,
			Args:         cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				return set("caffeine.toggle", nil)
			},
		},
	}
}

func printCaffeine(status map[string]any) {
	active, _ := status["active"].(bool)
	if !active {
		fmt.Println("off")
		return
	}
	if inhibited, _ := status["inhibited"].(bool); !inhibited {
		fmt.Println("on (shell only — logind refused the idle inhibitor)")
		return
	}
	fmt.Println("on")
}

func brightnessCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "brightness",
		SilenceUsage: true,
		Short:        "Read or change the screen brightness",
		Long: "Drives the panel backlight when the machine has one, and wl-gammarelay-rs\n" +
			"otherwise, through the backend so the bar widget and the OSD follow along.\n\n" +
			"With no argument, prints the current brightness in percent.",
		Example: "  blueshell brightness up\n" +
			"  blueshell brightness down 10\n" +
			"  blueshell brightness set 100",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return withBackend(func(client *ipc.Client) error {
				result, err := callBackend(client, "brightness.get", nil)
				if err != nil {
					return err
				}
				printBrightness(result)
				return nil
			})
		},
	}

	cmd.AddCommand(brightnessSetCommands()...)

	return cmd
}

func brightnessSetCommands() []*cobra.Command {
	set := func(method string, params map[string]any) error {
		return withBackend(func(client *ipc.Client) error {
			result, err := callBackend(client, method, params)
			if err != nil {
				return err
			}
			printBrightness(result)
			return nil
		})
	}

	// Steps and levels are percent on the command line, fractions on the wire.
	percent := func(args []string, def float64) (float64, error) {
		if len(args) == 0 {
			return def / 100, nil
		}
		v, err := strconv.ParseFloat(args[0], 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a number", args[0])
		}
		return v / 100, nil
	}

	return []*cobra.Command{
		{
			Use:          "up [percent]",
			Short:        "Brighten by a step (default 5)",
			SilenceUsage: true,
			Args:         cobra.MaximumNArgs(1),
			RunE: func(_ *cobra.Command, args []string) error {
				delta, err := percent(args, 5)
				if err != nil {
					return err
				}
				return set("brightness.adjust", map[string]any{"delta": delta})
			},
		},
		{
			Use:          "down [percent]",
			Short:        "Dim by a step (default 5)",
			SilenceUsage: true,
			Args:         cobra.MaximumNArgs(1),
			RunE: func(_ *cobra.Command, args []string) error {
				delta, err := percent(args, 5)
				if err != nil {
					return err
				}
				return set("brightness.adjust", map[string]any{"delta": -delta})
			},
		},
		{
			Use:          "set <percent>",
			Short:        "Set an absolute level (clamped to the backend's floor)",
			SilenceUsage: true,
			Args:         cobra.ExactArgs(1),
			RunE: func(_ *cobra.Command, args []string) error {
				value, err := percent(args, 0)
				if err != nil {
					return err
				}
				return set("brightness.set", map[string]any{"value": value})
			},
		},
	}
}

func printBrightness(status map[string]any) {
	if available, _ := status["available"].(bool); !available {
		if driver, _ := status["driver"].(string); driver == "backlight" {
			fmt.Println("unavailable (the backlight cannot be read)")
		} else {
			fmt.Println("unavailable (wl-gammarelay-rs is not running)")
		}
		return
	}
	value, _ := status["value"].(float64)
	driver, _ := status["driver"].(string)
	fmt.Printf("%.0f%% (%s)\n", value*100, driver)
}
