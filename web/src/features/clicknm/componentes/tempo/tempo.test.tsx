import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Lancamento } from "../../api/tempo";
import { PESSOA, TAREFA, ficha } from "../../teste/dados";
import { FaixaDoCronometro } from "./faixa-do-cronometro";
import { SecaoTempo } from "./secao-tempo";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const OUTRA = "90000000-0000-4000-8000-000000000002";
const LANCAMENTO = "a0000000-0000-4000-8000-000000000001";

function lancamento(extra?: Partial<Lancamento>): Lancamento {
  return {
    id: LANCAMENTO,
    tarefaId: TAREFA,
    usuario: { id: PESSOA, nome: "Pessoa exemplo" },
    inicio: "2026-11-06T13:00:00Z",
    fim: "2026-11-06T14:15:00Z",
    duracaoSeg: 4500,
    faturavel: true,
    tags: ["audiência"],
    origem: "pessoa",
    criadoEm: "2026-11-06T14:15:00Z",
    ...extra,
  };
}

function base(papel = "atendente", lancamentos: Lancamento[] = []) {
  return [
    http.get("*/v1/eu", () => HttpResponse.json({ id: PESSOA, nome: "Pessoa exemplo", papel })),
    http.get("*/v1/usuarios", () =>
      HttpResponse.json({
        itens: [
          { id: PESSOA, nome: "Pessoa exemplo", papel },
          { id: OUTRA, nome: "Outra pessoa", papel: "atendente" },
        ],
      }),
    ),
    http.get("*/v1/clicknm/cronometro", () => new HttpResponse(null, { status: 204 })),
    http.get("*/v1/tarefas/:id/tempo", () => HttpResponse.json({ itens: lancamentos })),
  ];
}

function montar(handlers: RequestHandler[], dados = ficha()) {
  servidor.use(...handlers);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <SecaoTempo tarefa={dados} />
    </QueryClientProvider>,
  );
}

function gravando(metodo: "post" | "patch" | "put", rota: string, resposta: object = {}) {
  const corpos: unknown[] = [];
  const handler = http[metodo](rota, async ({ request }) => {
    corpos.push(await request.json());
    return HttpResponse.json(resposta, { status: metodo === "post" ? 201 : 200 });
  });
  return { corpos, handler };
}

describe("seção Tempo: totais, estimativas e cronômetro", () => {
  it("mostra os totais com e sem subtarefas e o lançado por pessoa", async () => {
    const tempo = {
      lancadoSeg: 4500,
      lancadoComSubtarefasSeg: 9000,
      estimativaMin: 120,
      porPessoa: [{ usuarioId: PESSOA, lancadoSeg: 4500, estimativaMin: 90 }],
    };
    montar(base(), ficha({ tempo, responsaveis: [{ id: PESSOA, nome: "Pessoa exemplo" }] }));
    expect((await screen.findAllByText("1h 15m")).length).toBe(2);
    expect(screen.getByText(/com subtarefas 2h 30m/)).toBeTruthy();
    expect(screen.getByText("2h")).toBeTruthy();
    expect(screen.getByText(/com subtarefas sem estimativa/)).toBeTruthy();
    const campo = screen.getByRole("textbox", { name: "Estimativa de Pessoa exemplo em minutos" });
    expect((campo as HTMLInputElement).value).toBe("90");
    expect(await screen.findByText("Nenhum tempo lançado nesta tarefa.")).toBeTruthy();
  });

  it("grava a estimativa do responsável com o PUT da lista inteira", async () => {
    const { corpos, handler } = gravando("put", "*/v1/tarefas/:id/estimativas", ficha().tempo);
    const responsaveis = [
      { id: PESSOA, nome: "Pessoa exemplo" },
      { id: OUTRA, nome: "Outra pessoa" },
    ];
    const tempo = {
      lancadoSeg: 0,
      lancadoComSubtarefasSeg: 0,
      porPessoa: [
        { usuarioId: PESSOA, lancadoSeg: 0 },
        { usuarioId: OUTRA, lancadoSeg: 0, estimativaMin: 30 },
      ],
    };
    montar([...base(), handler], ficha({ responsaveis, tempo }));
    const campo = await screen.findByRole("textbox", {
      name: "Estimativa de Pessoa exemplo em minutos",
    });
    fireEvent.change(campo, { target: { value: "60" } });
    fireEvent.blur(campo);
    await waitFor(() =>
      expect(corpos).toEqual([
        {
          itens: [
            { usuarioId: PESSOA, minutos: 60 },
            { usuarioId: OUTRA, minutos: 30 },
          ],
        },
      ]),
    );
  });

  it("inicia o cronômetro na tarefa", async () => {
    let iniciou = false;
    const iniciar = http.post("*/v1/tarefas/:id/cronometro", () => {
      iniciou = true;
      const ativo = { lancamentoId: LANCAMENTO, inicio: "2026-11-06T13:00:00Z" };
      return HttpResponse.json(
        { ativo: { ...ativo, tarefa: { id: TAREFA, descricao: "Tarefa de exemplo" } } },
        { status: 201 },
      );
    });
    montar([...base(), iniciar]);
    const botao = await screen.findByRole("button", { name: "Iniciar cronômetro" });
    await waitFor(() => expect((botao as HTMLButtonElement).disabled).toBe(false));
    fireEvent.click(botao);
    await waitFor(() => expect(iniciou).toBe(true));
  });
});

describe("seção Tempo: lançamento manual", () => {
  it("lança tempo em texto; o 422 de duração aparece embaixo do campo", async () => {
    const recusa = http.post("*/v1/tarefas/:id/tempo", () =>
      HttpResponse.json(
        { status: 422, title: "Duração não entendida", detail: "duracao" },
        { status: 422, headers: { "Content-Type": "application/problem+json" } },
      ),
    );
    montar([...base(), recusa]);
    fireEvent.click(await screen.findByRole("button", { name: "Lançar tempo" }));
    fireEvent.change(screen.getByRole("textbox", { name: "Duração" }), {
      target: { value: "uma hora" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Lançar tempo" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Duração não entendida");
    expect(screen.getByRole("textbox", { name: "Duração" }).getAttribute("aria-invalid")).toBe(
      "true",
    );
  });

  it("manda duração, nota, tags e faturável com a chave de idempotência", async () => {
    const chaves: (string | null)[] = [];
    const { corpos, handler } = gravando("post", "*/v1/tarefas/:id/tempo", lancamento());
    const espiao = http.post("*/v1/tarefas/:id/tempo", ({ request }) => {
      chaves.push(request.headers.get("Idempotency-Key"));
    });
    montar([...base(), espiao, handler]);
    fireEvent.click(await screen.findByRole("button", { name: "Lançar tempo" }));
    expect(screen.queryByRole("combobox", { name: "Lançar por" })).toBeNull();
    fireEvent.change(screen.getByRole("textbox", { name: "Duração" }), {
      target: { value: "1,5h" },
    });
    fireEvent.change(screen.getByRole("textbox", { name: "Nota do lançamento" }), {
      target: { value: "Revisão da petição" },
    });
    fireEvent.change(screen.getByRole("textbox", { name: "Tags do lançamento" }), {
      target: { value: "audiência, prazo" },
    });
    fireEvent.click(screen.getByRole("checkbox", { name: "Faturável" }));
    fireEvent.click(screen.getByRole("button", { name: "Lançar tempo" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toEqual({
      duracao: "1,5h",
      notas: "Revisão da petição",
      tags: ["audiência", "prazo"],
      faturavel: true,
    });
    expect(chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("gestor lança por outra pessoa da equipe", async () => {
    const { corpos, handler } = gravando("post", "*/v1/tarefas/:id/tempo", lancamento());
    montar([...base("gestor"), handler]);
    fireEvent.click(await screen.findByRole("button", { name: "Lançar tempo" }));
    fireEvent.change(await screen.findByRole("combobox", { name: "Lançar por" }), {
      target: { value: OUTRA },
    });
    fireEvent.change(screen.getByRole("textbox", { name: "Duração" }), { target: { value: "90" } });
    fireEvent.click(screen.getByRole("button", { name: "Lançar tempo" }));
    await waitFor(() =>
      expect(corpos).toEqual([{ duracao: "90", tags: [], faturavel: false, usuarioId: OUTRA }]),
    );
  });
});

describe("lista de lançamentos", () => {
  it("dono edita a duração e tira a nota", async () => {
    const { corpos, handler } = gravando("patch", "*/v1/clicknm/tempo/:id", lancamento());
    montar([...base("atendente", [lancamento({ notas: "Nota antiga" })]), handler]);
    const lista = await screen.findByRole("list", { name: "Lançamentos" });
    expect(within(lista).getByText("Faturável")).toBeTruthy();
    fireEvent.click(within(lista).getByRole("button", { name: "Editar" }));
    expect((screen.getByRole("textbox", { name: "Duração" }) as HTMLInputElement).value).toBe(
      "1h 15m",
    );
    fireEvent.change(screen.getByRole("textbox", { name: "Duração" }), { target: { value: "2h" } });
    fireEvent.change(screen.getByRole("textbox", { name: "Nota do lançamento" }), {
      target: { value: "" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gravar lançamento" }));
    await waitFor(() =>
      expect(corpos).toEqual([
        { duracao: "2h", notas: null, tags: ["audiência"], faturavel: true },
      ]),
    );
  });

  it("mudar só a nota não manda a duração (não perde os segundos)", async () => {
    const { corpos, handler } = gravando("patch", "*/v1/clicknm/tempo/:id", lancamento());
    montar([...base("atendente", [lancamento({ duracaoSeg: 4530 })]), handler]);
    const lista = await screen.findByRole("list", { name: "Lançamentos" });
    fireEvent.click(within(lista).getByRole("button", { name: "Editar" }));
    fireEvent.change(screen.getByRole("textbox", { name: "Nota do lançamento" }), {
      target: { value: "Nova nota" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gravar lançamento" }));
    await waitFor(() =>
      expect(corpos).toEqual([{ notas: "Nova nota", tags: ["audiência"], faturavel: true }]),
    );
  });

  it("apaga depois de confirmar; o de outra pessoa não tem ações para o atendente", async () => {
    let apagado = "";
    const apagar = http.delete("*/v1/clicknm/tempo/:id", ({ params }) => {
      apagado = String(params.id);
      return new HttpResponse(null, { status: 204 });
    });
    const deOutra = lancamento({
      id: "a0000000-0000-4000-8000-000000000002",
      usuario: { id: OUTRA, nome: "Outra pessoa" },
    });
    montar([...base("atendente", [lancamento(), deOutra]), apagar]);
    const lista = await screen.findByRole("list", { name: "Lançamentos" });
    expect(within(lista).getAllByRole("button", { name: "Editar" })).toHaveLength(1);
    fireEvent.click(within(lista).getByRole("button", { name: "Apagar" }));
    fireEvent.click(within(lista).getByRole("button", { name: "Apagar lançamento" }));
    await waitFor(() => expect(apagado).toBe(LANCAMENTO));
  });

  it("o cronômetro correndo aparece sem editar nem apagar", async () => {
    const correndo = lancamento({ fim: undefined, duracaoSeg: undefined });
    montar(base("admin", [correndo]));
    const lista = await screen.findByRole("list", { name: "Lançamentos" });
    expect(within(lista).getByText("Correndo")).toBeTruthy();
    expect(within(lista).queryByRole("button", { name: "Editar" })).toBeNull();
  });
});

describe("faixa do cronômetro", () => {
  function montarFaixa(handlers: RequestHandler[]) {
    servidor.use(...handlers);
    const aoAbrirTarefa = vi.fn();
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <FaixaDoCronometro aoAbrirTarefa={aoAbrirTarefa} />
      </QueryClientProvider>,
    );
    return aoAbrirTarefa;
  }

  it("mostra a tarefa e o tempo correndo; Parar chama a rota e abre a tarefa no nome", async () => {
    let parou = false;
    const inicio = new Date(Date.now() - 249_000).toISOString();
    const aoAbrirTarefa = montarFaixa([
      http.get("*/v1/clicknm/cronometro", () =>
        HttpResponse.json({
          lancamentoId: LANCAMENTO,
          inicio,
          tarefa: { id: TAREFA, descricao: "Protocolar petição" },
        }),
      ),
      http.post("*/v1/clicknm/cronometro/parar", () => {
        parou = true;
        return HttpResponse.json(lancamento());
      }),
    ]);
    const faixa = await screen.findByRole("status", { name: "Cronômetro ativo" });
    expect(within(faixa).getByText(/^0:04:(09|10)$/)).toBeTruthy();
    fireEvent.click(within(faixa).getByRole("button", { name: "Protocolar petição" }));
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA);
    fireEvent.click(within(faixa).getByRole("button", { name: "Parar cronômetro" }));
    await waitFor(() => expect(parou).toBe(true));
  });

  it("sem cronômetro (204) não mostra nada", async () => {
    let pediu = false;
    montarFaixa([
      http.get("*/v1/clicknm/cronometro", () => {
        pediu = true;
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    await waitFor(() => expect(pediu).toBe(true));
    expect(screen.queryByRole("status", { name: "Cronômetro ativo" })).toBeNull();
  });
});
