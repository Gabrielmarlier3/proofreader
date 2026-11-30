import { describe, expect, it } from "vitest";
import { afterApply, around, ignoreKey, locate, narrow, openUnit, pickLines, splitLines, splitSentences, wordOf, worthChecking } from "../src/content/paragraphs";
import type { Issue } from "../src/shared/types";

const issue = (start: number, end: number, original: string, suggestion: string): Issue => ({
  start, end, original, suggestion, kind: "spelling", reason: "r",
});

describe("splitLines", () => {
  it("keeps the offset of each line in the whole text", () => {
    expect(splitLines("Oi\n\nTudo bem?")).toEqual([
      { text: "Oi", start: 0 },
      { text: "", start: 3 },
      { text: "Tudo bem?", start: 4 },
    ]);
  });
});

describe("worthChecking", () => {
  it("skips lines without words and lines over the server limit", () => {
    expect(worthChecking("Eu vou")).toBe(true);
    expect(worthChecking("  ")).toBe(false);
    expect(worthChecking("123 456")).toBe(false);
    expect(worthChecking(":) :)")).toBe(false);
    expect(worthChecking("a".repeat(2001))).toBe(false);
  });
});

describe("pickLines", () => {
  const lines = splitLines("Primeira linha aqui\nSegunda linha aqui\nTerceira linha aqui");

  it("starts with the line under the caret and leaves out known lines", () => {
    expect(pickLines(lines, 45, () => false)).toEqual(["Terceira linha aqui", "Segunda linha aqui"]);
    expect(pickLines(lines, 45, (line) => line.startsWith("Terceira") || line.startsWith("Segunda"))).toEqual(["Primeira linha aqui"]);
    expect(pickLines(lines, 0, (line) => line.startsWith("Segunda"))).toEqual(["Primeira linha aqui", "Terceira linha aqui"]);
  });

  it("sends a repeated line once", () => {
    expect(pickLines(splitLines("Mesma frase aqui\nMesma frase aqui"), null, () => false)).toEqual(["Mesma frase aqui"]);
  });

  it("stops at two sentences or 1500 characters per request, but always takes one", () => {
    const many = splitLines(Array.from({ length: 12 }, (_, i) => `Linha número ${i}`).join("\n"));
    expect(pickLines(many, null, () => false)).toHaveLength(2);
    const long = splitLines(["a".repeat(1400), "b".repeat(1400)].map((t) => `Palavra ${t}`).join("\n"));
    expect(pickLines(long, null, () => false)).toHaveLength(1);
    expect(pickLines(splitLines(`Texto ${"c".repeat(1900)}`), null, () => false)).toHaveLength(1);
  });
});

describe("locate", () => {
  it("places the issues of each line in the whole text and drops ignored or stale ones", () => {
    const text = "Tudo certo\nEu vou amanha com os menino.";
    const results = new Map([
      ["Eu vou amanha com os menino.", [issue(7, 13, "amanha", "amanhã"), issue(18, 27, "os menino", "os meninos"), issue(0, 2, "XX", "Eu")]],
    ]);
    const ignored = new Set([ignoreKey("Eu vou amanha com os menino.", { start: 18, original: "os menino" })]);
    const located = locate(splitLines(text), results, ignored);
    expect(located.map((l) => [l.at, l.until, l.original])).toEqual([[18, 24, "amanha"]]);
    expect(text.slice(located[0]!.at, located[0]!.until)).toBe("amanha");
  });
});

describe("the dictionary", () => {
  it("offers a spelling issue of one word, without the punctuation around it", () => {
    expect(wordOf({ kind: "spelling", original: "Tadashi," })).toBe("Tadashi");
    expect(wordOf({ kind: "spelling", original: "funcionarios ate" })).toBeNull();
    expect(wordOf({ kind: "grammar", original: "mais" })).toBeNull();
    expect(wordOf({ kind: "spelling", original: "..." })).toBeNull();
  });

  it("hides the spelling issues of its words in any case", () => {
    const line = "O Tadashi fez o deploy, mais tarde.";
    const results = new Map([[line, [issue(2, 9, "Tadashi", "Tadeu"), issue(16, 23, "deploy,", "depósito,"), { ...issue(24, 28, "mais", "mas"), kind: "grammar" as const }]]]);
    const located = locate(splitLines(line), results, new Set(), new Set(["tadashi", "deploy", "mais"]));
    expect(located.map((l) => l.original)).toEqual(["mais"]);
  });
});

describe("afterApply", () => {
  it("rewrites the line and shifts the issues that come after the applied one", () => {
    const line = "Eu vou amanha com os menino.";
    const issues = [issue(7, 13, "amanha", "amanhã"), issue(18, 27, "os menino", "os meninos")];
    const next = afterApply(line, issues, issues[0]!);
    expect(next.line).toBe("Eu vou amanhã com os menino.");
    expect(next.issues).toEqual([issue(18, 27, "os menino", "os meninos")]);
    const longer = afterApply(next.line, next.issues, next.issues[0]!);
    expect(longer.line).toBe("Eu vou amanhã com os meninos.");
    expect(longer.issues).toEqual([]);
  });

  it("moves later issues by the change in length", () => {
    const line = "o que agente viu ontem pao";
    const issues = [issue(6, 12, "agente", "a gente"), issue(23, 26, "pao", "pão")];
    const next = afterApply(line, issues, issues[0]!);
    expect(next.line).toBe("o que a gente viu ontem pao");
    expect(next.issues).toEqual([issue(24, 27, "pao", "pão")]);
    expect(next.line.slice(24, 27)).toBe("pao");
    const shorter = [issue(3, 5, ",,", ","), issue(9, 14, "texto", "Texto")];
    const removal = afterApply("fim,, do texto", shorter, shorter[0]!);
    expect(removal.line).toBe("fim, do texto");
    expect(removal.issues).toEqual([issue(8, 13, "texto", "Texto")]);
  });
});

describe("narrow", () => {
  it("keeps only the words that change", () => {
    const line = "Ontem a gente voltamos pra casa";
    const wide = issue(6, 22, "a gente voltamos", "a gente voltou");
    const narrowed = narrow(wide);
    expect(narrowed).toMatchObject({ start: 14, end: 22, original: "voltamos", suggestion: "voltou" });
    expect(line.slice(narrowed.start, narrowed.end)).toBe(narrowed.original);
    expect(narrow(issue(0, 15, "os dados estava", "os dados estavam"))).toMatchObject({ start: 9, end: 15, original: "estava", suggestion: "estavam" });
    expect(narrow(issue(0, 14, "o menino feliz", "os meninos feliz"))).toMatchObject({ start: 0, end: 8, original: "o menino", suggestion: "os meninos" });
  });

  it("leaves alone an issue whose words all change or that only adds words", () => {
    const whole = issue(0, 27, "por que eu precisava compra", "porque eu precisava comprar");
    expect(narrow(whole)).toBe(whole);
    const punctuation = issue(2, 12, "relatório,", "relatório");
    expect(narrow(punctuation)).toBe(punctuation);
    expect(narrow(issue(0, 6, "a casa", "a nova casa"))).toMatchObject({ start: 2, end: 6, original: "casa", suggestion: "nova casa" });
  });
});

describe("around", () => {
  it("shows up to three words on each side, with an ellipsis where the line goes on", () => {
    const line = "Ontem eu fui no mercado com a minha irmã, mais quando agente chegou lá já estava fechado.";
    const at = line.indexOf("mais");
    expect(around(line, at, at + 4)).toEqual({ before: "…a minha irmã, ", after: " quando agente chegou…" });
    expect(around("Fazem três semanas", 0, 5)).toEqual({ before: "", after: " três semanas" });
    expect(around("o serviço estava pessimo.", 17, 24)).toEqual({ before: "o serviço estava ", after: "." });
  });
});

describe("splitSentences", () => {
  it("splits each line in sentences with their offsets in the whole text", () => {
    const text = "Linha sem ponto final\n  Eu vou na praia amanha.  Depois a gente voltamos";
    const units = splitSentences(text);
    expect(units).toEqual([
      { text: "Linha sem ponto final", start: 0, closed: false },
      { text: "Eu vou na praia amanha.", start: 24, closed: true },
      { text: "Depois a gente voltamos", start: 49, closed: false },
    ]);
    for (const unit of units) expect(text.slice(unit.start, unit.start + unit.text.length)).toBe(unit.text);
  });

  it("keeps a title, a short sentence and a quote with the sentence they belong to", () => {
    expect(splitSentences("O Sr. Silva chegou às 3.5 h. Tudo bem com você?").map((u) => u.text)).toEqual(["O Sr. Silva chegou às 3.5 h.", "Tudo bem com você?"]);
    expect(splitSentences("Oi!!! Tudo bem por aí? Sim.")).toEqual([
      { text: "Oi!!! Tudo bem por aí?", start: 0, closed: true },
      { text: "Sim.", start: 23, closed: false },
    ]);
    expect(splitSentences('Ele disse: "Vou amanhã cedo." E foi embora!').map((u) => [u.text, u.closed])).toEqual([['Ele disse: "Vou amanhã cedo."', true], ["E foi embora!", true]]);
    expect(splitSentences("Falei com o Dr.").at(-1)!.closed).toBe(false);
  });

  it("places the issues of each sentence in the whole text", () => {
    const text = "Tudo certo por aqui. Eu vou amanha com os menino.";
    const results = new Map([["Eu vou amanha com os menino.", [issue(7, 13, "amanha", "amanhã")]]]);
    const [located] = locate(splitSentences(text), results, new Set());
    expect(text.slice(located!.at, located!.until)).toBe("amanha");
  });
});

describe("openUnit", () => {
  const units = splitSentences("Eu vou na praia amanha. Depois a gente voltamos");

  it("holds back the sentence being typed, but not one just finished", () => {
    expect(openUnit(units, 47)?.text).toBe("Depois a gente voltamos");
    expect(openUnit(units, 30)?.text).toBe("Depois a gente voltamos");
    expect(openUnit(units, 23)).toBeNull();
    expect(openUnit(units, 10)?.text).toBe("Eu vou na praia amanha.");
    expect(openUnit(units, null)).toBeNull();
  });

  it("lets pickLines send the finished sentence while the open one waits", () => {
    const held = openUnit(units, 47);
    expect(pickLines(units, 47, () => false, held)).toEqual(["Eu vou na praia amanha."]);
    expect(pickLines(units, 47, () => false)).toEqual(["Depois a gente voltamos", "Eu vou na praia amanha."]);
  });
});
