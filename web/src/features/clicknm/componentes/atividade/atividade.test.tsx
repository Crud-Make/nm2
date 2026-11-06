import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Comentario, ItemAtividade } from "../../api/atividade";
import { A_FAZER, ANDAMENTO, LISTA, STATUS, TAREFA, espaco } from "../../teste/dados";
import { AtividadeDaTarefa } from "./atividade-da-tarefa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// exemplos com cara de exemplo, só para os testes
const EU = { id: "a0000000-0000-4000-8000-000000000001", nome: "Ana Exemplo" };
const BIA = { id: "a0000000-0000-4000-8000-000000000002", nome: "Bia Exemplo" };

function comentario(extra?: Partial<Comentario>): Comentario {
  return {
    id: "c0000000-0000-4000-8000-000000000001",
    tarefaId: TAREFA,
    autor: EU,
    texto: "Cliente mandou o RG",
    mencionados: [],
    reacoes: [],
    anexos: [],
    respostas: 0,
    criadoEm: "2026-11-05T13:00:00Z",
    ...extra,
  };
}

const doComentario = (c: Comentario): ItemAtividade => ({
  tipo: "comentario",
  em: c.criadoEm,
  comentario: c,
});
const mudancaDeStatus: ItemAtividade = {
  tipo: "historico",
  em: "2026-11-05T12:00:00Z",
  historico: {
    id: "h1",
    campo: "statusId",
    antes: A_FAZER,
    depois: ANDAMENTO,
    autor: BIA,
    fonte: "pessoa",
    em: "2026-11-05T12:00:00Z",
  },
};

const base = [
  http.get("*/v1/eu", () =>
    HttpResponse.json({
      ...EU,
      email: "ana@exemplo.test",
      papel: "atendente",
      escritorio: { id: "x", nome: "Escritório exemplo" },
    }),
  ),
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({
      itens: [
        { ...EU, papel: "atendente" },
        { ...BIA, papel: "gestor" },
      ],
    }),
  ),
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] })),
  http.get("*/v1/clicknm/listas/:id/status", () =>
    HttpResponse.json({ herdado: true, donoTipo: "espaco", donoId: "x", itens: STATUS }),
  ),
  http.get("*/v1/clicknm/tipos-tarefa", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/clicknm/espacos/:id/tags", () => HttpResponse.json({ itens: [] })),
];

const atividade = (itens: ItemAtividade[], temMais = false) =>
  http.get("*/v1/tarefas/:id/atividade", () => HttpResponse.json({ itens, temMais }));

function montar(handlers: RequestHandler[]) {
  servidor.use(...base, ...handlers);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <AtividadeDaTarefa tarefaId={TAREFA} listaId={LISTA} />
    </QueryClientProvider>,
  );
}

describe("aba Atividade", () => {
  it("junta comentário e histórico legível; o filtro vai na consulta", async () => {
    const filtros: (string | null)[] = [];
    montar([
      http.get("*/v1/tarefas/:id/atividade", ({ request }) => {
        filtros.push(new URL(request.url).searchParams.get("filtro"));
        return HttpResponse.json({
          itens: [doComentario(comentario()), mudancaDeStatus],
          temMais: false,
        });
      }),
    ]);
    expect(await screen.findByText("Cliente mandou o RG")).toBeTruthy();
    expect(
      await screen.findByText("Bia Exemplo mudou o status de A fazer para Em andamento"),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Histórico" }));
    await waitFor(() => expect(filtros).toEqual(["tudo", "historico"]));
  });

  it("sem nada diz isso; erro diz o que houve e tenta de novo", async () => {
    montar([atividade([])]);
    expect(
      await screen.findByText("Nenhum comentário nem mudança nesta tarefa ainda."),
    ).toBeTruthy();
    servidor.use(
      http.get("*/v1/tarefas/:id/atividade", () => HttpResponse.json({}, { status: 500 })),
    );
    fireEvent.click(screen.getByRole("button", { name: "Comentários" }));
    expect(
      await screen.findByText("Não foi possível carregar a atividade da tarefa."),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });

  it("carregar mais pede as anteriores ao último item", async () => {
    const cursores: (string | null)[] = [];
    montar([
      http.get("*/v1/tarefas/:id/atividade", ({ request }) => {
        const antesDe = new URL(request.url).searchParams.get("antesDe");
        cursores.push(antesDe);
        const itens =
          antesDe === null
            ? [mudancaDeStatus]
            : [doComentario(comentario({ texto: "Mais antigo" }))];
        return HttpResponse.json({ itens, temMais: antesDe === null });
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Carregar mais antigas" }));
    expect(await screen.findByText("Mais antigo")).toBeTruthy();
    expect(cursores).toEqual([null, mudancaDeStatus.em]);
  });

  it("comenta com menção e atribuição", async () => {
    const corpos: unknown[] = [];
    montar([
      atividade([]),
      http.post("*/v1/tarefas/:id/comentarios", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(comentario(), { status: 201 });
      }),
    ]);
    const campo = await screen.findByRole("textbox", { name: "Comentário" });
    fireEvent.change(campo, { target: { value: "Ver com @Bi", selectionStart: 11 } });
    fireEvent.click(await screen.findByRole("button", { name: "Bia Exemplo" }));
    fireEvent.change(screen.getByRole("combobox", { name: "Atribuir a" }), {
      target: { value: BIA.id },
    });
    fireEvent.click(screen.getByRole("button", { name: "Comentar" }));
    await waitFor(() =>
      expect(corpos).toEqual([
        { texto: "Ver com @Bia Exemplo", mencionados: [BIA.id], atribuidoA: BIA.id, anexoIds: [] },
      ]),
    );
  });
});

describe("comentário", () => {
  it("abre as respostas pelo paiId; editar e apagar só no próprio", async () => {
    const pais: (string | null)[] = [];
    const resposta = comentario({
      id: "c2",
      paiId: "c0000000-0000-4000-8000-000000000001",
      autor: BIA,
      texto: "RG conferido",
    });
    montar([
      atividade([doComentario(comentario({ respostas: 1 }))]),
      http.get("*/v1/tarefas/:id/comentarios", ({ request }) => {
        pais.push(new URL(request.url).searchParams.get("paiId"));
        return HttpResponse.json({ itens: [resposta] });
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Ver 1 resposta" }));
    const daBia = await screen.findByRole("article", { name: "Comentário de Bia Exemplo" });
    expect(within(daBia).getByText("RG conferido")).toBeTruthy();
    expect(within(daBia).queryByRole("button", { name: "Editar" })).toBeNull();
    const meu = screen.getAllByRole("article", { name: "Comentário de Ana Exemplo" })[0];
    expect(meu && within(meu).getAllByRole("button", { name: "Editar" }).length).toBeGreaterThan(0);
    expect(pais).toEqual(["c0000000-0000-4000-8000-000000000001"]);
  });

  it("reage, resolve o atribuído e explica o 403 ao apagar", async () => {
    const pedidos: string[] = [];
    montar([
      atividade([doComentario(comentario({ atribuidoA: BIA }))]),
      http.put("*/v1/clicknm/comentarios/:id/reacoes/:emoji", ({ params }) => {
        pedidos.push(`reagir ${String(params.emoji)}`);
        return HttpResponse.json(comentario());
      }),
      http.patch("*/v1/clicknm/comentarios/:id", async ({ request }) => {
        pedidos.push(`mudar ${JSON.stringify(await request.json())}`);
        return HttpResponse.json(comentario());
      }),
      http.delete("*/v1/clicknm/comentarios/:id", () => HttpResponse.json({}, { status: 403 })),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Reagir" }));
    fireEvent.click(screen.getByRole("button", { name: "Reagir com 👍" }));
    fireEvent.click(screen.getByRole("button", { name: "Resolver comentário" }));
    await waitFor(() => expect(pedidos).toEqual(["reagir 👍", 'mudar {"resolvido":true}']));
    fireEvent.click(screen.getByRole("button", { name: "Apagar" }));
    fireEvent.click(screen.getByRole("button", { name: "Apagar comentário" }));
    expect(
      await screen.findByText("Só quem escreveu pode mudar ou apagar este comentário."),
    ).toBeTruthy();
  });
});
