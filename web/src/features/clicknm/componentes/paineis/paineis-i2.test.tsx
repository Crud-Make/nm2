import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { ComentarioDoPainel } from "../../api/comentarios-painel";
import type { CardPainel, ConsultaCard } from "../../api/paineis";
import type { Visualizacao } from "../../api/visualizacoes";
import { ESPACO, LISTA, PASTA, PESSOA, espaco, lista } from "../../teste/dados";
import { apoio, vis, visualizacoes } from "../../teste/visualizacao";
import { PaginaDoNo } from "../visualizacoes/pagina-do-no";
import { AbrirPainel, EditarLayoutDoPainel } from "./tela-de-layout";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const VIS = "d0000000-0000-4000-8000-000000000009";
const OUTRA = "90000000-0000-4000-8000-000000000002";
const META = "a0000000-0000-4000-8000-000000000001";
const id = (n: number) => `c0000000-0000-4000-8000-0000000000${String(n).padStart(2, "0")}`;

// a pasta do espaço exemplo vira pasta de sprints: uma lista com sprint
const arvore = http.get("*/v1/clicknm/arvore", () =>
  HttpResponse.json({
    espacos: [
      espaco({
        pastas: [
          {
            id: PASTA,
            espacoId: ESPACO,
            nome: "Sprints",
            cor: "#6b7280",
            statusProprios: false,
            listas: [
              lista(LISTA, "Sprint 1", {
                pastaId: PASTA,
                sprint: { numero: 1, inicio: "2026-11-02", fim: "2026-11-08", estado: "atual" },
              }),
            ],
          },
        ],
        listas: [],
      }),
    ],
  }),
);

const base = [
  arvore,
  http.get("*/v1/eu", () =>
    HttpResponse.json({ id: PESSOA, nome: "Pessoa exemplo", email: "a@b.c", papel: "atendente" }),
  ),
  ...apoio,
];

const painel = (cards: CardPainel[], extra?: Partial<Visualizacao>) =>
  vis({
    id: VIS,
    tipo: "painel",
    nome: "Painel",
    dono: { tipo: "pasta", id: PASTA },
    config: { cards },
    ...extra,
  });

function consultaCard(corpos: ConsultaCard[] = []) {
  return http.post("*/v1/clicknm/consulta-card", async ({ request }) => {
    const corpo = (await request.json()) as ConsultaCard;
    corpos.push(corpo);
    if (corpo.card.tipo === "metas") {
      const meta = { id: META, numero: 3, nome: "Fechar 20 acordos", cor: "#2563eb" };
      return HttpResponse.json({
        tipo: "metas",
        metas: [{ ...meta, progresso: 0.4, prazo: "2026-11-30" }],
      });
    }
    if (corpo.card.tipo === "sprint" && corpo.card.modo === "velocidade") {
      return HttpResponse.json({ tipo: "sprint", sprints: [], velocidade: 12 });
    }
    const s = (numero: number, total: number, concluido: number) => ({
      numero,
      nome: `Sprint ${numero}`,
      estado: "fechada",
      total,
      concluido,
      previsao: total,
    });
    return HttpResponse.json({ tipo: "sprint", sprints: [s(1, 20, 18), s(2, 15, 5)] });
  });
}

const sprintsDaPasta = http.get("*/v1/clicknm/pastas/:id/sprints", () =>
  HttpResponse.json({ config: { pastaId: PASTA, medida: "pontos" }, sprints: [], velocidade: 12 }),
);

function montar(handlers: RequestHandler[], filho?: ReactNode) {
  servidor.use(...handlers, ...base);
  const aoEditarLayout = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      {filho ?? (
        <PaginaDoNo
          dono={{ tipo: "pasta", id: PASTA }}
          titulo="Sprints"
          visId={undefined}
          tarefaAberta={undefined}
          linkDe={(v) => `/clicknm/pastas/${PASTA}?vis=${v}`}
          aoTrocarVis={vi.fn()}
          aoAbrirTarefa={vi.fn()}
          aoEditarLayout={aoEditarLayout}
        />
      )}
    </QueryClientProvider>,
  );
  return { aoEditarLayout };
}

const card = (titulo: string) => screen.getByRole("article", { name: titulo });

describe("painel 055-I2: sprints e metas", () => {
  it("burndown em linhas, velocidade em número, metas em barras; a altura ocupa linhas", async () => {
    const cards: CardPainel[] = [
      {
        id: id(1),
        tipo: "sprint",
        titulo: "Burndown",
        largura: 2,
        altura: 2,
        pastaId: PASTA,
        modo: "burndown",
      },
      {
        id: id(2),
        tipo: "sprint",
        titulo: "Velocidade",
        largura: 1,
        pastaId: PASTA,
        modo: "velocidade",
      },
      { id: id(3), tipo: "metas", titulo: "Metas do mês", largura: 1, metaIds: [META] },
    ];
    montar([visualizacoes([painel(cards)]), consultaCard(), sprintsDaPasta]);
    const grafico = await within(
      await screen.findByRole("article", { name: "Burndown" }),
    ).findByRole("img", {
      name: "Burndown",
    });
    const dicas = [...grafico.querySelectorAll("title")].map((t) => t.textContent);
    expect(dicas).toContain("Concluído em Sprint 2: 5 pontos");
    expect(card("Burndown").className).toContain("md:row-span-2");
    expect(card("Velocidade").className).toContain("md:row-span-1");
    expect(await within(card("Velocidade")).findByText("12 pontos")).toBeTruthy();
    const barra = await within(card("Metas do mês")).findByRole("progressbar", {
      name: "Progresso de Fechar 20 acordos",
    });
    expect(barra.getAttribute("aria-valuenow")).toBe("40");
    expect(within(card("Metas do mês")).getByText("Prazo 30/11/2026")).toBeTruthy();
  });

  it("o editor não oferece a segunda discussão e pede a pasta de sprints", async () => {
    const discussao: CardPainel = { id: id(4), tipo: "discussao", titulo: "Conversa", largura: 2 };
    const { aoEditarLayout } = montar([
      visualizacoes([painel([discussao])]),
      http.get("*/v1/clicknm/visualizacoes/:id/comentarios", () =>
        HttpResponse.json({ itens: [] }),
      ),
    ]);
    expect(await screen.findByText("Ninguém comentou neste painel ainda")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Editar layout em tela cheia" }));
    expect(aoEditarLayout).toHaveBeenCalledWith(VIS);
    fireEvent.click(screen.getByRole("button", { name: "Editar painel" }));
    fireEvent.click(screen.getByRole("button", { name: "+ Card" }));
    const editor = screen.getByRole("dialog", { name: "Novo card" });
    const tipos = within(editor).getByLabelText("Tipo");
    expect([...tipos.querySelectorAll("option")].map((o) => o.value)).not.toContain("discussao");
    fireEvent.change(tipos, { target: { value: "sprint" } });
    const pasta = within(editor).getByLabelText("Pasta de sprints");
    expect(within(pasta).getByRole("option", { name: "Equipe / Sprints" })).toBeTruthy();
    fireEvent.click(within(editor).getByRole("button", { name: "Adicionar card" }));
    expect(within(editor).getByText("Escolha a pasta de sprints.")).toBeTruthy();
  });
});

function comentario(n: number, autorId: string, nome: string): ComentarioDoPainel {
  return {
    id: id(n),
    visualizacaoId: VIS,
    autor: { id: autorId, nome },
    texto: `Comentário ${n}`,
    mencionados: [],
    criadoEm: "2026-11-07T13:00:00Z",
  };
}

describe("painel 055-I2: discussão", () => {
  it("lista, carrega mais pelo cursor, comenta com menção; editar e apagar só no próprio", async () => {
    const pagina = [comentario(0, PESSOA, "Pessoa exemplo")];
    for (let n = 1; n < 50; n++) pagina.push(comentario(n, OUTRA, "Outra pessoa"));
    const cursores: (string | null)[] = [];
    const enviados: { corpo: unknown; chave: string | null }[] = [];
    const mudancas: string[] = [];
    montar([
      visualizacoes([
        painel([{ id: id(90), tipo: "discussao", titulo: "Conversa", largura: 4, altura: 2 }]),
      ]),
      http.get("*/v1/clicknm/visualizacoes/:id/comentarios", ({ request }) => {
        const antesDe = new URL(request.url).searchParams.get("antesDe");
        cursores.push(antesDe);
        if (antesDe !== null)
          return HttpResponse.json({ itens: [comentario(60, OUTRA, "Outra pessoa")] });
        return HttpResponse.json({ itens: pagina });
      }),
      http.post("*/v1/clicknm/visualizacoes/:id/comentarios", async ({ request }) => {
        enviados.push({
          corpo: await request.json(),
          chave: request.headers.get("Idempotency-Key"),
        });
        return HttpResponse.json(comentario(70, PESSOA, "Pessoa exemplo"), { status: 201 });
      }),
      http.patch("*/v1/clicknm/comentarios-painel/:id", async ({ request, params }) => {
        mudancas.push(`PATCH ${String(params.id)} ${JSON.stringify(await request.json())}`);
        return HttpResponse.json(comentario(0, PESSOA, "Pessoa exemplo"));
      }),
      http.delete("*/v1/clicknm/comentarios-painel/:id", ({ params }) => {
        mudancas.push(`DELETE ${String(params.id)}`);
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    expect(await screen.findByText("Comentário 0")).toBeTruthy();
    const itens = screen.getAllByRole("listitem");
    expect(within(itens[0]!).getByRole("button", { name: "Editar" })).toBeTruthy();
    expect(within(itens[1]!).queryByRole("button", { name: "Editar" })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Carregar mais comentários" }));
    expect(await screen.findByText("Comentário 60")).toBeTruthy();
    expect(cursores).toContain(id(49));

    const campo = screen.getByLabelText("Comentário no painel");
    fireEvent.change(campo, { target: { value: "@Pes" } });
    fireEvent.click(await screen.findByRole("button", { name: "Pessoa exemplo" }));
    fireEvent.change(campo, { target: { value: "@Pessoa exemplo veja o burndown" } });
    fireEvent.click(screen.getByRole("button", { name: "Comentar" }));
    await waitFor(() => expect(enviados).toHaveLength(1));
    expect(enviados[0]?.corpo).toEqual({
      texto: "@Pessoa exemplo veja o burndown",
      mencionados: [PESSOA],
    });
    expect(enviados[0]?.chave).toBeTruthy();

    fireEvent.click(
      within(screen.getAllByRole("listitem")[0]!).getByRole("button", { name: "Editar" }),
    );
    fireEvent.change(screen.getByLabelText("Editar comentário"), {
      target: { value: "Corrigido" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar comentário" }));
    await waitFor(() => expect(mudancas).toEqual([`PATCH ${id(0)} {"texto":"Corrigido"}`]));

    fireEvent.click(
      within(screen.getAllByRole("listitem")[0]!).getByRole("button", { name: "Apagar" }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Apagar comentário" }));
    await waitFor(() => expect(mudancas).toContain(`DELETE ${id(0)}`));
  });
});

// o painel mora na pasta: as outras consultas de visualizações voltam vazias
function soNaPasta(itens: Visualizacao[]) {
  return http.get("*/v1/clicknm/visualizacoes", ({ request }) => {
    const tipo = new URL(request.url).searchParams.get("donoTipo");
    return HttpResponse.json({ itens: tipo === "pasta" ? itens : [] });
  });
}

describe("painel 055-I2: tela cheia do layout e link do aviso", () => {
  const cards: CardPainel[] = [
    { id: id(1), tipo: "contador", titulo: "Sem responsável", largura: 1 },
    { id: id(2), tipo: "metas", titulo: "Metas do mês", largura: 2, metaIds: [META] },
  ];

  it("só título e tipo, sem consultar os cards; muda a altura e salva ao sair", async () => {
    const corpos: ConsultaCard[] = [];
    const patches: unknown[] = [];
    const aoSair = vi.fn();
    montar(
      [
        soNaPasta([painel(cards)]),
        consultaCard(corpos),
        http.patch("*/v1/clicknm/visualizacoes/:id", async ({ request }) => {
          patches.push(await request.json());
          return HttpResponse.json(painel(cards));
        }),
      ],
      <EditarLayoutDoPainel visId={VIS} aoSair={aoSair} />,
    );
    const metas = await screen.findByRole("article", { name: "Metas do mês" });
    expect(within(metas).getByText("Metas")).toBeTruthy();
    expect(within(card("Sem responsável")).getByText("Contador")).toBeTruthy();
    fireEvent.change(within(metas).getByLabelText("Altura"), { target: { value: "3" } });
    expect(card("Metas do mês").className).toContain("md:row-span-3");
    fireEvent.click(screen.getByRole("button", { name: "Salvar e sair" }));
    await waitFor(() => expect(aoSair).toHaveBeenCalledWith({ tipo: "pasta", id: PASTA }, VIS));
    expect(patches[0]).toMatchObject({
      config: { cards: [{ id: id(1) }, { id: id(2), altura: 3 }] },
    });
    expect(corpos).toHaveLength(0);
  });

  it("o link /clicknm/paineis/<id> acha o nó do painel; sem ele, diz que não existe", async () => {
    const aoAchar = vi.fn();
    montar([soNaPasta([painel(cards)])], <AbrirPainel visId={VIS} aoAchar={aoAchar} />);
    await waitFor(() => expect(aoAchar).toHaveBeenCalledWith({ tipo: "pasta", id: PASTA }, VIS));
  });

  it("painel que ninguém acha mostra o aviso", async () => {
    montar([soNaPasta([])], <AbrirPainel visId={VIS} aoAchar={vi.fn()} />);
    expect(
      await screen.findByText("Este painel não existe mais ou você não tem acesso a ele."),
    ).toBeTruthy();
  });
});
