import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { ConfigVisualizacao } from "../../api/visualizacoes";
import {
  A_FAZER,
  ANDAMENTO,
  LISTA,
  PESSOA,
  STATUS,
  TAREFA,
  TAREFA_2,
  tarefa,
} from "../../teste/dados";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import { TabelaDaVisualizacao } from "./tabela-da-visualizacao";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const DONO = { tipo: "lista", id: LISTA } as const;
const EQUIPE = [{ id: PESSOA, nome: "Ana Souza", papel: "atendente" as const }];

const DADOS: DadosDoNo = {
  listas: [],
  status: STATUS,
  statusDaLista: new Map(),
  equipe: EQUIPE,
  tags: [],
  campos: [],
  tipos: [],
  nomes: {
    status: new Map(STATUS.map((s) => [s.id, s.nome])),
    listas: new Map(),
    pessoas: new Map(EQUIPE.map((p) => [p.id, p.nome])),
    tipos: new Map(),
    campos: new Map(),
  },
};

const TAREFAS = [
  { ...tarefa(TAREFA, "Protocolar petição", A_FAZER), estimativaMin: 90, pontos: 3 },
  { ...tarefa(TAREFA_2, "Ligar ao cliente", A_FAZER), estimativaMin: 30, pontos: 1 },
];

function montar(config: ConfigVisualizacao = {}) {
  const pedidos = {
    consulta: [] as unknown[],
    card: [] as unknown[],
    patch: [] as unknown[],
    lugar: [] as unknown[],
  };
  servidor.use(
    http.post("*/v1/clicknm/consulta-tarefas", async ({ request }) => {
      pedidos.consulta.push(await request.json());
      return HttpResponse.json({
        total: 2,
        grupos: [{ chave: "todas", rotulo: "Todas", total: 2, tarefas: TAREFAS }],
      });
    }),
    http.post("*/v1/clicknm/consulta-card", async ({ request }) => {
      pedidos.card.push(await request.json());
      return HttpResponse.json({ tipo: "valor", valor: 245, unidade: "minutos", total: 7 });
    }),
    http.patch("*/v1/tarefas/:id", async ({ request }) => {
      pedidos.patch.push(await request.json());
      return HttpResponse.json({});
    }),
    http.put("*/v1/clicknm/tarefas/:id/lugar", async ({ request }) => {
      pedidos.lugar.push(await request.json());
      return HttpResponse.json(tarefa(TAREFA, "Protocolar petição", ANDAMENTO));
    }),
  );
  const aoMudarCalculos = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TabelaDaVisualizacao
        dono={DONO}
        config={config}
        dados={DADOS}
        aoAbrirTarefa={vi.fn()}
        aoMudarCalculos={aoMudarCalculos}
      />
    </QueryClientProvider>,
  );
  return { pedidos, aoMudarCalculos };
}

const celula = (linha: number, coluna: number) => {
  const el = document.querySelector<HTMLElement>(`[data-celula="${linha}-${coluna}"]`);
  if (el === null) throw new Error(`sem a célula ${linha}-${coluna}`);
  return el;
};

describe("Tabela da visualização", () => {
  it("mostra a numeração, as colunas novas e pede a consulta sem grupo", async () => {
    const { pedidos } = montar();
    expect(await screen.findByRole("grid", { name: "Tabela de tarefas" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Abrir Ligar ao cliente" }).textContent).toBe("2");
    expect(screen.getByText("1h 30m")).toBeTruthy();
    expect(screen.getByRole("columnheader", { name: "Pontos" })).toBeTruthy();
    expect(pedidos.consulta[0]).toMatchObject({ config: { agruparPor: { tipo: "nenhum" } } });
  });

  it("edita o nome na linha pelo teclado: setas, Enter, digita e Enter grava", async () => {
    const { pedidos } = montar();
    await screen.findByRole("grid");
    fireEvent.click(celula(0, 0));
    fireEvent.keyDown(celula(0, 0), { key: "ArrowDown" });
    expect(document.activeElement).toBe(celula(1, 0));
    fireEvent.keyDown(celula(1, 0), { key: "Enter" });
    const campo = screen.getByRole("textbox", { name: "Nome de Ligar ao cliente" });
    fireEvent.change(campo, { target: { value: "Ligar ao cliente sobre a audiência" } });
    fireEvent.keyDown(campo, { key: "Enter" });
    await vi.waitFor(() =>
      expect(pedidos.patch).toEqual([{ descricao: "Ligar ao cliente sobre a audiência" }]),
    );
    expect(document.activeElement).toBe(celula(1, 0));
  });

  it("troca status, responsável e prioridade na linha pelas rotas que já existem", async () => {
    const { pedidos } = montar();
    await screen.findByRole("grid");
    fireEvent.click(celula(0, 1));
    fireEvent.keyDown(celula(0, 1), { key: "Enter" });
    fireEvent.change(screen.getByRole("combobox", { name: "Status de Protocolar petição" }), {
      target: { value: ANDAMENTO },
    });
    await vi.waitFor(() => expect(pedidos.lugar).toEqual([{ statusId: ANDAMENTO }]));

    fireEvent.keyDown(celula(0, 1), { key: "ArrowRight" });
    fireEvent.keyDown(celula(0, 2), { key: "Enter" });
    fireEvent.change(screen.getByRole("combobox", { name: "Responsável de Protocolar petição" }), {
      target: { value: PESSOA },
    });
    fireEvent.click(celula(0, 3));
    fireEvent.keyDown(celula(0, 3), { key: "Enter" });
    fireEvent.change(screen.getByRole("combobox", { name: "Prioridade de Protocolar petição" }), {
      target: { value: "urgente" },
    });
    await vi.waitFor(() =>
      expect(pedidos.patch).toEqual([{ responsavelIds: [PESSOA] }, { prioridade: "urgente" }]),
    );
  });

  it("o rodapé pede a conta ao servidor com o mesmo filtro e deixa escolher o cálculo", async () => {
    const filtros = {
      ligacao: "e" as const,
      condicoes: [{ campo: "prioridade" as const, operador: "e" as const, valores: ["alta"] }],
    };
    const { pedidos, aoMudarCalculos } = montar({ filtros, calculos: { estimativa: "soma" } });
    expect(await screen.findByLabelText("Soma: 4h 5m")).toBeTruthy();
    expect(pedidos.card[0]).toMatchObject({
      no: DONO,
      card: { tipo: "calculo", operacao: "soma", campo: "estimativa", filtro: filtros },
    });
    fireEvent.change(screen.getByRole("combobox", { name: "Cálculo de Pontos" }), {
      target: { value: "media" },
    });
    expect(aoMudarCalculos).toHaveBeenCalledWith({ estimativa: "soma", pontos: "media" });
  });
});
