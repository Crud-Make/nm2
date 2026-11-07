import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { useState } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { TarefaNaLista } from "../../api/tipos";
import type { ConfigVisualizacao } from "../../api/visualizacoes";
import { A_FAZER, LISTA, TAREFA, TAREFA_2, tarefa } from "../../teste/dados";
import { grupo } from "../../teste/visualizacao";
import { CalendarioDaVisualizacao } from "./calendario-da-visualizacao";

const DONO = { tipo: "lista", id: LISTA } as const;

// de 08/11 a 10/11 no fuso do escritório (meia-noite de Brasília)
const COM_INICIO: TarefaNaLista = {
  ...tarefa(TAREFA, "Protocolar petição", A_FAZER),
  inicio: "2026-11-08T03:00:00Z",
  prazo: "2026-11-10T03:00:00Z",
};
const SEM_DATA = tarefa(TAREFA_2, "Ligar ao cliente", A_FAZER);

interface Corpo {
  periodo?: { de: string; ate: string };
  config: ConfigVisualizacao;
}

const corpos: Corpo[] = [];
// o total que a consulta com periodo devolve; acima de 500 a tela avisa
let totalDoPeriodo: number | undefined;
const servidor = setupServer(
  http.post("*/v1/clicknm/consulta-tarefas", async ({ request }) => {
    const corpo = (await request.json()) as Corpo;
    corpos.push(corpo);
    const tarefas = corpo.periodo === undefined ? [SEM_DATA, COM_INICIO] : [COM_INICIO];
    return HttpResponse.json({
      total: corpo.periodo === undefined ? tarefas.length : (totalDoPeriodo ?? tarefas.length),
      grupos: [grupo("todas", "Todas", tarefas)],
    });
  }),
);
beforeAll(() => {
  servidor.listen({ onUnhandledRequest: "error" });
  vi.useFakeTimers({ toFake: ["Date"], shouldAdvanceTime: true });
  vi.setSystemTime(new Date("2026-11-07T15:00:00Z"));
});
afterEach(() => {
  servidor.resetHandlers();
  corpos.length = 0;
  totalDoPeriodo = undefined;
});
afterAll(() => {
  servidor.close();
  vi.useRealTimers();
});

function Montado({ aoAbrir }: { aoAbrir: (id: string) => void }) {
  const [config, setConfig] = useState<ConfigVisualizacao>({});
  return (
    <CalendarioDaVisualizacao
      dono={DONO}
      config={config}
      aoAbrirTarefa={aoAbrir}
      aoMudarEscala={(escala) => setConfig((c) => ({ ...c, escala }))}
    />
  );
}

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const aoAbrir = vi.fn();
  render(
    <QueryClientProvider client={queryClient}>
      <Montado aoAbrir={aoAbrir} />
    </QueryClientProvider>,
  );
  return { aoAbrir };
}

const periodos = () => corpos.flatMap((c) => (c.periodo === undefined ? [] : [c.periodo]));

describe("calendário da visualização: grade e sem data", () => {
  it("consulta o mês visível e mostra a tarefa com início como faixa de vários dias", async () => {
    const { aoAbrir } = montar();
    const faixa = await screen.findByRole("button", {
      name: "Abrir Protocolar petição",
    });
    expect(faixa.dataset.dias).toBe("3");
    expect(screen.getByRole("heading", { name: "novembro de 2026" })).toBeTruthy();
    expect(periodos()).toContainEqual({ de: "2026-11-01", ate: "2026-12-05" });
    fireEvent.click(faixa);
    expect(aoAbrir).toHaveBeenCalledWith(TAREFA);
    expect(screen.queryByText(/refine o filtro/)).toBeNull();
  });

  it("acima de 500 tarefas no período, avisa para refinar o filtro", async () => {
    totalDoPeriodo = 501;
    montar();
    expect(await screen.findByText("Mostrando 500 de 501 tarefas; refine o filtro")).toBeTruthy();
  });

  it("lista ao lado só as tarefas sem data, pedidas com prazo e início vazios", async () => {
    montar();
    const lado = screen.getByRole("complementary", { name: "Sem data" });
    expect(
      await within(lado).findByRole("button", {
        name: "Abrir Ligar ao cliente",
      }),
    ).toBeTruthy();
    expect(within(lado).queryByRole("button", { name: "Abrir Protocolar petição" })).toBeNull();
    const semPeriodo = corpos.find((c) => c.periodo === undefined);
    expect(semPeriodo?.config.filtros?.condicoes).toEqual([
      { campo: "prazo", operador: "vazio" },
      { campo: "inicio", operador: "vazio" },
    ]);
  });
});

describe("calendário da visualização: arrastar e escala", () => {
  it("arrastar para outro dia manda o PATCH com prazo e início andando juntos", async () => {
    const pedidos: unknown[] = [];
    servidor.use(
      http.patch("*/v1/tarefas/:id", async ({ request, params }) => {
        pedidos.push({ id: params.id, corpo: await request.json() });
        return HttpResponse.json({});
      }),
    );
    montar();
    fireEvent.dragStart(await screen.findByRole("button", { name: "Abrir Protocolar petição" }));
    const dia = screen.getByRole("gridcell", { name: "12/11/2026" });
    fireEvent.dragOver(dia);
    fireEvent.drop(dia);
    await waitFor(() => expect(pedidos).toHaveLength(1));
    expect(pedidos[0]).toEqual({
      id: TAREFA,
      corpo: {
        prazo: "2026-11-12T03:00:00.000Z",
        inicio: "2026-11-10T03:00:00.000Z",
      },
    });
  });

  it("arrastar uma sem data para um dia dá o prazo nele", async () => {
    const pedidos: unknown[] = [];
    servidor.use(
      http.patch("*/v1/tarefas/:id", async ({ request }) => {
        pedidos.push(await request.json());
        return HttpResponse.json({});
      }),
    );
    montar();
    fireEvent.dragStart(await screen.findByRole("button", { name: "Abrir Ligar ao cliente" }));
    fireEvent.drop(screen.getByRole("gridcell", { name: "20/11/2026" }));
    await waitFor(() => expect(pedidos).toEqual([{ prazo: "2026-11-20T00:00:00-03:00" }]));
  });

  it("trocar a escala muda o período consultado, e as setas andam", async () => {
    montar();
    await screen.findByRole("button", { name: "Abrir Protocolar petição" });
    fireEvent.click(screen.getByRole("button", { name: "Semana" }));
    await waitFor(() =>
      expect(periodos()).toContainEqual({
        de: "2026-11-01",
        ate: "2026-11-07",
      }),
    );
    expect(screen.getByRole("heading", { name: "01/11/2026 a 07/11/2026" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Dia" }));
    await waitFor(() =>
      expect(periodos()).toContainEqual({
        de: "2026-11-07",
        ate: "2026-11-07",
      }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Próximo período" }));
    await waitFor(() =>
      expect(periodos()).toContainEqual({
        de: "2026-11-08",
        ate: "2026-11-08",
      }),
    );
    expect(await screen.findByRole("button", { name: "Abrir Protocolar petição" })).toBeTruthy();
  });
});
