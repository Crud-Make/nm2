import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { VersaoAgente } from "../api/agentes";
import { estadoInicial } from "../mocks/estado";
import { criarHandlersDoAgente } from "../mocks/handlers";
import { HistoricoDoPapel } from "./historico-do-papel";
import { VersaoDasInstrucoes } from "./versao-das-instrucoes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(no: ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

const versao = (numero: number, extra: Partial<VersaoAgente>): VersaoAgente => ({
  numero,
  status: "superada",
  instrucoes: "",
  palavras: [],
  criadaEm: "2026-10-01T12:00:00Z",
  vetosPorTipo: [],
  ...extra,
});

// a mais nova primeiro, como a API devolve
const VERSOES: VersaoAgente[] = [
  versao(2, {
    status: "publicada",
    instrucoes: "Cumprimente o cliente.\nPergunte o assunto com calma.\nNão prometa prazo.",
    palavras: ["audiência", "liminar"],
    publicadaEm: "2026-10-20T13:30:00Z",
    publicadaPor: "Pessoa de exemplo",
  }),
  versao(1, {
    instrucoes: "Cumprimente o cliente.\nPergunte o assunto.\nNão prometa prazo.",
    palavras: ["audiência"],
    publicadaEm: "2026-10-01T12:00:00Z",
  }),
];

// o atendimento com estas versões; o operador como num escritório novo
const papeisCom = (versoes: VersaoAgente[]) =>
  estadoInicial().map((p) => (p.papel === "atendimento" ? { ...p, versoes } : p));

function comVersoes() {
  servidor.use(...criarHandlersDoAgente({ papeis: papeisCom(VERSOES) }));
}

// devolve as linhas do histórico, a mais nova primeiro
async function abrirHistorico(): Promise<[HTMLElement, HTMLElement]> {
  montar(<HistoricoDoPapel papel="atendimento" admin={false} />);
  fireEvent.click(screen.getByRole("button", { name: "Ver histórico de versões" }));
  const [nova, primeira] = await screen.findAllByRole("listitem");
  if (nova === undefined || primeira === undefined) throw new Error("histórico sem duas versões");
  return [nova, primeira];
}

describe("Comparar com a anterior", () => {
  it("só aparece na versão que tem anterior no histórico", async () => {
    comVersoes();
    const [nova, primeira] = await abrirHistorico();
    expect(within(nova).queryByRole("button", { name: "Comparar com a anterior" })).toBeTruthy();
    expect(within(primeira).queryByRole("button", { name: "Comparar com a anterior" })).toBeNull();
  });

  it("mostra as linhas tiradas e acrescentadas nas instruções e nas palavras, com rótulo", async () => {
    comVersoes();
    const [nova] = await abrirHistorico();
    fireEvent.click(within(nova).getByRole("button", { name: "Comparar com a anterior" }));
    const antes = screen.getByRole("list", { name: "Instruções, Versão 1" });
    const depois = screen.getByRole("list", { name: "Instruções, Versão 2" });
    expect(antes.textContent).toContain("Tirada: Pergunte o assunto.");
    expect(antes.textContent).not.toContain("Acrescentada");
    expect(depois.textContent).toContain("Acrescentada: Pergunte o assunto com calma.");
    expect(depois.textContent).toContain("Não prometa prazo.");
    const palavras = screen.getByRole("list", { name: "Palavras do escritório, Versão 2" });
    expect(palavras.textContent).toContain("Acrescentada: liminar");
  });

  it("parte sem mudança diz isso em vez de repetir o texto", async () => {
    const iguais = VERSOES.map((v) => ({ ...v, palavras: ["audiência"] }));
    servidor.use(...criarHandlersDoAgente({ papeis: papeisCom(iguais) }));
    const [nova] = await abrirHistorico();
    fireEvent.click(within(nova).getByRole("button", { name: "Comparar com a anterior" }));
    expect(screen.getByText("Palavras do escritório: sem mudança.")).toBeTruthy();
  });
});

describe("VersaoDasInstrucoes", () => {
  it("abre o texto, o status, quem publicou e quando", async () => {
    comVersoes();
    montar(<VersaoDasInstrucoes papel="atendimento" numero={2} />);
    const bloco = await screen.findByRole("region", { name: "Versão 2 das instruções" });
    expect(bloco.textContent).toContain("Atende agora");
    expect(bloco.textContent).toContain("Publicada em 20/10/2026 10:30 por Pessoa de exemplo");
    expect(bloco.textContent).toContain("Pergunte o assunto com calma.");
    expect(bloco.textContent).toContain("Palavras do escritório: audiência, liminar");
  });

  it("versão fora das 50 do histórico: diz isso sem inventar texto", async () => {
    comVersoes();
    montar(<VersaoDasInstrucoes papel="atendimento" numero={7} />);
    expect(await screen.findByText(/A versão 7 não está entre as 50 mais novas/)).toBeTruthy();
  });

  it("falha ao ler: avisa e tenta de novo", async () => {
    // o último use() fica na frente: a falha vem antes da porta do mock
    comVersoes();
    servidor.use(
      http.get("*/v1/agentes/:papel/versoes", () => new HttpResponse(null, { status: 503 }), {
        once: true,
      }),
    );
    montar(<VersaoDasInstrucoes papel="atendimento" numero={1} />);
    expect(await screen.findByText("Não foi possível ler a versão 1 das instruções.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByRole("region", { name: "Versão 1 das instruções" })).toBeTruthy();
  });
});
