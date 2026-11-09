import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Campo, CampoEmVigor } from "../../api/campos";
import { A_FAZER, LISTA, PASTA, TAREFA, espaco, tarefa } from "../../teste/dados";
import { semTempo } from "../../teste/tempo";
import { apoio, consulta, grupo, visualizacoes } from "../../teste/visualizacao";
import { TelaDoClickNM } from "../tela-do-clicknm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CAMPO_1 = "f0000000-0000-4000-8000-000000000001";
const CAMPO_2 = "f0000000-0000-4000-8000-000000000002";

function campo(id: string, nome: string, extra?: Partial<Campo>): Campo {
  return {
    id,
    nome,
    tipo: "numero",
    config: { casas: 0 },
    obrigatorio: false,
    dono: { tipo: "escritorio" },
    ...extra,
  };
}

const arvore = http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] }));
const tarefas = [
  visualizacoes(),
  consulta([grupo(A_FAZER, "A fazer", [tarefa(TAREFA, "Tarefa de exemplo", A_FAZER)])]),
  ...apoio,
];

function doEscritorio(itens: Campo[], lixeira: Campo[] = []) {
  return http.get("*/v1/clicknm/campos", ({ request }) =>
    HttpResponse.json({
      itens: new URL(request.url).searchParams.get("apagados") === "true" ? lixeira : itens,
    }),
  );
}

function montar(handlers: RequestHandler[], listaId?: string) {
  servidor.use(...handlers, ...semTempo, arvore, ...tarefas);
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

async function abrirGerenciador() {
  fireEvent.click(await screen.findByRole("button", { name: "Campos" }));
  return screen.findByRole("region", { name: "Campos" });
}

describe("gerenciador de campos", () => {
  it("mostra onde vale cada campo e cria uma lista suspensa na pasta", async () => {
    const corpos: unknown[] = [];
    const usado = campo(CAMPO_1, "Honorários", {
      tipo: "moeda",
      config: { moeda: "BRL" },
      usos: { listas: 2, valores: 7 },
    });
    const criar = http.post("*/v1/clicknm/campos", async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json(campo(CAMPO_2, "Fase"), { status: 201 });
    });
    montar([doEscritorio([usado]), criar]);
    const tela = await abrirGerenciador();
    expect(
      await within(tela).findByText("Moeda · Escritório (só onde for acrescentado)"),
    ).toBeTruthy();
    expect(within(tela).getByText(/acrescentado em 2 listas · 7 tarefas com valor/)).toBeTruthy();
    fireEvent.click(within(tela).getByRole("button", { name: "Criar campo" }));
    const form = within(tela).getByRole("form", { name: "Campo novo" });
    fireEvent.change(within(form).getByRole("textbox", { name: "Nome" }), {
      target: { value: "Fase" },
    });
    fireEvent.change(within(form).getByRole("combobox", { name: "Tipo" }), {
      target: { value: "lista_suspensa" },
    });
    fireEvent.change(within(form).getByRole("combobox", { name: "Onde vale" }), {
      target: { value: `pasta:${PASTA}` },
    });
    fireEvent.click(within(form).getByRole("button", { name: "+ Adicionar opção" }));
    fireEvent.click(within(form).getByRole("button", { name: "+ Adicionar opção" }));
    fireEvent.change(within(form).getByRole("textbox", { name: "Nome da opção 1" }), {
      target: { value: "Inicial" },
    });
    fireEvent.change(within(form).getByRole("textbox", { name: "Nome da opção 2" }), {
      target: { value: "Recurso" },
    });
    fireEvent.click(within(form).getByRole("button", { name: "Subir Recurso" }));
    fireEvent.click(within(form).getByRole("button", { name: "Criar campo" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toEqual({
      nome: "Fase",
      tipo: "lista_suspensa",
      obrigatorio: false,
      dono: { tipo: "pasta", id: PASTA },
      config: {
        opcoes: [
          { nome: "Recurso", cor: "#6b7280" },
          { nome: "Inicial", cor: "#6b7280" },
        ],
      },
    });
  });
});

describe("fórmula", () => {
  it("insere {id} na fórmula e mostra o 422 perto da expressão", async () => {
    const formula = campo(CAMPO_2, "Total", { tipo: "formula", config: { expressao: "2 * " } });
    const editar = http.patch("*/v1/clicknm/campos/:id", () =>
      HttpResponse.json(
        { title: "Fórmula inválida", detail: "A fórmula cita um campo que não é de número" },
        { status: 422 },
      ),
    );
    montar([doEscritorio([campo(CAMPO_1, "Horas"), formula]), editar]);
    const tela = await abrirGerenciador();
    fireEvent.click(await within(tela).findByRole("button", { name: "Editar Total" }));
    expect(within(tela).getByText(/o tipo não muda depois de criado/)).toBeTruthy();
    expect(within(tela).queryByRole("combobox", { name: "Tipo" })).toBeNull();
    const seletor = within(tela).getByRole("combobox", { name: "Inserir campo na fórmula" });
    await within(seletor).findByRole("option", { name: "Horas" });
    expect(within(seletor).queryByRole("option", { name: "Total" })).toBeNull();
    fireEvent.change(seletor, { target: { value: CAMPO_1 } });
    const expressao = within(tela).getByRole("textbox", { name: "Expressão" });
    expect((expressao as HTMLTextAreaElement).value).toBe(`2 * {${CAMPO_1}}`);
    fireEvent.click(within(tela).getByRole("button", { name: "Gravar campo" }));
    expect(
      await within(tela).findByText("A fórmula cita um campo que não é de número"),
    ).toBeTruthy();
    expect(expressao.getAttribute("aria-invalid")).toBe("true");
  });
});

describe("apagar e restaurar", () => {
  it("apagar campo com valores pede confirmação e repete com confirmar=true", async () => {
    const pedidos: (string | null)[] = [];
    const apagar = http.delete("*/v1/clicknm/campos/:id", ({ request }) => {
      const confirmar = new URL(request.url).searchParams.get("confirmar");
      pedidos.push(confirmar);
      if (confirmar === "true") return new HttpResponse(null, { status: 204 });
      return HttpResponse.json({ title: "Campo com valores", valores: 3 }, { status: 409 });
    });
    montar([doEscritorio([campo(CAMPO_1, "Horas")]), apagar]);
    const tela = await abrirGerenciador();
    fireEvent.click(await within(tela).findByRole("button", { name: "Editar Horas" }));
    fireEvent.click(within(tela).getByRole("button", { name: "Apagar campo" }));
    expect(
      await within(tela).findByText("Este campo tem 3 valores. Apagar mesmo assim?"),
    ).toBeTruthy();
    fireEvent.click(within(tela).getByRole("button", { name: "Apagar mesmo assim" }));
    await waitFor(() => expect(pedidos).toEqual([null, "true"]));
    await waitFor(() => expect(within(tela).queryByRole("form")).toBeNull());
  });

  it("restaura da lixeira", async () => {
    const restaurar = vi.fn(() => HttpResponse.json(campo(CAMPO_1, "Horas")));
    const apagado = campo(CAMPO_1, "Horas", { apagadoEm: "2026-11-05T12:00:00Z" });
    montar([
      doEscritorio([], [apagado]),
      http.post("*/v1/clicknm/campos/:id/restaurar", restaurar),
    ]);
    const tela = await abrirGerenciador();
    expect(
      await within(tela).findByText("O escritório ainda não criou nenhum campo."),
    ).toBeTruthy();
    fireEvent.click(within(tela).getByRole("button", { name: "Lixeira" }));
    fireEvent.click(await within(tela).findByRole("button", { name: "Restaurar Horas" }));
    await waitFor(() => expect(restaurar).toHaveBeenCalledTimes(1));
  });
});

describe("campos da lista", () => {
  const emVigor: CampoEmVigor[] = [
    { ...campo(CAMPO_1, "Comarca", { tipo: "texto", config: {} }), origem: "espaco" },
    { ...campo(CAMPO_2, "Horas"), origem: "adicionado" },
  ];
  const daLista = http.get("*/v1/clicknm/listas/:id/campos", () =>
    HttpResponse.json({ itens: emVigor }),
  );

  it("mostra a origem, tira só o acrescentado e adiciona um existente", async () => {
    const tirar = vi.fn(() => new HttpResponse(null, { status: 204 }));
    const acrescentados: unknown[] = [];
    const outro = campo("f0000000-0000-4000-8000-000000000003", "Valor da causa", {
      tipo: "moeda",
    });
    const acrescentar = http.put("*/v1/clicknm/listas/:id/campos/:campoId", ({ params }) => {
      acrescentados.push({ id: params.id, campoId: params.campoId });
      return HttpResponse.json({ ...outro, origem: "adicionado" });
    });
    montar(
      [
        daLista,
        doEscritorio([...emVigor, outro]),
        acrescentar,
        http.delete("*/v1/clicknm/listas/:id/campos/:campoId", tirar),
      ],
      LISTA,
    );
    const pagina = await screen.findByRole("region", { name: "Entrada" });
    fireEvent.click(within(pagina).getByRole("button", { name: "Campos" }));
    const tela = await screen.findByRole("region", { name: "Campos de Entrada" });
    expect(await within(tela).findByText("do espaço")).toBeTruthy();
    expect(within(tela).getByText("acrescentado")).toBeTruthy();
    expect(within(tela).queryByRole("button", { name: "Tirar Comarca desta lista" })).toBeNull();
    fireEvent.click(within(tela).getByRole("button", { name: "Tirar Horas desta lista" }));
    await waitFor(() => expect(tirar).toHaveBeenCalledTimes(1));
    const adicionar = within(tela).getByRole("combobox", { name: "Adicionar existente" });
    await within(adicionar).findByRole("option", { name: "Valor da causa (Moeda)" });
    expect(within(adicionar).queryByRole("option", { name: /Comarca/ })).toBeNull();
    fireEvent.change(adicionar, { target: { value: outro.id } });
    await waitFor(() => expect(acrescentados).toEqual([{ id: LISTA, campoId: outro.id }]));
    fireEvent.click(within(tela).getByRole("button", { name: "Criar campo nesta lista" }));
    expect(within(tela).queryByRole("combobox", { name: "Onde vale" })).toBeNull();
  });
});
