import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { A_FAZER, ANDAMENTO, ESPACO, LISTA, PASTA, TAREFA, espaco, tarefa } from "../teste/dados";
import { semTempo } from "../teste/tempo";
import { apoio, consulta, grupo, visualizacoes } from "../teste/visualizacao";
import { TelaDoClickNM } from "./tela-do-clicknm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(
  handlers: RequestHandler[],
  extra?: {
    listaId?: string;
    podeConfigurar?: boolean;
    aoAbrirAutomacoes?: () => void;
    metas?: { aberta: boolean; aoAbrir: () => void };
  },
) {
  servidor.use(...handlers, ...semTempo);
  const aoAbrirTarefa = vi.fn();
  const aoAbrir = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoClickNM
        aberto={extra?.listaId === undefined ? undefined : { tipo: "lista", id: extra.listaId }}
        visId={undefined}
        tarefaId={undefined}
        podeConfigurar={extra?.podeConfigurar ?? false}
        linkDe={() => ""}
        aoAbrir={aoAbrir}
        aoTrocarVis={vi.fn()}
        aoAbrirTarefa={aoAbrirTarefa}
        aoIrParaTarefa={vi.fn()}
        aoAbrirAutomacoes={extra?.aoAbrirAutomacoes}
        {...(extra?.metas === undefined ? {} : { metas: extra.metas })}
      />
    </QueryClientProvider>,
  );
  return { aoAbrirTarefa, aoAbrir };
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

  it("Metas na barra leva à rota das metas e fica marcado quando aberto", async () => {
    const aoAbrir = vi.fn();
    servidor.use(
      http.get("*/v1/clicknm/metas/pastas", () => HttpResponse.json({ itens: [] })),
      http.get("*/v1/clicknm/metas", () => HttpResponse.json({ itens: [] })),
    );
    montar([arvore()], { metas: { aberta: true, aoAbrir } });
    const item = await screen.findByRole("button", { name: "Metas" });
    expect(item.getAttribute("aria-current")).toBe("page");
    expect(await screen.findByText("Nenhuma meta aqui")).toBeTruthy();
    fireEvent.click(item);
    expect(aoAbrir).toHaveBeenCalledOnce();
  });

  it("Automações só aparece para quem configura e leva às regras de tarefa", async () => {
    const aoAbrirAutomacoes = vi.fn();
    montar([arvore()], { podeConfigurar: true, aoAbrirAutomacoes });
    fireEvent.click(await screen.findByRole("button", { name: "Automações" }));
    expect(aoAbrirAutomacoes).toHaveBeenCalledOnce();
  });

  it("atendente não vê Automações", async () => {
    montar([arvore()], { aoAbrirAutomacoes: vi.fn() });
    await screen.findByRole("navigation", { name: "Espaços" });
    expect(screen.queryByRole("button", { name: "Automações" })).toBeNull();
  });

  it("erro da árvore diz o que houve e tenta de novo", async () => {
    montar([http.get("*/v1/clicknm/arvore", () => HttpResponse.json({}, { status: 500 }))]);
    expect(await screen.findByText("Não foi possível carregar os espaços e listas.")).toBeTruthy();
  });
});

describe("página da lista", () => {
  const tarefas = (corpos: unknown[] = []) => [
    visualizacoes(),
    consulta([grupo(A_FAZER, "A fazer", [tarefa(TAREFA, "Protocolar petição", A_FAZER)])], corpos),
    ...apoio,
  ];

  it("agrupa pela consulta e pede para abrir a tarefa no painel", async () => {
    const corpos: unknown[] = [];
    const { aoAbrirTarefa } = montar([arvore(), ...tarefas(corpos)], { listaId: LISTA });
    const grupoDaLista = await screen.findByRole("region", { name: "A fazer" });
    fireEvent.click(within(grupoDaLista).getByRole("button", { name: "Protocolar petição" }));
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA);
    expect(corpos[0]).toMatchObject({ dono: { tipo: "lista", id: LISTA } });
  });

  it("sem tarefa diz isso", async () => {
    montar([arvore(), visualizacoes(), consulta([]), ...apoio], { listaId: LISTA });
    expect(await screen.findByText("Nenhuma tarefa nesta visualização")).toBeTruthy();
  });

  it("mudar o status manda o PUT do lugar e mostra o erro perto", async () => {
    const corpos: unknown[] = [];
    const lugar = http.put("*/v1/clicknm/tarefas/:id/lugar", async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json({ title: "Status não vale nesta lista" }, { status: 422 });
    });
    const comLista = tarefa(TAREFA, "Protocolar petição", A_FAZER);
    montar(
      [
        arvore(),
        visualizacoes(),
        consulta([grupo(A_FAZER, "A fazer", [{ ...comLista, listaId: LISTA }])]),
        ...apoio,
        lugar,
      ],
      { listaId: LISTA },
    );
    const seletor = await screen.findByRole("combobox", { name: "Status de Protocolar petição" });
    fireEvent.change(seletor, { target: { value: ANDAMENTO } });
    expect(await screen.findByText(/a lista voltou ao que era/)).toBeTruthy();
    expect(corpos).toEqual([{ statusId: ANDAMENTO }]);
  });
});

describe("atalhos da árvore", () => {
  it("abre Todas as tarefas, Minhas tarefas, o espaço e a pasta", async () => {
    const { aoAbrir } = montar([arvore()]);
    fireEvent.click(await screen.findByRole("button", { name: "Todas as tarefas" }));
    fireEvent.click(screen.getByRole("button", { name: "Minhas tarefas" }));
    fireEvent.click(screen.getByRole("button", { name: "Equipe" }));
    fireEvent.click(screen.getByRole("button", { name: "Pasta exemplo" }));
    expect(aoAbrir.mock.calls.map(([a]) => a)).toEqual([
      { tipo: "tudo" },
      { tipo: "minhas" },
      { tipo: "espaco", id: ESPACO },
      { tipo: "pasta", id: PASTA },
    ]);
  });
});
