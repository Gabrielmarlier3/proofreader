//go:build live

package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"proofreader/internal/antigravity"
	"proofreader/internal/backend"
	"proofreader/internal/check"
	"proofreader/internal/codex"
)

type known struct {
	original, suggestion string
}

var sentences = []struct {
	text   string
	errors []known
}{
	{"antei uns 7 km no minimo", []known{{"antei", "andei"}, {"minimo", "mínimo"}}},
	{"Ontem a gente fomos no mercado mais ninguem tava la.", []known{{"fomos", "foi"}, {"mais", "mas"}, {"ninguem", "ninguém"}, {"la", "lá"}}},
	{"Eu precisava compra arroz e oleo pra semana.", []known{{"compra", "comprar"}, {"oleo", "óleo"}}},
	{"Fiquei muito chatiado por que a loja ja estava fechada.", []known{{"chatiado", "chateado"}, {"por que", "porque"}, {"ja", "já"}}},
	{"Vou a praia amanha com meus amigos.", []known{{"a praia", "à praia"}, {"amanha", "amanhã"}}},
	{"Faziam dois anos que eu nao via ela.", []known{{"Faziam", "Fazia"}, {"nao", "não"}}},
	{"Me empresta seu carregador? O meu quebro.", []known{{"quebro", "quebrou"}}},
	{"A reunião foi adiada porisso não fui.", []known{{"porisso", "por isso"}}},
	{"Eles tem que entregar o relatorio hoje.", []known{{"tem", "têm"}, {"relatorio", "relatório"}}},
	{"Houveram muitos problemas na viagem.", []known{{"Houveram", "Houve"}}},
	{"Obrigado pela ajuda, vc é demais.", nil},
	{"Ontem eu fui ao cinema com a minha irmã e gostamos muito do filme.", nil},
	{"Eu acho que agente devia sair mais cedo hoje.", []known{{"agente", "a gente"}}},
	{"Prescisamos resolver isso logo.", []known{{"Prescisamos", "Precisamos"}}},
	{"Estou meio cançado depois do treino.", []known{{"cançado", "cansado"}}},
	{"Comprei pão, leite e café na padaria da esquina.", nil},
	{"Vamos nos encontar amanhã no shopping.", []known{{"encontar", "encontrar"}}},
	{"Ele disse que viria mais nao veio.", []known{{"mais", "mas"}, {"nao", "não"}}},
	{"Ainda bem que deu certo, fiquei aliviado.", nil},
	{"Precisamos de mais tempo para terminar o projeto.", nil},
	{"Esse é o motivo porque eu sai cedo.", []known{{"porque", "por que"}, {"sai", "saí"}}},
	{"Vou chegar as 8h na sua casa.", []known{{"as 8h", "às 8h"}}},
	{"Eu estava muito ancioso para a viagem.", []known{{"ancioso", "ansioso"}}},
	{"Ele chegou atrazado na aula de novo.", []known{{"atrazado", "atrasado"}}},
	{"Seje feliz e aproveite o dia.", []known{{"Seje", "Seja"}}},
	{"Eu concerteza vou na festa.", []known{{"concerteza", "com certeza"}}},
	{"Fazem três dias que estou doente.", []known{{"Fazem", "Faz"}}},
	{"O jogo foi otimo, vc viu?", []known{{"otimo", "ótimo"}}},
	{"Their going to the park tomorrow.", []known{{"Their", "They're"}}},
	{"I will call you later tonight.", nil},
	{"Tô indo pra casa agora, blz?", nil},
	{"Meu celular ta sem bateria.", []known{{"ta", "tá"}}},
	{"Comprei duas pizza pra janta de hoje.", []known{{"pizza", "pizzas"}}},
	{"Vou te esperar na frente do predio.", []known{{"predio", "prédio"}}},
	{"Para mim fazer isso preciso de ajuda.", []known{{"mim", "eu"}}},
	{"Ninguém sabe onde ela mora agora.", nil},
}

func liveOptions(t *testing.T) Options {
	t.Helper()
	if os.Getenv("LIVE_AI_BACKEND") == backend.Antigravity {
		binary := os.Getenv("LIVE_AGY_BINARY")
		if binary == "" {
			t.Fatal("LIVE_AGY_BINARY is required, and LIVE_AGY_MODEL may name a model")
		}
		return Options{Backend: backend.Antigravity, Binary: binary, Model: os.Getenv("LIVE_AGY_MODEL"), Dir: t.TempDir(), Env: antigravity.SessionEnv(os.Environ()), ChecksPerHour: 1000, Warm: 1}
	}
	if os.Getenv("LIVE_AI_BACKEND") == backend.Codex {
		binary, model := os.Getenv("LIVE_CODEX_BINARY"), os.Getenv("LIVE_CODEX_MODEL")
		if binary == "" || model == "" {
			t.Fatal("LIVE_CODEX_BINARY and LIVE_CODEX_MODEL are required")
		}
		return Options{Backend: backend.Codex, Binary: binary, Model: model, Dir: t.TempDir(), Env: codex.SessionEnv(os.Environ()), ChecksPerHour: 1000}
	}
	binary, model, home, login := os.Getenv("LIVE_CLAUDE_BINARY"), os.Getenv("LIVE_CLAUDE_MODEL"), os.Getenv("LIVE_CLAUDE_HOME"), os.Getenv("LIVE_CLAUDE_CONFIG_DIR")
	if binary == "" || model == "" || home == "" || login == "" {
		t.Fatal("LIVE_CLAUDE_BINARY, LIVE_CLAUDE_MODEL, LIVE_CLAUDE_HOME and LIVE_CLAUDE_CONFIG_DIR are required")
	}
	work := filepath.Join(home, "work")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatalf("create working directory: %v", err)
	}
	env := []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + home, "SHELL=/bin/sh", "CLAUDE_CONFIG_DIR=" + login, "DISABLE_AUTOUPDATER=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1", "CLAUDE_CODE_DISABLE_CLAUDE_MDS=1"}
	return Options{Binary: binary, Model: model, Dir: work, Env: env, ChecksPerHour: 1000, Warm: 1}
}

func caught(want known, issues []check.Issue) bool {
	for _, issue := range issues {
		if strings.Contains(strings.ToLower(issue.Original), strings.ToLower(want.original)) && strings.Contains(strings.ToLower(issue.Suggestion), strings.ToLower(want.suggestion)) {
			return true
		}
	}
	return false
}

func TestLiveFindsTheKnownErrorsAndLeavesCorrectSentencesAlone(t *testing.T) {
	r, err := New(liveOptions(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go r.Run(ctx)

	found := make([][]check.Issue, len(sentences))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 3)
	started := time.Now()
	for at := 0; at < len(sentences); at += 2 {
		wg.Add(1)
		go func(at int) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			end := min(at+2, len(sentences))
			texts := make([]string, 0, 2)
			for _, s := range sentences[at:end] {
				texts = append(texts, s.text)
			}
			checkCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
			defer cancel()
			paragraphs, err := r.Service.Check(checkCtx, texts, "pt-BR")
			if err != nil {
				t.Errorf("check %q: %v", texts, err)
				return
			}
			for i, p := range paragraphs {
				found[at+i] = p.Issues
			}
		}(at)
	}
	wg.Wait()

	total, hits := 0, 0
	for i, s := range sentences {
		if s.errors == nil && len(found[i]) > 0 {
			t.Errorf("flagged a correct sentence %q: %+v", s.text, found[i])
		}
		for _, want := range s.errors {
			total++
			if caught(want, found[i]) {
				hits++
			} else {
				t.Logf("missed %q -> %q in %q, got %+v", want.original, want.suggestion, s.text, found[i])
			}
		}
	}
	t.Logf("%s caught %d of %d known errors in %s", os.Getenv("LIVE_CLAUDE_MODEL"), hits, total, time.Since(started).Round(time.Second))
	if hits*100 < total*95 {
		t.Errorf("caught %d of %d known errors, below 95%%", hits, total)
	}
}
