package main

// Crash diagnostics for the UI child. While it runs, the daemon keeps a short
// history of backend events and samples of the UI process; when the UI exits
// abnormally, that history goes into a bundle under
// $XDG_STATE_HOME/blueshell/crashes/<time>/ together with the Quickshell log.
//
// With BLUESHELL_WAYLAND_TRACE=1 the UI also runs with WAYLAND_DEBUG=client.
// The protocol trace is kept in memory, out of the journal, and only its tail
// is written to the bundle.

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/AvengeMedia/dankgo/ipc"
	"github.com/AvengeMedia/dankgo/log"
	"golang.org/x/sys/unix"

	"blueshell/internal/backend"
)

const (
	waylandTraceEnv   = "BLUESHELL_WAYLAND_TRACE"
	crashBundlesKept  = 10
	eventHistory      = 500
	eventMaxBytes     = 4096
	sampleHistory     = 120 // 10 minutes at sampleInterval
	sampleInterval    = 5 * time.Second
	waylandTraceLines = 50000
	stamp             = "15:04:05.000"
)

var (
	waylandTraceLine = regexp.MustCompile(`^\[\s*\d+\.\d+\] `)
	qslogLine        = regexp.MustCompile(`Saving logs to "([^"]+)"`)
	ansiEscape       = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
)

// ring keeps the last n values added.
type ring struct {
	mu   sync.Mutex
	buf  []string
	next int
	full bool
}

func newRing(n int) *ring { return &ring{buf: make([]string, n)} }

func (r *ring) add(v string) {
	r.mu.Lock()
	r.buf[r.next] = v
	r.next = (r.next + 1) % len(r.buf)
	if r.next == 0 {
		r.full = true
	}
	r.mu.Unlock()
}

func (r *ring) lines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.full {
		return append([]string(nil), r.buf[:r.next]...)
	}
	return append(append([]string(nil), r.buf[r.next:]...), r.buf[:r.next]...)
}

type crashDiag struct {
	events  *ring
	samples *ring
	wayland *ring // nil unless tracing

	pids func() []int // the supervisor's live pids, set in init (shellApp refers back to us)

	mu        sync.Mutex
	uiPID     int
	qslogPath string

	origStderr *os.File
	drained    chan struct{}
}

var diag = &crashDiag{
	events:  newRing(eventHistory),
	samples: newRing(sampleHistory),
}

func (d *crashDiag) tracing() bool { return d.wayland != nil }

// start begins recording. Called once the backend is up, before the UI launches.
func (d *crashDiag) start(ctx context.Context, bus *ipc.EventBus) {
	if v := os.Getenv(waylandTraceEnv); v != "" && v != "0" {
		if err := d.captureStderr(); err != nil {
			log.Warnf("crash diagnostics: wayland trace off: %v", err)
		} else {
			log.Infof("crash diagnostics: wayland trace on (last %d lines kept in memory)", waylandTraceLines)
		}
	}
	d.watchBus(ctx, bus)
	go d.sampleLoop(ctx)
}

// watchBus subscribes to the backend's own event bus through an in-memory pipe.
func (d *crashDiag) watchBus(ctx context.Context, bus *ipc.EventBus) {
	local, remote := net.Pipe()
	sub := bus.NewSubscriber(ctx, ipc.NewConnWriter(local))
	// Every topic but metrics (every second) and clock (every minute).
	sub.Subscribe(
		backend.TopicWorkspaces, backend.TopicFocus, backend.TopicNetwork, backend.TopicTheme,
		backend.TopicLock, backend.TopicSigil, backend.TopicBrightness, backend.TopicCaffeine,
		backend.TopicKeymode, backend.TopicFingerprint, backend.TopicProfile, backend.TopicCamera,
		backend.TopicWallpaper,
	)

	go func() {
		<-ctx.Done()
		sub.Close()
		local.Close()
		remote.Close()
	}()

	go func() {
		r := bufio.NewReaderSize(remote, 64<<10)
		for {
			line, err := r.ReadString('\n')
			if line = strings.TrimSpace(line); line != "" {
				if len(line) > eventMaxBytes {
					line = line[:eventMaxBytes] + "…"
				}
				d.events.add(time.Now().Format(stamp) + " " + line)
			}
			if err != nil {
				return
			}
		}
	}()
}

func (d *crashDiag) sampleLoop(ctx context.Context) {
	t := time.NewTicker(sampleInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if pid := d.findUI(); pid != 0 {
				d.samples.add(time.Now().Format(stamp) + " " + sampleProcess(pid))
			}
		}
	}
}

// findUI returns the pid of the quickshell child, remembering it across samples.
func (d *crashDiag) findUI() int {
	d.mu.Lock()
	pid := d.uiPID
	d.mu.Unlock()
	if pid != 0 && parentPID(pid) == os.Getpid() {
		return pid
	}
	for _, p := range d.pids() {
		if p != os.Getpid() && parentPID(p) == os.Getpid() {
			d.mu.Lock()
			d.uiPID = p
			d.mu.Unlock()
			return p
		}
	}
	return 0
}

func parentPID(pid int) int {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0
	}
	// The comm field may contain spaces; everything after its closing paren is fixed.
	s := string(data)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return 0
	}
	fields := strings.Fields(s[i+1:])
	if len(fields) < 2 {
		return 0
	}
	ppid, _ := strconv.Atoi(fields[1])
	return ppid
}

// sampleProcess summarises open fds (grouped by kind), RSS and thread count.
func sampleProcess(pid int) string {
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return "unreadable: " + err.Error()
	}
	kinds := map[string]int{}
	for _, e := range entries {
		target, err := os.Readlink(filepath.Join(fdDir, e.Name()))
		if err != nil {
			continue
		}
		kinds[fdKind(target)]++
	}
	keys := make([]string, 0, len(kinds))
	for k := range kinds {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return kinds[keys[i]] > kinds[keys[j]] })
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s=%d", k, kinds[k])
	}

	rss, threads := "?", "?"
	if status, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid)); err == nil {
		for _, line := range strings.Split(string(status), "\n") {
			if v, ok := strings.CutPrefix(line, "VmRSS:"); ok {
				rss = strings.TrimSpace(v)
			} else if v, ok := strings.CutPrefix(line, "Threads:"); ok {
				threads = strings.TrimSpace(v)
			}
		}
	}
	return fmt.Sprintf("pid=%d fds=%d rss=%s threads=%s [%s]", pid, len(entries), rss, threads, strings.Join(parts, " "))
}

func fdKind(target string) string {
	switch {
	case strings.HasPrefix(target, "socket:"):
		return "socket"
	case strings.HasPrefix(target, "pipe:"):
		return "pipe"
	case strings.HasPrefix(target, "anon_inode:"):
		return strings.Trim(strings.TrimPrefix(target, "anon_inode:"), "[]")
	case strings.HasPrefix(target, "/memfd:"):
		return "memfd"
	case strings.HasPrefix(target, "/dmabuf:"):
		return "dmabuf"
	case strings.HasPrefix(target, "/dev/dri/"):
		return "dri"
	case strings.HasPrefix(target, "/dev/"):
		return target
	default:
		return "file"
	}
}

// captureStderr points fd 2 at a pipe, so trace lines from the UI (which reach
// us through the supervisor's stderr copy) can be diverted into memory. Every
// other line is passed on to the original stderr unchanged.
func (d *crashDiag) captureStderr() error {
	orig, err := unix.Dup(2)
	if err != nil {
		return fmt.Errorf("dup stderr: %w", err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		unix.Close(orig)
		return err
	}
	if err := unix.Dup3(int(w.Fd()), 2, 0); err != nil {
		unix.Close(orig)
		r.Close()
		w.Close()
		return fmt.Errorf("redirect stderr: %w", err)
	}
	w.Close()

	d.origStderr = os.NewFile(uintptr(orig), "stderr")
	d.wayland = newRing(waylandTraceLines)
	d.drained = make(chan struct{}, 1)
	go d.pumpStderr(r)
	return nil
}

const drainMarker = "\x00blueshell-crashdiag-drain\x00\n"

func (d *crashDiag) pumpStderr(r *os.File) {
	br := bufio.NewReaderSize(r, 256<<10)
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			switch {
			case strings.HasSuffix(line, drainMarker):
				if rest := strings.TrimSuffix(line, drainMarker); rest != "" {
					d.origStderr.WriteString(rest + "\n")
				}
				select {
				case d.drained <- struct{}{}:
				default:
				}
			case waylandTraceLine.MatchString(line):
				d.wayland.add(time.Now().Format(stamp) + " " + strings.TrimRight(line, "\n"))
			default:
				d.noteQslog(line)
				d.origStderr.WriteString(line)
			}
		}
		if err != nil {
			return
		}
	}
}

func (d *crashDiag) noteQslog(line string) {
	if m := qslogLine.FindStringSubmatch(line); m != nil {
		d.mu.Lock()
		d.qslogPath = m[1]
		d.mu.Unlock()
	}
}

// drain waits until everything already written to stderr has been sorted.
func (d *crashDiag) drain() {
	if !d.tracing() {
		return
	}
	os.Stderr.WriteString(drainMarker)
	select {
	case <-d.drained:
	case <-time.After(2 * time.Second):
	}
}

// onUIExit writes a bundle for any exit other than a clean stop.
func (d *crashDiag) onUIExit(exitCode int, uptime time.Duration, stderrHead string) {
	if exitCode == 0 || exitCode == 130 || exitCode == 143 {
		return
	}
	d.drain()
	dir, err := d.writeBundle(exitCode, uptime, stderrHead)
	if err != nil {
		log.Errorf("UI exited with %d after %s; writing crash bundle failed: %v",
			exitCode, uptime.Round(time.Second), err)
		return
	}
	log.Errorf("UI exited with %d after %s; crash bundle: %s", exitCode, uptime.Round(time.Second), dir)
}

func crashRoot() string {
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		home, _ := os.UserHomeDir()
		state = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(state, "blueshell", "crashes")
}

func (d *crashDiag) writeBundle(exitCode int, uptime time.Duration, stderrHead string) (string, error) {
	now := time.Now()
	dir := filepath.Join(crashRoot(), now.Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	d.mu.Lock()
	pid, qslog := d.uiPID, d.qslogPath
	d.mu.Unlock()
	if m := qslogLine.FindStringSubmatch(stderrHead); m != nil {
		qslog = m[1]
	}
	if qslog == "" && pid != 0 {
		if rt := os.Getenv("XDG_RUNTIME_DIR"); rt != "" {
			qslog = filepath.Join(rt, "quickshell", "by-pid", strconv.Itoa(pid), "log.qslog")
		}
	}

	var summary strings.Builder
	fmt.Fprintf(&summary, "time:          %s\n", now.Format(time.RFC3339))
	fmt.Fprintf(&summary, "blueshell:     %s\n", Version)
	fmt.Fprintf(&summary, "exit code:     %d\n", exitCode)
	fmt.Fprintf(&summary, "uptime:        %s\n", uptime.Round(time.Millisecond))
	fmt.Fprintf(&summary, "ui pid:        %d\n", pid)
	fmt.Fprintf(&summary, "wayland trace: %v\n", d.tracing())
	fmt.Fprintf(&summary, "qslog:         %s\n", qslog)
	for _, key := range []string{"WAYLAND_DISPLAY", "XDG_CURRENT_DESKTOP", "QT_QPA_PLATFORM"} {
		fmt.Fprintf(&summary, "%-14s %s\n", key+":", os.Getenv(key))
	}

	write := func(name string, lines []string) {
		if len(lines) == 0 {
			return
		}
		_ = os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(lines, "\n")+"\n"), 0o600)
	}
	write("summary.txt", []string{strings.TrimRight(summary.String(), "\n")})
	write("stderr-head.txt", withoutTrace(stderrHead))
	write("events.log", d.events.lines())
	write("process.log", d.samples.lines())
	if d.tracing() {
		write("wayland.log", d.wayland.lines())
	}

	if qslog != "" {
		if data, err := os.ReadFile(qslog); err == nil {
			_ = os.WriteFile(filepath.Join(dir, "quickshell.qslog"), data, 0o600)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			out, err := exec.CommandContext(ctx, "qs", "log", qslog).CombinedOutput()
			cancel()
			if err == nil || len(out) > 0 {
				_ = os.WriteFile(filepath.Join(dir, "quickshell.log"), ansiEscape.ReplaceAll(out, nil), 0o600)
			}
		}
	}

	pruneBundles(crashBundlesKept)
	return dir, nil
}

func pruneBundles(keep int) {
	entries, err := os.ReadDir(crashRoot())
	if err != nil {
		return
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Strings(dirs) // names are timestamps
	for len(dirs) > keep {
		_ = os.RemoveAll(filepath.Join(crashRoot(), dirs[0]))
		dirs = dirs[1:]
	}
}

func init() { diag.pids = shellApp.PIDs }

// withoutTrace drops protocol trace lines from the supervisor's stderr head; they are in wayland.log.
func withoutTrace(s string) []string {
	var out []string
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if !waylandTraceLine.MatchString(line) {
			out = append(out, line)
		}
	}
	return out
}
