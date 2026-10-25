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
  const chaves = () => invalidadas.mock.calls.map(([filtro]) => filtro?.queryKey);
  return { hook, fonte, chaves };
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
    fonte.avisar(JSON.stringify({ tipo: "mensagem.criada.v1", conversaId: "c-maria" }));
    expect(chaves()).toEqual([
      ["conversas", "lista"],
      ["conversas", "contagem"],
      ["conversas", "item", "c-maria"],
    ]);
  });

  it.each([
    ["texto que não é JSON", "{quebrado"],
    ["JSON que não é objeto", "42"],
    ["null", "null"],
    ["sem conversaId", JSON.stringify({ tipo: "mensagem.criada.v1" })],
    ["conversaId que não é texto", JSON.stringify({ tipo: "x", conversaId: 7 })],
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

describe("useTempoReal sem EventSource", () => {
  it("não faz nada", () => {
    vi.stubGlobal("EventSource", undefined);
    const queryClient = new QueryClient();
    const embrulho = ({ children }: { children: ReactNode }) =>
      createElement(QueryClientProvider, { client: queryClient }, children);
    expect(() => renderHook(useTempoReal, { wrapper: embrulho }).unmount()).not.toThrow();
    vi.unstubAllGlobals();
  });
});
