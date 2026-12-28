package desktop

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// GUIEvent is one JSON event line emitted by the GUI process.
type GUIEvent struct {
	Event string `json:"event"`
	Count int    `json:"count,omitempty"`
}

// GUIProcess supervises at most one GUI child process.
type GUIProcess struct {
	mu       sync.Mutex
	writeMu  sync.Mutex
	exe      string
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	stopping bool
	onEvent  func(GUIEvent)
	onLog    func(string)
}

// NewGUIProcess creates a supervisor for the GUI child executable.
func NewGUIProcess(exe string, onEvent func(GUIEvent), onLog func(string)) *GUIProcess {
	return &GUIProcess{exe: exe, onEvent: onEvent, onLog: onLog}
}

// Open launches the GUI or focuses it when already running.
func (p *GUIProcess) Open() {
	go p.activate()
}

func (p *GUIProcess) activate() {
	if p.Running() {
		if err := p.Send("focus"); err != nil {
			log.Printf("focus GUI: %v", err)
		}

		return
	}
	p.launch()
}

// Running reports whether a GUI child process is active.
func (p *GUIProcess) Running() bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.cmd != nil
}

func (p *GUIProcess) launch() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd != nil {
		return
	}
	exe := p.exe
	if strings.TrimSpace(exe) == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			log.Printf("locate executable: %v", err)

			return
		}
	}
	cmd := exec.CommandContext(context.Background(), exe, GUIFlag)
	cmd.Env = append(os.Environ(), "STEWARD_TRAY=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		log.Printf("create GUI stdin: %v", err)

		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Printf("create GUI stdout: %v", err)

		return
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Printf("start GUI: %v", err)

		return
	}
	p.cmd = cmd
	p.stdin = stdin
	p.stopping = false
	go p.readOutput(stdout)
	go p.wait(cmd)
}

// Send writes one newline-delimited command to the GUI process.
func (p *GUIProcess) Send(command string) error {
	p.mu.Lock()
	stdin := p.stdin
	p.mu.Unlock()
	if stdin == nil {
		return errors.New("GUI is not running")
	}
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	_, err := io.WriteString(stdin, command+"\n")

	return err
}

func (p *GUIProcess) readOutput(stdout io.Reader) {
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var event GUIEvent
		if strings.HasPrefix(line, "{") && json.Unmarshal([]byte(line), &event) == nil && event.Event != "" {
			if p.onEvent != nil {
				p.onEvent(event)
			}

			continue
		}
		if p.onLog != nil {
			p.onLog(line)
		}
	}
}

func (p *GUIProcess) wait(cmd *exec.Cmd) {
	err := cmd.Wait()
	p.mu.Lock()
	stopping := p.stopping
	if p.cmd == cmd {
		p.cmd = nil
		p.stdin = nil
		p.stopping = false
	}
	p.mu.Unlock()
	if err != nil && !stopping {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() != 0 {
			log.Printf("GUI process exited: %v", err)
		}
	}
}

// Stop terminates the GUI child process if running.
func (p *GUIProcess) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd != nil {
		p.stopping = true
		//nolint:errcheck // best-effort termination on shutdown
		_ = p.cmd.Process.Kill()
	}
}
