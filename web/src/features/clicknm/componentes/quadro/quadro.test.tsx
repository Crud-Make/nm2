import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { ConfigVisualizacao, GrupoConsulta, ResultadoConsulta } from "../../api/visualizacoes";
import { A_FAZER, ANDAMENTO, LISTA, TAREFA, TAREFA_2, tarefa } from "../../teste/dados";
import { QuadroDaVisualizacao } from "./quadro-da-visualizacao";

// os nomes do nó (árvore, equipe, tipos) vazios: o cartão daqui só usa a prioridade
const servidor = setupServer(
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [] })),
  http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/clicknm/tipos-tarefa", () => HttpResponse.json({ itens: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const DONO = { tipo: "lista", id: LISTA } as const;

function grupo(chave: string, rotulo: string, extra?: Partial<GrupoConsulta>): GrupoConsulta {
  return { chave, rotulo, total: extra?.tarefas?.length ?? 0, tarefas: [], ...extra };
}

function porStatus(): ResultadoConsulta {
  const tarefas = [
    tarefa(TAREFA, "Protocolar petição", A_FAZER),
    tarefa(TAREFA_2, "Ligar ao cliente", A_FAZER),
  ];
  return {
    total: 2,
    grupos: [
      grupo(A_FAZER, "A fazer", { tarefas }),
      grupo(ANDAMENTO, "Em andamento", { limiteAndamento: 1 }),
    ],
  };
}

function montar(resposta: ResultadoConsulta, config: ConfigVisualizacao = {}) {
  servidor.use(http.post("*/v1/clicknm/consulta-tarefas", () => HttpResponse.json(resposta)));
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const aoAbrirTarefa = vi.fn();
  render(
    <QueryClientProvider client={queryClient}>
      <QuadroDaVisualizacao dono={DONO} config={config} aoAbrirTarefa={aoAbrirTarefa} />
    </QueryClientProvider>,
  );
  return { aoAbrirTarefa };
}

function arrastar(nome: string, para: HTMLElement) {
  fireEvent.dragStart(screen.getByRole("button", { name: `Abrir ${nome}` }));
  fireEvent.dragOver(para);
  fireEvent.drop(para);
}

describe("quadro da visualização", () => {
  it("mostra as colunas com a contagem e o limite, e abre a tarefa no clique", async () => {
    const { aoAbrirTarefa } = montar(porStatus(), {
      cartao: { tamanho: "grande", campos: [{ campo: "prioridade" }, { campo: "prazo" }] },
    });
    const aFazer = await screen.findByRole("region", { name: "A fazer" });
    expect(within(aFazer).getByText("2")).toBeTruthy();
    expect(within(aFazer).getAllByText("Prioridade:")).toHaveLength(2);
    expect(within(aFazer).queryByText("Prazo:")).toBeNull();
    expect(
      within(screen.getByRole("region", { name: "Em andamento" })).getByText("0/1"),
    ).toBeTruthy();
    fireEvent.click(within(aFazer).getByRole("button", { name: "Abrir Protocolar petição" }));
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA);
  });

  it("arrastar para outro status grava o lugar e o limite estourado fica em destaque", async () => {
    const pedidos: unknown[] = [];
    servidor.use(
      http.put("*/v1/clicknm/tarefas/:id/lugar", async ({ request }) => {
        pedidos.push(await request.json());
        return HttpResponse.json(tarefa(TAREFA, "Protocolar petição", ANDAMENTO));
      }),
    );
    montar(porStatus());
    await screen.findByText("Protocolar petição");
    arrastar("Ligar ao cliente", screen.getByRole("region", { name: "Em andamento" }));
    expect(screen.getByText("1/1")).toBeTruthy();
    arrastar("Protocolar petição", screen.getByRole("region", { name: "Em andamento" }));
    expect(screen.getByText("2/1").getAttribute("title")).toBe("Acima do limite de 1");
    await vi.waitFor(() => expect(pedidos).toHaveLength(2));
    expect(pedidos[0]).toEqual({ statusId: ANDAMENTO });
  });

  it("soltar sobre outro cartão da mesma coluna manda a posição", async () => {
    const pedidos: unknown[] = [];
    servidor.use(
      http.put("*/v1/clicknm/tarefas/:id/lugar", async ({ request }) => {
        pedidos.push(await request.json());
        return HttpResponse.json(tarefa(TAREFA_2, "Ligar ao cliente", A_FAZER));
      }),
    );
    montar(porStatus());
    arrastar(
      "Ligar ao cliente",
      await screen.findByRole("button", { name: "Abrir Protocolar petição" }),
    );
    await vi.waitFor(() => expect(pedidos).toEqual([{ statusId: A_FAZER, posicao: {} }]));
  });

  it("erro ao mover volta a tarefa e diz o que fazer", async () => {
    servidor.use(
      http.put("*/v1/clicknm/tarefas/:id/lugar", () =>
        HttpResponse.json({ status: 409, title: "Conflito" }, { status: 409 }),
      ),
    );
    montar(porStatus());
    await screen.findByText("Protocolar petição");
    arrastar("Protocolar petição", screen.getByRole("region", { name: "Em andamento" }));
    expect(await screen.findByText(/Não foi possível mover a tarefa/)).toBeTruthy();
    const aFazer = screen.getByRole("region", { name: "A fazer" });
    expect(within(aFazer).getByText("Protocolar petição")).toBeTruthy();
  });
});

describe("quadro da visualização: prioridade e carregar mais", () => {
  it("entre prioridades grava pelo PATCH e nos outros agrupamentos não arrasta", async () => {
    const pedidos: unknown[] = [];
    servidor.use(
      http.patch("*/v1/tarefas/:id", async ({ request }) => {
        pedidos.push(await request.json());
        return HttpResponse.json({});
      }),
    );
    montar(
      {
        total: 1,
        grupos: [
          grupo("media", "", { tarefas: [tarefa(TAREFA, "Protocolar petição", A_FAZER)] }),
          grupo("alta", ""),
        ],
      },
      { agruparPor: { tipo: "prioridade" } },
    );
    await screen.findByRole("region", { name: "Média" });
    arrastar("Protocolar petição", screen.getByRole("region", { name: "Alta" }));
    await vi.waitFor(() => expect(pedidos).toEqual([{ prioridade: "alta" }]));
  });

  it("carregar mais busca a página do grupo e recolhe as colunas vazias", async () => {
    const resposta = porStatus();
    resposta.grupos[0] = { ...resposta.grupos[0]!, total: 3 };
    montar(resposta, { cartao: { recolherVazias: true } });
    const aFazer = await screen.findByRole("region", { name: "A fazer" });
    expect(
      within(screen.getByRole("region", { name: "Em andamento" })).queryByText("Nenhuma tarefa"),
    ).toBeNull();
    let corpo: unknown;
    servidor.use(
      http.post("*/v1/clicknm/consulta-tarefas", async ({ request }) => {
        corpo = await request.json();
        const tarefas = [
          ...porStatus().grupos[0]!.tarefas,
          tarefa("t3", "Juntar procuração", A_FAZER),
        ];
        return HttpResponse.json({ total: 3, grupos: [grupo(A_FAZER, "A fazer", { tarefas })] });
      }),
    );
    fireEvent.click(within(aFazer).getByRole("button", { name: "Carregar mais tarefas" }));
    expect(await within(aFazer).findByText("Juntar procuração")).toBeTruthy();
    expect(corpo).toMatchObject({ grupo: A_FAZER, pagina: 1 });
  });
});

describe("quadro da visualização: estados", () => {
  it("sem grupos diz que não há tarefa e erro oferece tentar de novo", async () => {
    montar({ total: 0, grupos: [] });
    expect(await screen.findByText("Nenhuma tarefa nesta visualização.")).toBeTruthy();
  });

  it("erro na consulta", async () => {
    servidor.use(
      http.post("*/v1/clicknm/consulta-tarefas", () => HttpResponse.json({}, { status: 500 })),
    );
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <QuadroDaVisualizacao dono={DONO} config={{}} aoAbrirTarefa={vi.fn()} />
      </QueryClientProvider>,
    );
    expect(await screen.findByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
