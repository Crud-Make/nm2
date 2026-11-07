import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { TarefaNaLista } from "../../api/tipos";
import { A_FAZER, LISTA, TAREFA, TAREFA_2, tarefa } from "../../teste/dados";
import { diaDaData, inicioDaJanela, textoDoDia } from "./escala";
import { GanttDaVisualizacao } from "./gantt-da-visualizacao";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const DONO = { tipo: "lista", id: LISTA } as const;

// as datas ficam perto de hoje, para cair na janela padrão (semana)
const hoje = Date.now();
const dia = (n: number) => new Date(hoje + n * 86_400_000).toISOString();

function montar(tarefas: TarefaNaLista[], total = tarefas.length) {
  const consultas: unknown[] = [];
  const patches: { id: string; corpo: unknown }[] = [];
  servidor.use(
    http.post("*/v1/clicknm/consulta-tarefas", async ({ request }) => {
      consultas.push(await request.json());
      return HttpResponse.json({
        total,
        grupos: [{ chave: "todas", rotulo: "Todas", total: tarefas.length, tarefas }],
      });
    }),
    http.patch("*/v1/tarefas/:id", async ({ request, params }) => {
      patches.push({ id: String(params.id), corpo: await request.json() });
      return HttpResponse.json({});
    }),
  );
  const aoAbrirTarefa = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const { unmount } = render(
    <QueryClientProvider client={queryClient}>
      <GanttDaVisualizacao dono={DONO} config={{}} aoAbrirTarefa={aoAbrirTarefa} />
    </QueryClientProvider>,
  );
  return { consultas, patches, aoAbrirTarefa, unmount };
}

const peticao = { ...tarefa(TAREFA, "Protocolar petição", A_FAZER), inicio: dia(0), prazo: dia(3) };
const audiencia = {
  ...tarefa(TAREFA_2, "Preparar audiência", A_FAZER),
  prazo: dia(6),
  bloqueadaPor: [TAREFA],
};

describe("Gantt da visualização", () => {
  it("pede o período da janela com as dependências e mostra barra, marco e seta", async () => {
    const { consultas } = montar([peticao, audiencia]);
    expect(
      await screen.findByRole("button", { name: /Protocolar petição, de / }, { timeout: 5000 }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: /Preparar audiência, marco em / })).toBeTruthy();
    expect(
      screen.getByRole("img", { name: "Preparar audiência depende de Protocolar petição" }),
    ).toBeTruthy();
    const inicio = inicioDaJanela("semana", diaDaData(new Date(hoje).toISOString()));
    expect(consultas[0]).toMatchObject({
      comDependencias: true,
      periodo: { de: textoDoDia(inicio), ate: textoDoDia(inicio + 83) },
    });
  });

  it("arrastar a barra anda as duas datas; puxar a ponta muda só o prazo", async () => {
    const { patches } = montar([peticao]);
    const barra = await screen.findByRole(
      "button",
      { name: /Protocolar petição, de / },
      { timeout: 5000 },
    );
    // semana: 18 px por dia; 36 px = 2 dias
    fireEvent.mouseDown(barra, { clientX: 100 });
    fireEvent.mouseMove(window, { clientX: 136 });
    fireEvent.mouseUp(window, { clientX: 136 });
    await vi.waitFor(() => expect(patches).toHaveLength(1));
    expect(patches[0]).toEqual({ id: TAREFA, corpo: { inicio: dia(2), prazo: dia(5) } });

    const ponta = screen.getByRole("separator", { name: "Mudar o prazo de Protocolar petição" });
    fireEvent.mouseDown(ponta, { clientX: 100 });
    fireEvent.mouseUp(window, { clientX: 82 });
    await vi.waitFor(() => expect(patches).toHaveLength(2));
    expect(patches[1]).toEqual({ id: TAREFA, corpo: { prazo: dia(2) } });
  });

  it("clicar sem arrastar abre a tarefa", async () => {
    const { aoAbrirTarefa, patches } = montar([audiencia]);
    const marco = await screen.findByRole("button", { name: /Preparar audiência, marco/ });
    fireEvent.mouseDown(marco, { clientX: 50 });
    fireEvent.mouseUp(window, { clientX: 52 });
    fireEvent.click(marco);
    expect(aoAbrirTarefa).toHaveBeenCalledTimes(1);
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA_2);
    expect(patches).toHaveLength(0);
  });

  it("a barra e o marco são botões: Enter (o clique do teclado) abre; depois de arrastar, não", async () => {
    const { aoAbrirTarefa } = montar([peticao, audiencia]);
    const barra = await screen.findByRole("button", { name: /Protocolar petição, de / });
    barra.focus();
    expect(document.activeElement).toBe(barra);
    fireEvent.click(barra);
    expect(aoAbrirTarefa).toHaveBeenLastCalledWith(TAREFA);
    fireEvent.click(screen.getByRole("button", { name: /Preparar audiência, marco/ }));
    expect(aoAbrirTarefa).toHaveBeenLastCalledWith(TAREFA_2);
    fireEvent.mouseDown(barra, { clientX: 100 });
    fireEvent.mouseUp(window, { clientX: 136 });
    fireEvent.click(barra);
    expect(aoAbrirTarefa).toHaveBeenCalledTimes(2);
  });

  it("tira os listeners do arraste quando a barra sai da tela no meio do arraste", async () => {
    const { unmount } = montar([peticao]);
    const barra = await screen.findByRole("button", { name: /Protocolar petição, de / });
    const tirar = vi.spyOn(window, "removeEventListener");
    fireEvent.mouseDown(barra, { clientX: 100 });
    unmount();
    const tirados = tirar.mock.calls.map((c) => c[0]);
    expect(tirados).toEqual(expect.arrayContaining(["mousemove", "mouseup"]));
    tirar.mockRestore();
  });

  it("acima de 500 tarefas no período, avisa para refinar o filtro", async () => {
    montar([peticao], 742);
    expect(await screen.findByText("Mostrando 500 de 742 tarefas; refine o filtro")).toBeTruthy();
  });

  it("sem tarefa com data no período, diz isso", async () => {
    montar([tarefa(TAREFA, "Sem data", A_FAZER)]);
    expect(
      await screen.findByText("Nenhuma tarefa com início ou prazo neste período"),
    ).toBeTruthy();
  });
});
