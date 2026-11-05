import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { estadoInicial } from "../mocks/estado";
import { criarHandlersDoAgente } from "../mocks/handlers";
import { TelaDoAgente } from "./tela-do-agente";

const MATERIAL = {
  id: "00000000-0000-4000-8000-000000000001",
  nome: "FAQ do escritório",
  tipo: "faq",
  estado: "pronta",
  criadaEm: "2026-10-20T13:29:00Z",
  atualizadaEm: "2026-10-20T13:30:00Z",
};

// base de todos os testes: um material pronto e nenhum escolhido
const servidor = setupServer(
  http.get("*/v1/conhecimento/fontes", () => HttpResponse.json({ itens: [MATERIAL] })),
  http.get("*/v1/agentes/:papel/fontes-conhecimento", () => HttpResponse.json({ fonteIds: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoAgente admin={admin} busca={{}} aoMudar={() => {}} />
    </QueryClientProvider>,
  );
}

const interruptor = (nome: string) => screen.findByRole("switch", { name: nome });

describe("TelaDoAgente", () => {
  it("mostra os papéis na ordem da API, sem escrever IA", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar(true);
    expect(await interruptor("Atendimento automático")).toBeTruthy();
    const nomes = screen.getAllByRole("switch").map((s) => s.getAttribute("aria-labelledby"));
    expect(nomes).toEqual([
      "papel-atendimento",
      "modo-assistido-atendimento",
      "papel-operador",
      "papel-leitor_movimentacoes",
      "papel-aviso_cliente",
    ]);
    expect(screen.getByText("Organização da ficha")).toBeTruthy();
    expect(document.body.textContent).not.toMatch(/\bIA\b/);
  });

  it("admin liga: mostra Salvando e depois Ligado", async () => {
    servidor.use(...criarHandlersDoAgente({ latencia: 200 }));
    montar(true);
    const atendimento = await interruptor("Atendimento automático");
    expect(atendimento.getAttribute("aria-checked")).toBe("false");
    fireEvent.click(atendimento);
    expect(await screen.findByText("Salvando…")).toBeTruthy();
    expect(atendimento.getAttribute("aria-checked")).toBe("true");
    expect(await screen.findByText("Ligado")).toBeTruthy();
    expect((await interruptor("Atendimento automático")).getAttribute("aria-checked")).toBe("true");
  });

  it("falha ao salvar volta ao estado do servidor e avisa perto do interruptor", async () => {
    // o primeiro handler que casa responde: a falha vem antes da porta do mock
    servidor.use(
      http.put("*/v1/agentes/:papel/ligado", async () => {
        await delay(10);
        return new HttpResponse(null, { status: 503 });
      }),
      ...criarHandlersDoAgente(),
    );
    montar(true);
    fireEvent.click(await interruptor("Organização da ficha"));
    expect((await screen.findByRole("alert")).textContent).toContain("Não foi possível salvar");
    expect((await interruptor("Organização da ficha")).getAttribute("aria-checked")).toBe("false");
  });

  it("409 mostra o motivo do servidor e o interruptor volta", async () => {
    const titulo = "O atendimento automático ainda não foi configurado no servidor";
    servidor.use(
      http.put("*/v1/agentes/:papel/ligado", async () => {
        await delay(10);
        return HttpResponse.json({ status: 409, title: titulo }, { status: 409 });
      }),
      ...criarHandlersDoAgente(),
    );
    montar(true);
    fireEvent.click(await interruptor("Atendimento automático"));
    expect((await screen.findByRole("alert")).textContent).toBe(titulo);
    expect((await interruptor("Atendimento automático")).getAttribute("aria-checked")).toBe(
      "false",
    );
  });

  it("atendente só vê o estado, sem interruptor", async () => {
    servidor.use(
      ...criarHandlersDoAgente({
        papeis: estadoInicial().map((p) => ({ ...p, ligado: p.papel === "atendimento" })),
      }),
    );
    montar(false);
    expect(await screen.findByText("Ligado")).toBeTruthy();
    // os 3 papéis desligados e o modo assistido do Atendimento
    expect(screen.getAllByText("Desligado")).toHaveLength(4);
    expect(screen.queryByRole("switch")).toBeNull();
    expect(screen.getByText(/Só um admin liga, desliga ou muda/)).toBeTruthy();
  });

  it("carregando, vazio e erro têm texto próprio", async () => {
    servidor.use(...criarHandlersDoAgente({ papeis: [], latencia: 20 }));
    montar(true);
    expect(screen.getByRole("status", { name: "Lendo o agente" })).toBeTruthy();
    expect(await screen.findByText("Nenhum papel criado neste escritório")).toBeTruthy();
    cleanup();
    servidor.use(http.get("*/v1/agentes", () => new HttpResponse(null, { status: 503 })));
    montar(true);
    expect((await screen.findByRole("alert")).textContent).toContain("Não foi possível ler");
  });
});

describe("Materiais do Atendimento", () => {
  it("admin escolhe os materiais do Atendimento e salva", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar(true);
    const caixa = (await screen.findByLabelText("FAQ do escritório")) as HTMLInputElement;
    const salvar = screen.getByRole("button", { name: "Salvar materiais" }) as HTMLButtonElement;
    expect(salvar.disabled).toBe(true);
    fireEvent.click(caixa);
    expect(salvar.disabled).toBe(false);
    fireEvent.click(salvar);
    await waitFor(() => expect(salvar.disabled).toBe(true));
    expect(caixa.checked).toBe(true);
  });

  it("quem não é admin só vê a escolha", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar(false);
    const caixa = (await screen.findByLabelText("FAQ do escritório")) as HTMLInputElement;
    expect(caixa.disabled).toBe(true);
    expect(screen.queryByRole("button", { name: "Salvar materiais" })).toBeNull();
  });
});
