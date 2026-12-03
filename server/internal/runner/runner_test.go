//go:build unix

package runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPipelineChecksAParagraphWithAWaitingProcess(t *testing.T) {
	fixture, err := filepath.Abs("../../testdata/claude-check-one.jsonl")
	if err != nil {
		t.Fatalf("fixture path: %v", err)
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "claude")
	script := "#!/bin/sh\nIFS= read -r line\ncat \"" + fixture + "\"\nwhile IFS= read -r line; do :; done\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	pipeline, err := New(Options{Binary: stub, Model: "haiku", Dir: dir, Env: []string{"PATH=/usr/bin:/bin"}, ChecksPerHour: 10, Warm: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { pipeline.Run(ctx); close(stopped) }()
	defer func() { cancel(); <-stopped }()

	paragraph := "Oi pessoal, segue em anexo o relatorio que agente discutiu na reunião de ontem, qualquer duvida me avisem."
	result, err := pipeline.Service.Check(context.Background(), []string{paragraph}, "pt-BR")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	var found []string
	for _, issue := range result[0].Issues {
		found = append(found, issue.Original+">"+issue.Suggestion)
	}
	want := []string{"relatorio>relatório", "agente>a gente", "duvida>dúvida"}
	if len(found) != len(want) {
		t.Fatalf("issues %v, want %v", found, want)
	}
	for i := range want {
		if found[i] != want[i] {
			t.Fatalf("issues %v, want %v", found, want)
		}
	}
}
