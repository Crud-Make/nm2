import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { A_FAZER, ESPACO, LISTA, TAREFA, TAREFA_2, espaco, tarefa } from "../teste/dados";
import { semTempo } from "../teste/tempo";
import { apoio, consulta, grupo, visualizacoes } from "../teste/visualizacao";
import { TelaDoClickNM } from "./tela-do-clicknm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const arvore = http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] }));

function montar(handlers: RequestHandler[], listaId?: string) {
  servidor.use(...handlers, ...semTempo, arvore);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoClickNM
        aberto={listaId === undefined ? undefined : { tipo: "lista", id: listaId }}
        visId={undefined}
        tarefaId={undefined}
        podeConfigurar
        linkDe={() => ""}
        aoAbrir={vi.fn()}
        aoTrocarVis={vi.fn()}
        aoAbrirTarefa={vi.fn()}
        aoIrParaTarefa={vi.fn()}
      />
    </QueryClientProvider>,
  );
}

describe("ações em lote", () => {
  const tarefas = [
    visualizacoes(),
    consulta([
      grupo(A_FAZER, "A fazer", [
        tarefa(TAREFA, "Protocolar petição", A_FAZER),
        tarefa(TAREFA_2, "Juntar procuração", A_FAZER),
      ]),
    ]),
    ...apoio,
  ];

  it("aplica a prioridade às selecionadas e diz, item a item, o que não deu", async () => {
    const corpos: unknown[] = [];
    const lote = http.post("*/v1/tarefas/lote", async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json({
        itens: [
          { id: TAREFA, ok: true },
          { id: TAREFA_2, ok: false, erro: "nao_encontrada" },
        ],
      });
    });
    montar([...tarefas, lote], LISTA);
    // primeiro teste do arquivo: a árvore, a visualização e a consulta carregam em sequência
    const nome = { name: "Selecionar Protocolar petição" };
    fireEvent.click(await screen.findByRole("checkbox", nome, { timeout: 3000 }));
    fireEvent.click(screen.getByRole("checkbox", { name: "Selecionar Juntar procuração" }));
    const barra = screen.getByRole("region", { name: "Ações em lote" });
    expect(within(barra).getByText("2 selecionadas")).toBeTruthy();
    fireEvent.change(within(barra).getByRole("combobox", { name: "Ação" }), {
      target: { value: "prioridade" },
    });
    fireEvent.change(within(barra).getByRole("combobox", { name: "Nova prioridade" }), {
      target: { value: "alta" },
    });
    fireEvent.click(within(barra).getByRole("button", { name: "Aplicar às selecionadas" }));
    expect(await within(barra).findByText("1 de 2 aplicadas.")).toBeTruthy();
    expect(within(barra).getByText(/Juntar procuração: não encontrada/)).toBeTruthy();
    expect(corpos).toEqual([{ ids: [TAREFA, TAREFA_2], acao: "prioridade", prioridade: "alta" }]);
  });

  it("apagar pede confirmação antes de mandar", async () => {
    const lote = vi.fn(() => HttpResponse.json({ itens: [{ id: TAREFA, ok: true }] }));
    montar([...tarefas, http.post("*/v1/tarefas/lote", lote)], LISTA);
    fireEvent.click(await screen.findByRole("checkbox", { name: "Selecionar Protocolar petição" }));
    const barra = screen.getByRole("region", { name: "Ações em lote" });
    fireEvent.change(within(barra).getByRole("combobox", { name: "Ação" }), {
      target: { value: "apagar" },
    });
    fireEvent.click(within(barra).getByRole("button", { name: "Aplicar às selecionadas" }));
    expect(lote).not.toHaveBeenCalled();
    fireEvent.click(within(barra).getByRole("button", { name: "Confirmar: apagar 1 tarefas" }));
    await waitFor(() => expect(lote).toHaveBeenCalledTimes(1));
  });
});

describe("cadastros do gestor", () => {
  it("cria tag no espaço; nome repetido mostra o motivo perto", async () => {
    const corpos: unknown[] = [];
    const tags = http.get("*/v1/clicknm/espacos/:id/tags", () => HttpResponse.json({ itens: [] }));
    const criar = http.post("*/v1/clicknm/espacos/:id/tags", async ({ request, params }) => {
      corpos.push({ espaco: params.id, corpo: await request.json() });
      return HttpResponse.json({ title: "Já existe uma tag com esse nome" }, { status: 409 });
    });
    montar([tags, criar]);
    fireEvent.click(await screen.findByRole("button", { name: "Tags de Equipe" }));
    expect(await screen.findByText("Nenhuma tag neste espaço.")).toBeTruthy();
    fireEvent.change(screen.getByRole("textbox", { name: "Nome da tag nova" }), {
      target: { value: "Urgente" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar tag" }));
    expect(await screen.findByText("Já existe uma tag com esse nome")).toBeTruthy();
    expect(corpos).toEqual([{ espaco: ESPACO, corpo: { nome: "Urgente", cor: "#6b7280" } }]);
  });

  it("lista os tipos do escritório e apaga um", async () => {
    const apagar = vi.fn(() => new HttpResponse(null, { status: 204 }));
    const tipos = http.get("*/v1/clicknm/tipos-tarefa", () =>
      HttpResponse.json({ itens: [{ id: TAREFA, nome: "Diligência" }] }),
    );
    montar([tipos, http.delete("*/v1/clicknm/tipos-tarefa/:id", apagar)]);
    fireEvent.click(await screen.findByRole("button", { name: "Tipos de tarefa" }));
    expect(await screen.findByDisplayValue("Diligência")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apagar Diligência" }));
    await waitFor(() => expect(apagar).toHaveBeenCalledTimes(1));
  });
});
