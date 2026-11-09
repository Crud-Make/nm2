import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { EntradaAutomacao, Execucao } from "../api/automacoes";
import { criarHandlersDeAutomacoes } from "../mocks/handlers";
import { TelaDeAutomacoes } from "./tela-de-automacoes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeAutomacoes />
    </QueryClientProvider>,
  );
}

const muda = (rotulo: string | RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value } });

async function preencherMensagem(nome: string) {
  fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
  fireEvent.change(await screen.findByLabelText("Nome"), { target: { value: nome } });
  muda("Gatilho", "sem_resposta");
  muda("Quantidade", "2");
  muda("Unidade", "dias");
  fireEvent.click(screen.getByRole("button", { name: "Incluir ação" }));
  muda("Texto da ação 1", "Olá, {{primeiro_nome}}.");
  await screen.findByRole("option", { name: "retomar_contato (pt_BR)" });
  expect(screen.queryByRole("option", { name: /em_analise/ })).toBeNull();
  muda("Template de reserva", "5a0c0000-0000-4000-8000-000000000001");
}

const execucao = (n: number, extra: Partial<Execucao> = {}): Execucao => ({
  id: `00000000-0000-4000-8000-${String(n).padStart(12, "0")}`,
  regraId: "a0000000-0000-4000-8000-000000000001",
  regraNome: "Cobrar quem sumiu (exemplo)",
  resultado: "sucesso",
  criadaEm: "2026-10-24T15:30:00Z",
  acoes: [{ tipo: "mandar_mensagem", status: "sucesso", frase: `Mensagem ${n} enviada.` }],
  ...extra,
});

const opcoesDe = (rotulo: string) =>
  [...screen.getByLabelText<HTMLSelectElement>(rotulo).options].map((o) => o.text);

// os operadores que o motor roda em etiquetas (condicoes.go, casaEtiquetas), decisão da 055-E3
const OPERADORES_DE_ETIQUETA = ["tem a etiqueta", "não tem a etiqueta", "contém"];

describe("Regras de automação", () => {
  it("vazio convida com o exemplo", async () => {
    servidor.use(...criarHandlersDeAutomacoes({ regras: [] }));
    montar();
    expect(await screen.findByText("Nenhuma regra criada")).toBeTruthy();
    expect(screen.getByText(/Cobrar quem sumiu há 48 h/)).toBeTruthy();
  });

  it("cria pausada, em horas, e pede para ligar", async () => {
    let enviado: EntradaAutomacao | undefined;
    servidor.use(
      http.post("*/v1/automacoes", async ({ request }) => {
        enviado = (await request.json()) as EntradaAutomacao;
        return HttpResponse.json(
          {
            ...enviado,
            id: "b0000000-0000-4000-8000-000000000001",
            ativa: false,
            alteradaEm: "2026-10-25T12:00:00Z",
          },
          { status: 201 },
        );
      }),
      ...criarHandlersDeAutomacoes({ regras: [] }),
    );
    montar();
    await preencherMensagem("Cobrar quem sumiu");
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    expect(
      await screen.findByText("Regra salva pausada. Ligue quando estiver pronta."),
    ).toBeTruthy();
    expect(enviado?.configGatilho).toEqual({ horas: 48, direcao: "do_cliente" });
  });

  it("condição incompleta mostra erro e não salva", async () => {
    let chamou = false;
    servidor.use(
      http.post("*/v1/automacoes", () => {
        chamou = true;
        return new HttpResponse(null, { status: 500 });
      }),
      ...criarHandlersDeAutomacoes({ regras: [] }),
    );
    montar();
    await preencherMensagem("Etiquetar anúncio");
    fireEvent.click(screen.getByRole("button", { name: "Incluir condição" }));
    muda("Campo da condição 1", "etiquetas");
    expect(opcoesDe("Operador da condição 1")).toEqual(OPERADORES_DE_ETIQUETA);
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    expect((await screen.findByText(/Condição incompleta/)).id).toBe("regra-condicao-1-erro");
    expect(chamou).toBe(false);
  });

  it("mostra o 422 do template na ação de mensagem", async () => {
    servidor.use(...criarHandlersDeAutomacoes({ regras: [] }));
    montar();
    await preencherMensagem("Regra recusada");
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    expect((await screen.findByText("Template não aprovado")).id).toBe("regra-acao-1-erro");
  });

  it("liga, duplica e apaga com confirmação", async () => {
    servidor.use(...criarHandlersDeAutomacoes());
    montar();
    const interruptor = await screen.findByRole("switch", { name: /ligada/ });
    expect(interruptor.getAttribute("aria-checked")).toBe("false");
    fireEvent.click(interruptor);
    await waitFor(() => expect(interruptor.getAttribute("aria-checked")).toBe("true"));
    fireEvent.click(screen.getByRole("button", { name: "Duplicar" }));
    await waitFor(() => expect(screen.getAllByRole("switch")).toHaveLength(2));
    expect(
      screen.getByRole("switch", { name: "Cobrar quem sumiu (exemplo) (cópia) ligada" }),
    ).toBeTruthy();
    fireEvent.click(screen.getAllByRole("button", { name: "Apagar" })[0]!);
    const confirmacao = screen.getByRole("alertdialog");
    expect(within(confirmacao).getByText(/para de rodar na hora/)).toBeTruthy();
    fireEvent.click(within(confirmacao).getByRole("button", { name: "Confirmar e apagar" }));
    await waitFor(() => expect(screen.getAllByRole("switch")).toHaveLength(1));
  });
});

describe("Estados da lista", () => {
  it("erro da lista tem texto próprio", async () => {
    servidor.use(http.get("*/v1/automacoes", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("ler as regras");
  });
});

describe("Atividade", () => {
  it("execução de tarefa abre o painel da tarefa", async () => {
    const tarefaId = "7f000000-0000-4000-8000-000000000001";
    servidor.use(
      ...criarHandlersDeAutomacoes({
        execucoes: [execucao(1, { alvoTipo: "tarefa", tarefaId })],
      }),
    );
    montar();
    expect((await screen.findByRole("link", { name: "Abrir tarefa" })).getAttribute("href")).toBe(
      `/clicknm/tarefas/${tarefaId}`,
    );
    expect(screen.queryByRole("link", { name: "Abrir conversa" })).toBeNull();
  });

  it("pagina, filtra por resultado e liga à conversa", async () => {
    const execucoes = Array.from({ length: 25 }, (_, n) =>
      execucao(
        n,
        n === 0
          ? {
              resultado: "pulada",
              conversaId: "c0000000-0000-4000-8000-000000000001",
              acoes: [
                {
                  tipo: "mandar_mensagem",
                  status: "pulada",
                  frase: "Contato pediu para não receber.",
                },
              ],
            }
          : {},
      ),
    );
    servidor.use(...criarHandlersDeAutomacoes({ execucoes }));
    montar();
    expect(await screen.findByText("Contato pediu para não receber.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Abrir conversa" }).getAttribute("href")).toBe(
      "/caixa?conversa=c0000000-0000-4000-8000-000000000001",
    );
    fireEvent.click(screen.getByRole("button", { name: "Ver execuções anteriores" }));
    expect(await screen.findByText("Mensagem 24 enviada.")).toBeTruthy();
    muda("Filtrar por resultado", "pulada");
    expect(await screen.findByText("Contato pediu para não receber.")).toBeTruthy();
    expect(screen.queryByText("Mensagem 1 enviada.")).toBeNull();
  });
});
