package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/AmpedWasTaken/APIRadar/internal/crawl"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
	"github.com/AmpedWasTaken/APIRadar/internal/source"
	"golang.org/x/term"
)

type tuiDone struct {
	result crawl.Result
	err    error
}

func tuiCommand(args []string, out, stderr io.Writer) error {
	flags := flag.NewFlagSet("tui", flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "", "Open a saved JSON inventory")
	target := flags.String("url", "", "Prefill the authorized scan URL")
	project := flags.String("project", "", "Named local workspace (automatically save scan history)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("use apiradar tui [--file inventory.json] [--url URL] [--project NAME]")
	}
	output, ok := out.(*os.File)
	if !ok || !term.IsTerminal(int(output.Fd())) || !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("tui requires an interactive terminal")
	}
	model := newWorkspace(*target)
	if *project != "" {
		store, err := openWorkspaceStore(*project)
		if err != nil {
			return err
		}
		model.store = store
		if err := model.refreshHistory(); err != nil {
			return err
		}
		if len(model.history) > 0 && *file == "" {
			model.tab, model.focus = 4, 7
			model.status = "Choose a saved scan from project history."
		}
	}
	if *file != "" {
		entries, err := loadReport(*file)
		if err != nil {
			return err
		}
		model.entries = entries
		model.file = *file
		model.focus = 5
	}
	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}
	defer term.Restore(int(os.Stdin.Fd()), state)
	restore, err := enableTerminal(os.Stdin, output)
	if err != nil {
		return err
	}
	defer restore()
	fmt.Fprint(out, "\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1006h")
	defer fmt.Fprint(out, "\x1b[?1006l\x1b[?1000l\x1b[0m\x1b[?25h\x1b[?1049l")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	keys := make(chan workspaceInput)
	go readWorkspaceKeys(ctx, os.Stdin, keys)
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	progress := make(chan crawl.Progress, 1)
	done := make(chan tuiDone, 1)
	var cancel context.CancelFunc
	defer func() {
		if cancel != nil {
			cancel()
		}
	}()
	lastFrame := ""
	for {
		width, height, err := term.GetSize(int(output.Fd()))
		if err != nil {
			return err
		}
		frame := model.render(width, height)
		if frame != lastFrame {
			fmt.Fprint(out, "\x1b[H", frame, "\x1b[J")
			lastFrame = frame
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		case p := <-progress:
			model.progress = p
		case result := <-done:
			model.running = false
			if cancel != nil {
				cancel()
				cancel = nil
			}
			if result.err != nil {
				model.status = result.err.Error()
			} else {
				model.entries = result.result.Endpoints
				model.report = &result.result
				model.selected = 0
				model.detailOffset = 0
				model.status = fmt.Sprintf("Complete: %d entries, %d requests", len(model.entries), result.result.Requests)
				if result.result.Truncated {
					model.status += " | coverage limited"
				}
				if result.result.StopReason != "" {
					model.status += " | " + result.result.StopReason
				}
				model.focus = 5
				model.tab = 0
				if model.store != nil {
					if err := model.store.save(result.result); err != nil {
						model.status += " | history save failed: " + err.Error()
					} else if err := model.refreshHistory(); err != nil {
						model.status += " | history refresh failed: " + err.Error()
					} else {
						model.status += " | saved to project"
					}
				}
			}
		case key, ok := <-keys:
			if !ok {
				return nil
			}
			var action string
			if key.mouse != nil {
				action = model.handleMouse(*key.mouse, width, height)
			} else {
				action = model.handle(key.key)
			}
			switch action {
			case "quit":
				return nil
			case "cancel":
				if cancel != nil {
					cancel()
					model.status = "Cancelling..."
				}
			case "scan":
				config, err := model.config()
				if err != nil {
					model.status = err.Error()
					break
				}
				compiler, err := source.CompilerPath("")
				if err != nil {
					model.status = err.Error()
					break
				}
				config.Compiler = compiler
				config.Progress = func(p crawl.Progress) {
					select {
					case progress <- p:
					default:
						select {
						case <-progress:
						default:
						}
						select {
						case progress <- p:
						default:
						}
					}
				}
				scanCtx, scanCancel := context.WithTimeout(ctx, 2*time.Minute)
				cancel = scanCancel
				model.running = true
				model.authorized = false
				model.progress = crawl.Progress{}
				model.status = "Scanning authorized target..."
				go func() {
					result, err := crawl.Scan(scanCtx, config)
					done <- tuiDone{result: result, err: err}
				}()
			case "history":
				if err := model.loadHistory(); err != nil {
					model.status = err.Error()
				}
			case "open":
				entries, err := loadReport(strings.TrimSpace(model.file))
				if err != nil {
					model.status = err.Error()
					break
				}
				model.entries = entries
				model.report = nil
				model.selected = 0
				model.detailOffset = 0
				model.status = fmt.Sprintf("Loaded %d entries", len(entries))
				model.focus = 5
			case "save":
				var report any = struct {
					Endpoints []inventory.Endpoint `json:"endpoints"`
				}{model.entries}
				if model.report != nil {
					report = model.report
				}
				if err := saveReport(io.Discard, strings.TrimSpace(model.file), report); err != nil {
					model.status = err.Error()
				} else {
					model.status = "Inventory saved"
				}
			}
		}
	}
}

const (
	keyUp rune = 0x110000 + iota
	keyDown
	keyLeft
	keyRight
	keyBackTab
	keyHome
	keyEnd
	keyDelete
)

type workspaceInput struct {
	key   rune
	mouse *workspaceMouse
}

type workspaceMouse struct {
	button int
	x, y   int
}

func parseWorkspaceMouse(sequence string) *workspaceMouse {
	if !strings.HasPrefix(sequence, "<") {
		return nil
	}
	parts := strings.Split(sequence[1:], ";")
	if len(parts) != 3 {
		return nil
	}
	button, e1 := strconv.Atoi(parts[0])
	x, e2 := strconv.Atoi(parts[1])
	y, e3 := strconv.Atoi(parts[2])
	if e1 != nil || e2 != nil || e3 != nil || x < 1 || y < 1 {
		return nil
	}
	if button != 0 && button != 64 && button != 65 {
		return nil
	}
	return &workspaceMouse{button: button, x: x, y: y}
}

func readWorkspaceKeys(ctx context.Context, in io.Reader, keys chan<- workspaceInput) {
	defer close(keys)
	reader := bufio.NewReader(in)
	for {
		key, _, err := reader.ReadRune()
		if err != nil {
			return
		}
		event := workspaceInput{key: key}
		if key == 27 {
			next, err := reader.ReadByte()
			if err != nil {
				return
			}
			if next != '[' && next != 'O' {
				continue
			}
			var seq strings.Builder
			for {
				end, err := reader.ReadByte()
				if err != nil {
					return
				}
				if end < 0x40 || end > 0x7e {
					if seq.Len() < 64 {
						seq.WriteByte(end)
					}
					continue
				}
				event.key = map[byte]rune{'A': keyUp, 'B': keyDown, 'C': keyRight, 'D': keyLeft, 'Z': keyBackTab, 'H': keyHome, 'F': keyEnd}[end]
				if end == '~' {
					event.key = map[string]rune{"1": keyHome, "7": keyHome, "4": keyEnd, "8": keyEnd, "3": keyDelete}[seq.String()]
				}
				if end == 'M' && seq.Len() < 64 {
					event.mouse = parseWorkspaceMouse(seq.String())
				}
				break
			}
			if event.key == 0 && event.mouse == nil {
				continue
			}
		}
		select {
		case keys <- event:
		case <-ctx.Done():
			return
		}
	}
}
