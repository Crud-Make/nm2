import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { CardPainel, ConsultaCard } from "../../api/paineis";
import type { Visualizacao } from "../../api/visualizacoes";
import { A_FAZER, LISTA, PESSOA, TAREFA, espaco, tarefa } from "../../teste/dados";
import { apoio, vis, visualizacoes } from "../../teste/visualizacao";
import { PaginaDoNo } from "../visualizacoes/pagina-do-no";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const base = [
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] })),
  http.get("*/v1/eu", () =>
    HttpResponse.json({ id: PESSOA, nome: "Pessoa exemplo", email: "a@b.c", papel: "atendente" }),
  ),
  ...apoio,
];

const id = (n: number) => `c0000000-0000-4000-8000-00000000000${n}`;
const CARDS: CardPainel[] = [
  { id: id(1), tipo: "contador", titulo: "Sem responsável", largura: 1 },
  { id: id(2), tipo: "carga", titulo: "Por status", largura: 2, por: "status" },
  { id: id(3), tipo: "lista", titulo: "Atrasadas", largura: 4, limite: 1 },
  { id: id(4), tipo: "texto", titulo: "Recado", largura: 1, texto: "Conferir prazos na sexta" },
  {
    id: id(5),
    tipo: "calculo",
    titulo: "Horas",
    largura: 1,
    operacao: "soma",
    campo: "tempoLancado",
  },
];

const painel = (extra?: Partial<Visualizacao>) =>
  vis({ tipo: "painel", nome: "Painel", config: { cards: CARDS }, ...extra });

// cada tipo devolve o seu dado; o cálculo falha para o card com erro
function consultaCard(corpos: ConsultaCard[] = []) {
  return http.post("*/v1/clicknm/consulta-card", async ({ request }) => {
    const corpo = (await request.json()) as ConsultaCard;
    corpos.push(corpo);
    switch (corpo.card.tipo) {
      case "contador":
        return HttpResponse.json({ tipo: "valor", valor: 7, unidade: "tarefas" });
      case "carga":
        return HttpResponse.json({
          tipo: "serie",
          serie: [
            { chave: A_FAZER, rotulo: "A fazer", valor: 4, cor: "#6b7280" },
            { chave: "vazio", rotulo: "", valor: 1 },
          ],
        });
      case "lista":
        return HttpResponse.json({
          tipo: "tarefas",
          tarefas: [
            { ...tarefa(TAREFA, "Protocolar petição", A_FAZER), prazo: "2026-11-03T12:00:00Z" },
          ],
          total: 3,
        });
      default:
        return HttpResponse.json({ title: "Falhou" }, { status: 500 });
    }
  });
}

function montar(handlers: RequestHandler[]) {
  servidor.use(...handlers, ...base);
  const aoAbrirTarefa = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaDoNo
        dono={{ tipo: "lista", id: LISTA }}
        titulo="Entrada"
        visId={undefined}
        tarefaAberta={undefined}
        linkDe={(v) => `/clicknm/listas/${LISTA}?vis=${v}`}
        aoTrocarVis={vi.fn()}
        aoAbrirTarefa={aoAbrirTarefa}
      />
    </QueryClientProvider>,
  );
  return { aoAbrirTarefa };
}

const card = (titulo: string) => screen.getByRole("article", { name: titulo });

describe("painel", () => {
  it("grade de 4 colunas: cada card na sua largura, com o dado, o gráfico e a lista", async () => {
    const corpos: ConsultaCard[] = [];
    const { aoAbrirTarefa } = montar([visualizacoes([painel()]), consultaCard(corpos)]);
    expect(await screen.findByText("7")).toBeTruthy();
    expect(card("Sem responsável").className).toContain("md:col-span-1");
    expect(card("Atrasadas").className).toContain("md:col-span-4");
    const grafico = within(card("Por status")).getByRole("img", { name: "Por status" });
    expect([...grafico.querySelectorAll("title")].map((t) => t.textContent)).toEqual([
      "A fazer: 4",
      "Sem status: 1",
    ]);
    // texto é local: só os quatro que consultam vão ao servidor
    expect(within(card("Recado")).getByText("Conferir prazos na sexta")).toBeTruthy();
    expect(within(card("Recado")).queryByRole("button", { name: /Atualizar/ })).toBeNull();
    await waitFor(() => expect(corpos).toHaveLength(4));
    expect(corpos[0]).toEqual({ no: { tipo: "lista", id: LISTA }, card: CARDS[0] });
    fireEvent.click(await screen.findByRole("button", { name: /Protocolar petição/ }));
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA);
    expect(screen.getByText("03/11/2026")).toBeTruthy();
    expect(screen.getByText("e mais 2 tarefas")).toBeTruthy();
  });

  it("card com erro mostra o erro só nele e atualizar consulta de novo", async () => {
    const corpos: ConsultaCard[] = [];
    montar([visualizacoes([painel()]), consultaCard(corpos)]);
    const horas = await screen.findByRole("article", { name: "Horas" });
    const erro = await within(horas).findByRole("alert");
    expect(erro.textContent).toContain("Não foi possível carregar este card.");
    expect(within(card("Sem responsável")).getByText("7")).toBeTruthy();
    const antes = corpos.length;
    fireEvent.click(screen.getByRole("button", { name: "Atualizar Sem responsável" }));
    await waitFor(() => expect(corpos.length).toBe(antes + 1));
  });

  it("o filtro global vai com cada card e aparece no topo", async () => {
    const filtroGlobal = {
      ligacao: "e" as const,
      condicoes: [{ campo: "prioridade" as const, operador: "e" as const, valores: ["alta"] }],
    };
    const corpos: ConsultaCard[] = [];
    montar([
      visualizacoes([painel({ config: { filtroGlobal, cards: [CARDS[0]!] } })]),
      consultaCard(corpos),
    ]);
    await screen.findByText("7");
    expect(corpos[0]?.filtroGlobal).toEqual(filtroGlobal);
    expect(screen.getByRole("button", { name: "Filtro · 1" })).toBeTruthy();
  });
});

describe("painel: resumo e edição", () => {
  it("resumo: sem resumo, espera do 429, indisponível no 503 e o texto gerado", async () => {
    const resumo: CardPainel = { id: id(9), tipo: "resumo_ia", titulo: "Resumo", largura: 4 };
    const respostas = [
      new HttpResponse(null, { status: 429, headers: { "Retry-After": "200" } }),
      HttpResponse.json({ title: "IA não configurada" }, { status: 503 }),
      HttpResponse.json({ texto: "Três tarefas atrasadas.", geradoEm: "2026-11-07T13:05:00Z" }),
    ];
    montar([
      visualizacoes([painel({ config: { cards: [resumo] } })]),
      http.get(
        "*/v1/clicknm/visualizacoes/:id/resumo",
        () => new HttpResponse(null, { status: 204 }),
      ),
      http.post("*/v1/clicknm/visualizacoes/:id/resumo", () => respostas.shift()),
    ]);
    expect(await screen.findByText("Ainda sem resumo")).toBeTruthy();
    const gerar = screen.getByRole("button", { name: "Gerar resumo" });
    fireEvent.click(gerar);
    expect((await screen.findByRole("alert")).textContent).toBe("Gere de novo em 4 min");
    fireEvent.click(gerar);
    await waitFor(() => expect(screen.getByRole("alert").textContent).toBe("Resumo indisponível"));
    fireEvent.click(gerar);
    expect(await screen.findByText("Três tarefas atrasadas.")).toBeTruthy();
    expect(screen.getByText(/Gerado em 07\/11\/2026/)).toBeTruthy();
  });

  it("quem edita põe, move e tira card e salva pela rota da visualização", async () => {
    const patches: unknown[] = [];
    montar([
      visualizacoes([painel({ config: { cards: CARDS.slice(0, 1) } })]),
      consultaCard(),
      http.patch("*/v1/clicknm/visualizacoes/:id", async ({ request }) => {
        patches.push(await request.json());
        return HttpResponse.json(painel());
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Editar painel" }));
    fireEvent.click(screen.getByRole("button", { name: "+ Card" }));
    const editor = screen.getByRole("dialog", { name: "Novo card" });
    fireEvent.change(within(editor).getByLabelText("Tipo"), { target: { value: "texto" } });
    fireEvent.change(within(editor).getByLabelText("Título"), { target: { value: "Combinado" } });
    fireEvent.change(within(editor).getByLabelText("Texto"), {
      target: { value: "Reunião às 9h" },
    });
    fireEvent.click(within(editor).getByRole("button", { name: "Adicionar card" }));
    expect(card("Combinado")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Mover Combinado para antes" }));
    expect(screen.getAllByRole("article").map((a) => a.getAttribute("aria-label"))).toEqual([
      "Combinado",
      "Sem responsável",
    ]);
    fireEvent.click(within(card("Sem responsável")).getByRole("button", { name: "Tirar" }));
    fireEvent.click(screen.getByRole("button", { name: "Salvar visualização" }));
    await waitFor(() => expect(patches).toHaveLength(1));
    expect(patches[0]).toMatchObject({
      config: {
        cards: [{ tipo: "texto", titulo: "Combinado", texto: "Reunião às 9h", largura: 2 }],
      },
    });
  });

  it("quem não edita não vê a edição; o painel entra na escolha do tipo", async () => {
    montar([visualizacoes([painel({ podeEditar: false })]), consultaCard()]);
    await screen.findByText("7");
    expect(screen.queryByRole("button", { name: "Editar painel" })).toBeNull();
    expect(screen.getByRole("tab", { name: /Painel/ }).getAttribute("aria-selected")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "+ Visualização" }));
    expect(screen.getByRole("radio", { name: "Painel" })).toBeTruthy();
  });
});
