import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Minuta } from "../api/minuta";
import { EditorDaMinuta } from "./editor-da-minuta";

const servidor = setupServer();
beforeAll(() => {
  servidor.listen({ onUnhandledRequest: "error" });
  // o jsdom não mede layout; o ProseMirror mede para rolar até a seleção
  const vazio = () => ({
    length: 0,
    item: () => null,
    [Symbol.iterator]: [][Symbol.iterator],
  });
  Range.prototype.getClientRects = vazio;
  Range.prototype.getBoundingClientRect = () => new DOMRect();
});
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "6f0c6c1e-0000-4000-8000-000000000001";
const COMENTARIO = { id: "c1", texto: "conferir o valor", autor: "Dra. Ana" };

function minuta(extra: Partial<Minuta> = {}): Minuta {
  return {
    id: ID,
    contatoId: "6f0c6c1e-0000-4000-8000-000000000002",
    titulo: "Contestação (exemplo)",
    instrucao: "exemplo",
    documentoIds: [],
    estado: "pronta",
    versaoAtual: 1,
    estilo: "neutro",
    habilidades: [
      {
        id: "6f0c6c1e-0000-4000-8000-000000000003",
        nome: "Tom formal",
        origem: "escritorio",
      },
      { nome: "Contestação", origem: "modelo" },
    ],
    conteudo: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            { type: "text", text: "Antes " },
            {
              type: "text",
              text: "o autor sofreu danos",
              marks: [{ type: "comentario", attrs: COMENTARIO }],
            },
            { type: "text", text: " depois." },
          ],
        },
        {
          type: "table",
          content: [
            {
              type: "tableRow",
              content: [
                {
                  type: "tableHeader",
                  content: [
                    {
                      type: "paragraph",
                      content: [{ type: "text", text: "Pedido" }],
                    },
                  ],
                },
                {
                  type: "tableCell",
                  content: [
                    {
                      type: "paragraph",
                      content: [{ type: "text", text: "R$ 10" }],
                    },
                  ],
                },
              ],
            },
          ],
        },
      ],
    },
    criadaEm: "2026-10-25T13:00:00Z",
    atualizadaEm: "2026-10-25T13:00:00Z",
    ...extra,
  };
}

function montar(m: Minuta) {
  servidor.use(
    http.get("*/v1/minutas/:id", () => HttpResponse.json(m)),
    http.get("*/v1/timbrado", () => new HttpResponse(null, { status: 404 })),
    http.get("*/v1/minutas/:id/conversa", () =>
      HttpResponse.json({ minutaId: m.id, mensagens: [], respondendo: false }),
    ),
    http.get("*/v1/minutas/:id/alteracoes", () =>
      HttpResponse.json({ itens: [] }),
    ),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <EditorDaMinuta minutaId={ID} />
    </QueryClientProvider>,
  );
}

// o item da lista seleciona o trecho comentado no texto
async function selecionarTrechoComentado() {
  fireEvent.click(
    await screen.findByRole("button", { name: "“o autor sofreu danos”" }),
  );
}

describe("revisão da minuta", () => {
  it("mostra tabela, comentário, estilo neutro e orientações usadas", async () => {
    montar(minuta());
    expect(
      await screen.findByText("Estilo neutro (envie 3 peças suas)"),
    ).toBeTruthy();
    expect(
      screen.getByText(
        /Orientações usadas: Tom formal, Contestação \(do modelo\)/,
      ),
    ).toBeTruthy();
    expect(screen.getByText("conferir o valor")).toBeTruthy();
    expect(screen.getByText("Dra. Ana")).toBeTruthy();
    await waitFor(() =>
      expect(document.querySelector(".ProseMirror th")?.textContent).toBe(
        "Pedido",
      ),
    );
  });

  it("remove o comentário sem tirar o texto", async () => {
    montar(minuta({ estilo: "proprio" }));
    expect(await screen.findByText("Estilo: seu")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Remover" }));
    expect(await screen.findByText(/Nenhum comentário/)).toBeTruthy();
    expect(document.querySelector(".ProseMirror")?.textContent).toContain(
      "o autor sofreu danos",
    );
  });

  it("comenta o trecho selecionado com o nome de quem está logado", async () => {
    servidor.use(
      http.get("*/v1/eu", () =>
        HttpResponse.json({
          id: ID,
          nome: "Dr. Bruno",
          email: "b@x.com",
          papel: "atendente",
          escritorio: { id: ID, nome: "E" },
        }),
      ),
    );
    montar(minuta());
    await selecionarTrechoComentado();
    fireEvent.click(screen.getByRole("button", { name: "Comentar trecho" }));
    fireEvent.change(screen.getByLabelText(/Comentário sobre o trecho/), {
      target: { value: "pedir laudo" },
    });
    const comentar = screen.getByRole("button", { name: "Comentar" });
    await waitFor(() =>
      expect((comentar as HTMLButtonElement).disabled).toBe(false),
    );
    fireEvent.click(comentar);
    expect(await screen.findByText("pedir laudo")).toBeTruthy();
    expect(screen.getByText("Dr. Bruno")).toBeTruthy();
  });
});

describe("sugestão no trecho", () => {
  it("sugestão só muda o texto depois de Aceitar", async () => {
    let pedido: unknown;
    servidor.use(
      http.post("*/v1/minutas/:id/sugestao", async ({ request }) => {
        pedido = await request.json();
        return HttpResponse.json({ texto: "o autor suportou prejuízo grave" });
      }),
    );
    montar(minuta());
    await selecionarTrechoComentado();
    fireEvent.click(
      screen.getByRole("button", { name: "Fortalecer o argumento" }),
    );
    expect(
      await screen.findByText("o autor suportou prejuízo grave"),
    ).toBeTruthy();
    expect(pedido).toEqual({
      trecho: "o autor sofreu danos",
      acao: "fortalecer",
    });
    const texto = () => document.querySelector(".ProseMirror p")?.textContent;
    expect(texto()).toBe("Antes o autor sofreu danos depois.");
    fireEvent.click(screen.getByRole("button", { name: "Aceitar" }));
    await waitFor(() =>
      expect(texto()).toBe("Antes o autor suportou prejuízo grave depois."),
    );
  });

  it("Recusar mantém o original", async () => {
    servidor.use(
      http.post("*/v1/minutas/:id/sugestao", () =>
        HttpResponse.json({ texto: "outro" }),
      ),
    );
    montar(minuta());
    await selecionarTrechoComentado();
    fireEvent.click(screen.getByRole("button", { name: "Resumir" }));
    fireEvent.click(await screen.findByRole("button", { name: "Recusar" }));
    expect(screen.queryByText("outro")).toBeNull();
    expect(document.querySelector(".ProseMirror p")?.textContent).toBe(
      "Antes o autor sofreu danos depois.",
    );
  });

  it("503 mostra o detail e 409 diz que a minuta não está pronta", async () => {
    servidor.use(
      http.post("*/v1/minutas/:id/sugestao", () =>
        HttpResponse.json(
          { title: "fora", detail: "Chave da IA não configurada." },
          { status: 503 },
        ),
      ),
    );
    montar(minuta());
    await selecionarTrechoComentado();
    fireEvent.click(screen.getByRole("button", { name: "Reescrever" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Chave da IA não configurada.",
    );
    servidor.use(
      http.post("*/v1/minutas/:id/sugestao", () =>
        HttpResponse.json({ title: "x" }, { status: 409 }),
      ),
    );
    fireEvent.click(screen.getByRole("button", { name: "Reescrever" }));
    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toContain(
        "não está pronta",
      ),
    );
  });

  it("durante a geração mostra a etapa atual", async () => {
    montar(
      minuta({ estado: "gerando", etapa: "estrutura", conteudo: undefined }),
    );
    expect(
      await screen.findByText(/Passo 2 de 3: Montando a estrutura da peça/),
    ).toBeTruthy();
  });
});
