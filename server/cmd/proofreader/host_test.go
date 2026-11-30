package main

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"proofreader/internal/install"
)

var binaries struct {
	host, claude string
}

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "proofreader-host-test-")
	if err != nil {
		panic(err)
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	binaries.host = filepath.Join(dir, "proofreader"+suffix)
	binaries.claude = filepath.Join(dir, "claude"+suffix)
	for target, pkg := range map[string]string{binaries.host: "proofreader/cmd/proofreader", binaries.claude: "proofreader/internal/fakeclaude"} {
		build := exec.Command("go", "build", "-ldflags", "-X main.version=test", "-o", target, pkg)
		build.Stdout, build.Stderr = os.Stdout, os.Stderr
		if err := build.Run(); err != nil {
			panic("build " + pkg + ": " + err.Error())
		}
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type browser struct {
	t    *testing.T
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  io.Reader
	pids string
}

func openHost(t *testing.T) *browser {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	layout, err := install.DefaultLayout()
	if err != nil {
		t.Fatalf("layout: %v", err)
	}
	if err := layout.SaveConfig(install.Config{Claude: binaries.claude}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	testdata, err := filepath.Abs("../../testdata")
	if err != nil {
		t.Fatalf("testdata: %v", err)
	}
	pids := filepath.Join(home, "pids")
	t.Setenv("FAKE_CLAUDE_STATUS", filepath.Join(testdata, "claude-auth-status-subscription.json"))
	t.Setenv("FAKE_CLAUDE_STREAM", filepath.Join(testdata, "claude-check-one.jsonl"))
	t.Setenv("FAKE_CLAUDE_PIDS", pids)
	cmd := exec.Command(binaries.host, "chrome-extension://"+install.ExtensionIDs[0]+"/")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin: %v", err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the host: %v", err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	return &browser{t: t, cmd: cmd, in: in, out: out, pids: pids}
}

func (b *browser) send(message map[string]any) {
	b.t.Helper()
	data, _ := json.Marshal(message)
	frame := make([]byte, 4+len(data))
	binary.NativeEndian.PutUint32(frame, uint32(len(data)))
	copy(frame[4:], data)
	if _, err := b.in.Write(frame); err != nil {
		b.t.Fatalf("send: %v", err)
	}
}

func (b *browser) receive() map[string]any {
	b.t.Helper()
	got := make(chan map[string]any, 1)
	go func() {
		var size [4]byte
		if _, err := io.ReadFull(b.out, size[:]); err != nil {
			got <- nil
			return
		}
		data := make([]byte, binary.NativeEndian.Uint32(size[:]))
		if _, err := io.ReadFull(b.out, data); err != nil {
			got <- nil
			return
		}
		var reply map[string]any
		_ = json.Unmarshal(data, &reply)
		got <- reply
	}()
	select {
	case reply := <-got:
		if reply == nil {
			b.t.Fatal("the host closed its output")
		}
		return reply
	case <-time.After(20 * time.Second):
		b.t.Fatal("the host did not answer")
		return nil
	}
}

func (b *browser) claudes() []int {
	data, _ := os.ReadFile(b.pids)
	var pids []int
	for _, line := range strings.Fields(string(data)) {
		if pid, err := strconv.Atoi(line); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}

func (b *browser) waitForClaudes(n int) {
	b.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); len(b.claudes()) < n; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			b.t.Fatalf("the host started %d claude processes, want at least %d", len(b.claudes()), n)
		}
	}
}

func (b *browser) expectNoClaudeLeft() {
	b.t.Helper()
	for _, pid := range b.claudes() {
		for deadline := time.Now().Add(5 * time.Second); processAlive(pid); time.Sleep(20 * time.Millisecond) {
			if time.Now().After(deadline) {
				b.t.Fatalf("claude process %d is still running", pid)
			}
		}
	}
}

func TestHostAnswersTheExtensionAndLeavesNothingRunning(t *testing.T) {
	b := openHost(t)
	b.send(map[string]any{"id": "s1", "type": "status"})
	status := b.receive()
	login, _ := status["status"].(map[string]any)["login"].(map[string]any)
	if status["ok"] != true || login["authMethod"] != "claude.ai" || status["status"].(map[string]any)["version"] != "test" {
		t.Fatalf("status reply = %v", status)
	}

	paragraph := "Oi pessoal, segue em anexo o relatorio que agente discutiu na reunião de ontem, qualquer duvida me avisem."
	b.send(map[string]any{"id": "c1", "type": "check", "paragraphs": []string{paragraph}, "locale": "pt-BR"})
	reply := b.receive()
	if reply["id"] != "c1" || reply["ok"] != true {
		t.Fatalf("check reply = %v", reply)
	}
	issues := reply["paragraphs"].([]any)[0].(map[string]any)["issues"].([]any)
	if len(issues) != 3 || issues[0].(map[string]any)["suggestion"] != "relatório" {
		t.Fatalf("issues = %v, want the three of the captured turn", issues)
	}
	b.waitForClaudes(2)

	if err := b.in.Close(); err != nil {
		t.Fatalf("close stdin: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- b.cmd.Wait() }()
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("the host exited with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the host did not exit after the browser closed its pipe")
	}
	b.expectNoClaudeLeft()
}

func TestClaudeDiesWhenTheBrowserKillsTheHost(t *testing.T) {
	b := openHost(t)
	b.waitForClaudes(1)
	if err := b.cmd.Process.Kill(); err != nil {
		t.Fatalf("kill the host: %v", err)
	}
	_ = b.cmd.Wait()
	b.expectNoClaudeLeft()
}
