import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook } from "@testing-library/react";
import { createElement, type ReactNode } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { useTempoReal } from "./tempo-real";

class EventSourceFalso {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSED = 2;
  static abertos: EventSourceFalso[] = [];

  readyState = EventSourceFalso.CONNECTING;
  fechado = false;
  onmessage: ((evento: MessageEvent) => void) | null = null;
  onopen: (() => void) | null = null;
  onerror: (() => void) | null = null;

  readonly url: string;

  constructor(url: string) {
    this.url = url;
    EventSourceFalso.abertos.push(this);
  }

  close() {
    this.fechado = true;
    this.readyState = EventSourceFalso.CLOSED;
  }

  abrir() {
    this.readyState = EventSourceFalso.OPEN;
    this.onopen?.();
  }

  cair(estado: number) {
    this.readyState = estado;
    this.onerror?.();
  }

  avisar(dado: string) {
    this.onmessage?.(new MessageEvent("message", { data: dado }));
  }
}

function montar() {
  const queryClient = new QueryClient();
  const invalidadas = vi.spyOn(queryClient, "invalidateQueries");
  const embrulho = ({ children }: { children: ReactNode }) =>
    createElement(QueryClientProvider, { client: queryClient }, children);
  const hook = renderHook(useTempoReal, { wrapper: embrulho });
  const fonte = EventSourceFalso.abertos[0];
  if (!fonte) throw new Error("nenhum EventSource aberto");
  const chaves = () =>
    invalidadas.mock.calls.map(([filtro]) => filtro?.queryKey);
  return { hook, fonte, chaves, queryClient };
}

describe("useTempoReal", () => {
  beforeEach(() => {
    EventSourceFalso.abertos = [];
    vi.stubGlobal("EventSource", EventSourceFalso);
  });
  afterEach(() => vi.unstubAllGlobals());

  it("abre um único stream em /v1/eventos e fecha ao desmontar", () => {
    const { hook, fonte } = montar();
    expect(EventSourceFalso.abertos).toHaveLength(1);
    expect(fonte.url).toBe("/v1/eventos");
    hook.unmount();
    expect(fonte.fechado).toBe(true);
  });

  it("aviso válido relê lista, contagem e a conversa do aviso", () => {
    const { fonte, chaves } = montar();
    fonte.abrir();
    fonte.avisar(
      JSON.stringify({ tipo: "mensagem.criada.v1", conversaId: "c-maria" }),
    );
    expect(chaves()).toEqual([
      ["conversas", "lista"],
      ["conversas", "contagem"],
      ["conversas", "item", "c-maria"],
    ]);
  });

  it("aviso do chat relê o chat e deixa a caixa quieta", () => {
    const { fonte, chaves } = montar();
    fonte.abrir();
    fonte.avisar(JSON.stringify({ tipo: "chat.mensagem", conversaId: "c-1" }));
    fonte.avisar(JSON.stringify({ tipo: "chat.conversa", conversaId: "c-1" }));
    expect(chaves()).toEqual([["chat"], ["chat"]]);
  });

  it("chat.digitando marca quem digita na conversa, sem reler nada", () => {
    const { fonte, chaves, queryClient } = montar();
    fonte.abrir();
    fonte.avisar(
      JSON.stringify({
        tipo: "chat.digitando",
        conversaId: "c-1",
        usuarioId: "u-ana",
      }),
    );
    expect(chaves()).toEqual([]);
    expect(queryClient.getQueryData(["chat", "digitando", "c-1"])).toEqual({
      "u-ana": expect.any(Number),
    });
  });

  it("chat.presenca, sem conversaId, relê só quem está online", () => {
    const { fonte, chaves } = montar();
    fonte.abrir();
    fonte.avisar(JSON.stringify({ tipo: "chat.presenca", usuarioId: "u-ana" }));
    expect(chaves()).toEqual([["chat", "online"]]);
  });

  it("movimentação nova relê o painel e a lista, sem abrir outra conexão", () => {
    const { fonte, chaves } = montar();
    fonte.abrir();
    fonte.avisar(
      JSON.stringify({ tipo: "movimentacao.recebida.v1", conversaId: null }),
    );
    expect(chaves()).toEqual([["processos"], ["movimentacoes"]]);
    expect(EventSourceFalso.abertos).toHaveLength(1);
  });

  it.each([
    ["texto que não é JSON", "{quebrado"],
    ["JSON que não é objeto", "42"],
    ["null", "null"],
    ["sem conversaId", JSON.stringify({ tipo: "mensagem.criada.v1" })],
    [
      "conversaId que não é texto",
      JSON.stringify({ tipo: "x", conversaId: 7 }),
    ],
  ])("descarta %s sem reler nada", (_caso, dado) => {
    const { fonte, chaves } = montar();
    fonte.abrir();
    expect(() => fonte.avisar(dado)).not.toThrow();
    expect(chaves()).toEqual([]);
  });

  it("a primeira abertura não relê; reabrir depois de erro relê tudo", () => {
    const { fonte, chaves } = montar();
    fonte.abrir();
    expect(chaves()).toEqual([]);
    fonte.cair(EventSourceFalso.CONNECTING);
    expect(chaves()).toEqual([]);
    fonte.abrir();
    expect(chaves()).toEqual([["conversas"]]);
  });

  it("stream fechado pelo servidor relê tudo, para o REST levar ao login", () => {
    const { fonte, chaves } = montar();
    fonte.cair(EventSourceFalso.CLOSED);
    expect(chaves()).toEqual([["conversas"]]);
  });
});

describe("useTempoReal reabre o stream fechado", () => {
  function ultima(): EventSourceFalso {
    const fonte = EventSourceFalso.abertos.at(-1);
    if (!fonte) throw new Error("nenhum EventSource aberto");
    return fonte;
  }

  beforeEach(() => {
    EventSourceFalso.abertos = [];
    vi.stubGlobal("EventSource", EventSourceFalso);
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("abre uma fonte nova depois da espera sorteada entre 2 e 8 s", () => {
    vi.spyOn(Math, "random").mockReturnValue(0.5);
    const { fonte } = montar();
    fonte.cair(EventSourceFalso.CLOSED);
    vi.advanceTimersByTime(4_999);
    expect(EventSourceFalso.abertos).toHaveLength(1);
    vi.advanceTimersByTime(1);
    expect(EventSourceFalso.abertos).toHaveLength(2);
    expect(ultima().url).toBe("/v1/eventos");
  });

  it("queda que o navegador reconecta sozinho não abre fonte nova", () => {
    const { fonte } = montar();
    fonte.cair(EventSourceFalso.CONNECTING);
    vi.advanceTimersByTime(60_000);
    expect(EventSourceFalso.abertos).toHaveLength(1);
  });

  it("a espera dobra até 60 s e volta ao início quando abre", () => {
    vi.spyOn(Math, "random").mockReturnValue(0);
    montar();
    for (const espera of [
      2_000, 4_000, 8_000, 16_000, 32_000, 60_000, 60_000,
    ]) {
      const abertas = EventSourceFalso.abertos.length;
      ultima().cair(EventSourceFalso.CLOSED);
      vi.advanceTimersByTime(espera - 1);
      expect(EventSourceFalso.abertos).toHaveLength(abertas);
      vi.advanceTimersByTime(1);
      expect(EventSourceFalso.abertos).toHaveLength(abertas + 1);
    }
    ultima().abrir();
    const abertas = EventSourceFalso.abertos.length;
    ultima().cair(EventSourceFalso.CLOSED);
    vi.advanceTimersByTime(2_000);
    expect(EventSourceFalso.abertos).toHaveLength(abertas + 1);
  });

  it("relê tudo ao fechar e de novo ao reabrir", () => {
    vi.spyOn(Math, "random").mockReturnValue(0);
    const { fonte, chaves } = montar();
    fonte.cair(EventSourceFalso.CLOSED);
    vi.advanceTimersByTime(2_000);
    ultima().abrir();
    expect(chaves()).toEqual([["conversas"], ["conversas"]]);
  });

  it("desmontar com a espera correndo não reabre", () => {
    const { hook, fonte } = montar();
    fonte.cair(EventSourceFalso.CLOSED);
    hook.unmount();
    vi.advanceTimersByTime(60_000);
    expect(EventSourceFalso.abertos).toHaveLength(1);
  });

  it("desmontar depois de reabrir fecha a fonte atual, uma só por aba", () => {
    vi.spyOn(Math, "random").mockReturnValue(0);
    const { hook, fonte } = montar();
    fonte.cair(EventSourceFalso.CLOSED);
    vi.advanceTimersByTime(2_000);
    const nova = ultima();
    expect(nova).not.toBe(fonte);
    const vivas = EventSourceFalso.abertos.filter(
      (f) => f.readyState !== EventSourceFalso.CLOSED,
    );
    expect(vivas).toEqual([nova]);
    hook.unmount();
    expect(nova.fechado).toBe(true);
  });
});

describe("useTempoReal sem EventSource", () => {
  it("não faz nada", () => {
    vi.stubGlobal("EventSource", undefined);
    const queryClient = new QueryClient();
    const embrulho = ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children);
    expect(() =>
      renderHook(useTempoReal, { wrapper: embrulho }).unmount(),
    ).not.toThrow();
    vi.unstubAllGlobals();
  });
});

describe("useTempoReal no ClickNM", () => {
  beforeEach(() => {
    EventSourceFalso.abertos = [];
    vi.stubGlobal("EventSource", EventSourceFalso);
  });
  afterEach(() => vi.unstubAllGlobals());

  it("mudança no ClickNM relê só as consultas do ClickNM", () => {
    const { fonte, chaves } = montar();
    fonte.abrir();
    fonte.avisar(
      JSON.stringify({
        tipo: "clicknm.mudou.v1",
        listaId: "l1",
        espacoId: "e1",
      }),
    );
    expect(chaves()).toEqual([["clicknm"]]);
  });
});
