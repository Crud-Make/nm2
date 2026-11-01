import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Conteudo } from "../rotulos";
import { TelaDeMarketing } from "./tela-de-marketing";

const EU = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01";
const OUTRO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c02";
const ID = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c03";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function conteudo(parcial: Partial<Conteudo> = {}): Conteudo {
  return {
    id: ID,
    titulo: "Aposentadoria rural",
    canal: "instagram",
    formato: "post",
    situacao: "ideia",
    criadoPorId: OUTRO,
    criadoEm: "2026-10-01T15:00:00.000Z",
    atualizadoEm: "2026-10-01T15:00:00.000Z",
    ...parcial,
  };
}

function lista(itens: Conteudo[] = [conteudo()], total = itens.length) {
  return http.get("*/v1/conteudos-marketing", () => HttpResponse.json({ itens, total }));
}

function montar(admin = false) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeMarketing euId={EU} admin={admin} />
    </QueryClientProvider>,
  );
}

async function corpo(request: Request): Promise<Record<string, unknown>> {
  const lido: unknown = await request.json();
  return typeof lido === "object" && lido !== null ? { ...lido } : {};
}

describe("aba Conteúdo", () => {
  it("mostra o esqueleto enquanto a lista não volta", () => {
    servidor.use(http.get("*/v1/conteudos-marketing", () => new Promise(() => {})));
    montar();
    expect(screen.getByRole("status", { name: "Carregando conteúdos" })).toBeTruthy();
  });

  it("sem conteúdo mostra o vazio e o aviso da OAB", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByText("Nenhum conteúdo anotado ainda.")).toBeTruthy();
    expect(screen.getByText(/Anote a primeira em "Anotar conteúdo"/)).toBeTruthy();
    expect(screen.getByText("Por que não existe campo de preço aqui")).toBeTruthy();
    expect(screen.queryByLabelText(/preço|promoção|oferta/i)).toBeNull();
  });

  it("erro ao listar oferece tentar de novo e a lista volta", async () => {
    let falhas = 0;
    servidor.use(
      http.get("*/v1/conteudos-marketing", () => {
        falhas += 1;
        return falhas === 1
          ? new HttpResponse(null, { status: 500 })
          : HttpResponse.json({ itens: [conteudo()], total: 1 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByRole("article", { name: "Aposentadoria rural" })).toBeTruthy();
  });

  it("lista por situação e o filtro vai para a API", async () => {
    let situacao: string | null = null;
    servidor.use(
      http.get("*/v1/conteudos-marketing", ({ request }) => {
        situacao = new URL(request.url).searchParams.get("situacao");
        const item = conteudo({
          situacao: "publicado",
          publicadoEm: "2026-10-02",
          conferidoEm: "2026-10-02T18:00:00.000Z",
          link: "https://escritorio.example/rural",
        });
        return HttpResponse.json({ itens: [item], total: 1 });
      }),
    );
    montar();
    expect(await screen.findByText("Conferido em 02/10/2026")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Abrir" }).getAttribute("href")).toBe(
      "https://escritorio.example/rural",
    );
    fireEvent.click(screen.getByRole("button", { name: "Ideia" }));
    await waitFor(() => expect(situacao).toBe("ideia"));
  });

  it("as outras abas dizem que ainda não estão disponíveis", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByRole("tab", { name: "Conteúdo" })).toHaveProperty(
      "ariaSelected",
      "true",
    );
    fireEvent.click(screen.getByRole("tab", { name: "De onde vêm" }));
    expect(screen.getByText("Ainda não disponível.")).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Indicações" }));
    expect(screen.getByText("Ainda não disponível.")).toBeTruthy();
  });
});

describe("anotar, editar e mover", () => {
  it("sem título avisa e não chama a API", async () => {
    servidor.use(lista([]));
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Anotar conteúdo" }));
    fireEvent.click(screen.getByRole("button", { name: "Anotar" }));
    expect(screen.getByText("Dê um nome ao conteúdo.")).toBeTruthy();
  });

  it("anota com Idempotency-Key e, se falhar, repete a mesma chave com o texto", async () => {
    const itens: Conteudo[] = [];
    const chaves: Array<string | null> = [];
    let falhas = 0;
    servidor.use(
      http.get("*/v1/conteudos-marketing", () =>
        HttpResponse.json({ itens: [...itens], total: itens.length }),
      ),
      http.post("*/v1/conteudos-marketing", async ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        falhas += 1;
        if (falhas === 1) return new HttpResponse(null, { status: 500 });
        const dados = await corpo(request);
        const novo = conteudo({ titulo: String(dados.titulo) });
        itens.push(novo);
        return HttpResponse.json(novo, { status: 201 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Anotar conteúdo" }));
    fireEvent.change(screen.getByRole("textbox", { name: "Sobre o que é" }), {
      target: { value: "Pensão por morte" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Anotar" }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Não foi possível salvar. Tente de novo.",
    );
    expect(screen.getByRole("textbox", { name: "Sobre o que é" })).toHaveProperty(
      "value",
      "Pensão por morte",
    );
    fireEvent.click(screen.getByRole("button", { name: "Anotar" }));
    expect(await screen.findByRole("status")).toHaveProperty("textContent", "Conteúdo anotado");
    expect(chaves).toHaveLength(2);
    expect(chaves[0]).toBeTruthy();
    expect(chaves[0]).toBe(chaves[1]);
  });
});

describe("editar e mover", () => {
  it("edita o título e mostra o que foi salvo", async () => {
    const atual = conteudo();
    servidor.use(
      http.get("*/v1/conteudos-marketing", () => HttpResponse.json({ itens: [atual], total: 1 })),
      http.patch("*/v1/conteudos-marketing/:id", async ({ request }) => {
        const dados = await corpo(request);
        atual.titulo = String(dados.titulo);
        return HttpResponse.json(atual);
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Editar" }));
    fireEvent.change(screen.getByRole("textbox", { name: "Sobre o que é" }), {
      target: { value: "Aposentadoria especial" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByRole("status")).toHaveProperty("textContent", "Conteúdo atualizado");
    expect(screen.getByRole("article", { name: "Aposentadoria especial" })).toBeTruthy();
  });

  it("avança a situação e arquiva", async () => {
    const atual = conteudo();
    let pedido: Record<string, unknown> = {};
    servidor.use(
      http.get("*/v1/conteudos-marketing", () =>
        HttpResponse.json({ itens: [{ ...atual }], total: 1 }),
      ),
      http.patch("*/v1/conteudos-marketing/:id", async ({ request }) => {
        pedido = await corpo(request);
        atual.situacao = pedido.situacao === "arquivado" ? "arquivado" : "em_producao";
        return HttpResponse.json({ ...atual });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Começar" }));
    expect(await screen.findByText("Movido para Em produção")).toBeTruthy();
    expect(pedido.situacao).toBe("em_producao");
    fireEvent.click(screen.getByRole("button", { name: "Arquivar" }));
    await waitFor(() => expect(pedido.situacao).toBe("arquivado"));
    expect(screen.getByText("Movido para Arquivado")).toBeTruthy();
  });

  it("409 avisa que o conteúdo mudou", async () => {
    servidor.use(
      lista(),
      http.patch("*/v1/conteudos-marketing/:id", () =>
        HttpResponse.json(
          { status: 409, title: "O conteúdo mudou; recarregue e tente de novo" },
          { status: 409 },
        ),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Começar" }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "O conteúdo mudou; recarregue e tente de novo",
    );
  });
});

describe("conferência", () => {
  function aguardando(criadoPorId: string) {
    return conteudo({ situacao: "aguardando_revisao", criadoPorId });
  }

  it("quem criou ouve para pedir outra pessoa do escritório", async () => {
    servidor.use(
      lista([aguardando(EU)]),
      http.post("*/v1/conteudos-marketing/:id/conferir", () =>
        HttpResponse.json(
          { status: 422, title: "Peça a outra pessoa do escritório para conferir" },
          { status: 422 },
        ),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Conferi, pode publicar" }));
    expect(screen.getByText("Esperando alguém conferir antes de ir ao ar")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Registrar" }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Peça a outra pessoa do escritório para conferir",
    );
  });

  it("admin confere o próprio só com observação e publica", async () => {
    const atual = aguardando(EU);
    let observacao = "";
    servidor.use(
      http.get("*/v1/conteudos-marketing", () =>
        HttpResponse.json({ itens: [{ ...atual }], total: 1 }),
      ),
      http.post("*/v1/conteudos-marketing/:id/conferir", async ({ request }) => {
        const dados = await corpo(request);
        observacao = String(dados.observacao ?? "");
        if (observacao === "") {
          return HttpResponse.json(
            { status: 422, title: "Escreva a observação para conferir o próprio conteúdo" },
            { status: 422 },
          );
        }
        atual.situacao = "publicado";
        atual.conferidoEm = "2026-10-03T12:00:00.000Z";
        atual.observacaoConferencia = observacao;
        return HttpResponse.json({ ...atual });
      }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Conferi, pode publicar" }));
    expect(screen.getByText("Observação (obrigatória no próprio conteúdo)")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Registrar" }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Escreva a observação para conferir o próprio conteúdo",
    );
    fireEvent.change(screen.getByRole("textbox", { name: /Observação/ }), {
      target: { value: "Conferido o texto e a fonte." },
    });
    fireEvent.click(screen.getByRole("button", { name: "Registrar" }));
    expect(await screen.findByRole("status")).toHaveProperty(
      "textContent",
      "Conferência registrada",
    );
    expect(screen.getByText("Conferido em 03/10/2026")).toBeTruthy();
  });
});
