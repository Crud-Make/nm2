import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { A_FAZER, ANDAMENTO, LISTA, STATUS, TAREFA, espaco, tarefa } from "../teste/dados";
import { TelaDoClickNM } from "./tela-do-clicknm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const conjunto = { herdado: true, donoTipo: "espaco", donoId: "x", itens: STATUS };

function montar(
  handlers: RequestHandler[],
  extra?: { listaId?: string; podeConfigurar?: boolean },
) {
  servidor.use(...handlers);
  const aoAbrirTarefa = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoClickNM
        listaId={extra?.listaId}
        tarefaId={undefined}
        podeConfigurar={extra?.podeConfigurar ?? false}
        aoAbrirLista={vi.fn()}
        aoAbrirTarefa={aoAbrirTarefa}
      />
    </QueryClientProvider>,
  );
  return { aoAbrirTarefa };
}

const arvore = (espacos = [espaco()]) =>
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos }));

describe("barra da árvore", () => {
  it("mostra espaço, pasta e listas com a contagem; atendente não vê os botões de criar", async () => {
    montar([arvore()]);
    const barra = await screen.findByRole("navigation", { name: "Espaços" });
    expect(within(barra).getByText("Pasta exemplo")).toBeTruthy();
    expect(within(barra).getByRole("button", { name: /Entrada/ })).toBeTruthy();
    expect(within(barra).getAllByLabelText("2 abertas")).toHaveLength(2);
    expect(screen.queryByRole("button", { name: /Criar espaço/ })).toBeNull();
    expect(screen.getByText("Escolha uma lista na barra ao lado")).toBeTruthy();
  });

  it("sem lista nenhuma diz isso; espaço privado leva o cadeado", async () => {
    montar([arvore([espaco({ privado: true, pastas: [], listas: [] })])], { podeConfigurar: true });
    expect(await screen.findByText("Nenhuma lista ainda")).toBeTruthy();
    expect(screen.getByRole("img", { name: "Privado" })).toBeTruthy();
    expect(screen.getByRole("button", { name: /Criar espaço/ })).toBeTruthy();
  });

  it("erro da árvore diz o que houve e tenta de novo", async () => {
    montar([http.get("*/v1/clicknm/arvore", () => HttpResponse.json({}, { status: 500 }))]);
    expect(await screen.findByText("Não foi possível carregar os espaços e listas.")).toBeTruthy();
  });
});

describe("página da lista", () => {
  const tarefas = (statusId = A_FAZER) =>
    http.get("*/v1/clicknm/listas/:id/tarefas", () =>
      HttpResponse.json({
        status: conjunto,
        tarefas: [tarefa(TAREFA, "Protocolar petição", statusId)],
        temMais: false,
      }),
    );

  it("agrupa por status e pede para abrir a tarefa no painel", async () => {
    const { aoAbrirTarefa } = montar([arvore(), tarefas()], { listaId: LISTA });
    const grupo = await screen.findByRole("region", { name: "A fazer" });
    fireEvent.click(within(grupo).getByRole("button", { name: "Protocolar petição" }));
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA);
  });

  it("lista vazia diz que não há tarefa", async () => {
    montar(
      [
        arvore(),
        http.get("*/v1/clicknm/listas/:id/tarefas", () =>
          HttpResponse.json({ status: conjunto, tarefas: [], temMais: false }),
        ),
      ],
      { listaId: LISTA },
    );
    expect(await screen.findByText("Nenhuma tarefa nesta lista")).toBeTruthy();
  });

  it("mudar o status manda o PUT do lugar e, no erro, a tarefa volta", async () => {
    const corpos: unknown[] = [];
    let liberar = () => {};
    const segura = new Promise<void>((fim) => {
      liberar = fim;
    });
    const lugar = http.put("*/v1/clicknm/tarefas/:id/lugar", async ({ request }) => {
      corpos.push(await request.json());
      await segura;
      return HttpResponse.json({ title: "Status não vale nesta lista" }, { status: 422 });
    });
    montar([arvore(), tarefas(), lugar], { listaId: LISTA });
    const seletor = await screen.findByRole("combobox", { name: "Status de Protocolar petição" });
    fireEvent.change(seletor, { target: { value: ANDAMENTO } });
    expect(await screen.findByRole("region", { name: "Em andamento" })).toBeTruthy();
    liberar();
    expect(await screen.findByText(/a tarefa voltou para onde estava/)).toBeTruthy();
    await waitFor(() => expect(screen.getByRole("region", { name: "A fazer" })).toBeTruthy());
    expect(corpos).toEqual([{ statusId: ANDAMENTO }]);
  });
});
