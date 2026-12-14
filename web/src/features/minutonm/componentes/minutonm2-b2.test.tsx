import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ModeloDePeca } from "../api/arquivos";
import type { Minuta } from "../api/minutas";
import { ListaDeMinutas } from "./lista-de-minutas";
import { PedirMinuta } from "./pedir-minuta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  window.localStorage.clear();
});
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const MINUTA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const DOCX_ID = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c30";
const PDF_ID = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c31";
const vazio = { itens: [] };

const modelo = (id: string, nome: string, mime: string): ModeloDePeca => ({
  id,
  nome,
  arquivo: {
    id,
    tipo: "modelo",
    nomeArquivo: `${nome}.arquivo`,
    mime,
    tamanho: 1000,
    estado: "pronto",
    criadoEm: "2026-11-05T13:00:00Z",
  },
  criadoEm: "2026-11-05T13:00:00Z",
});

const MODELOS = [
  modelo(
    DOCX_ID,
    "Inicial (exemplo .docx)",
    "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  ),
  modelo(PDF_ID, "Contestação (exemplo PDF)", "application/pdf"),
];

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: MINUTA,
    contatoId: CONTATO,
    titulo: "Inicial",
    instrucao: "",
    documentoIds: [],
    estado: "gerando",
    modo: "minuta",
    versaoAtual: 0,
    criadaEm: "2026-11-05T13:05:00Z",
    atualizadaEm: "2026-11-05T13:06:00Z",
    ...parcial,
  };
}

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const raiz = createRootRoute({ component: Outlet });
  const inicio = createRoute({
    getParentRoute: () => raiz,
    path: "/",
    component: () => ui,
  });
  const router = createRouter({
    routeTree: raiz.addChildren([inicio]),
    history: createMemoryHistory({ initialEntries: ["/"] }),
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

// captura o corpo do POST; `resposta` troca o 202 por um erro
function capturarPedido(resposta?: () => Response) {
  const capturado: { corpo: Record<string, unknown> } = { corpo: {} };
  servidor.use(
    http.get("*/v1/contatos/:id/documentos-minuta", () =>
      HttpResponse.json(vazio),
    ),
    http.get("*/v1/modelos-peca", () => HttpResponse.json({ itens: MODELOS })),
    http.get("*/v1/perfis-escrita", () => HttpResponse.json(vazio)),
    http.get("*/v1/minutas/:id", () => HttpResponse.json(minuta({}))),
    http.post("*/v1/minutas", async ({ request }) => {
      const recebido = await request.json();
      if (typeof recebido === "object" && recebido !== null)
        capturado.corpo = { ...recebido };
      return resposta?.() ?? HttpResponse.json(minuta({}), { status: 202 });
    }),
  );
  return capturado;
}

async function irAoModelo() {
  montar(<PedirMinuta contatoId={CONTATO} aoAbrir={() => {}} />);
  fireEvent.click(
    await screen.findByRole("button", { name: "Seguir para o modelo" }),
  );
  fireEvent.change(screen.getByLabelText("Título"), {
    target: { value: "Inicial" },
  });
  await screen.findByRole("option", { name: "Inicial (exemplo .docx)" });
}

const escolherModelo = (id: string) =>
  fireEvent.change(screen.getByLabelText("Modelo de peça (opcional)"), {
    target: { value: id },
  });

function gerar(nome = "Gerar minuta") {
  fireEvent.click(screen.getByRole("button", { name: nome }));
  fireEvent.click(screen.getByRole("button", { name: "Gerar sem documentos" }));
}

describe("Aderência no passo Modelo", () => {
  it("sem modelo não aparece e o pedido não manda aderência", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    expect(screen.queryByRole("group", { name: "Aderência" })).toBeNull();
    gerar();
    await waitFor(() => expect(capturado.corpo.modo).toBe("minuta"));
    expect(capturado.corpo.aderencia).toBeUndefined();
  });

  it("modelo .docx: Molde tira a Planejada e manda molde instantânea", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    escolherModelo(DOCX_ID);
    expect(screen.getByRole("radio", { name: /Rigoroso/ })).toHaveProperty(
      "checked",
      true,
    );
    fireEvent.click(screen.getByRole("radio", { name: /Planejada/ }));
    fireEvent.click(screen.getByRole("radio", { name: /Molde/ }));
    expect(screen.queryByRole("radio", { name: /Planejada/ })).toBeNull();
    gerar();
    await waitFor(() => expect(capturado.corpo.aderencia).toBe("molde"));
    expect(capturado.corpo).toMatchObject({
      modeloId: DOCX_ID,
      planejamento: "instantanea",
    });
  });

  it("modelo PDF não oferece Molde; trocar de .docx para PDF volta a Rigoroso", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    escolherModelo(DOCX_ID);
    fireEvent.click(screen.getByRole("radio", { name: /Molde/ }));
    escolherModelo(PDF_ID);
    expect(screen.queryByRole("radio", { name: /Molde/ })).toBeNull();
    expect(screen.getByText(/O Molde precisa do modelo em .docx/)).toBeTruthy();
    expect(screen.getByRole("radio", { name: /Rigoroso/ })).toHaveProperty(
      "checked",
      true,
    );
    fireEvent.click(screen.getByRole("radio", { name: /Flexível/ }));
    gerar();
    await waitFor(() => expect(capturado.corpo.aderencia).toBe("flexivel"));
  });

  it("chat e análise não mostram a aderência nem a mandam", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    escolherModelo(DOCX_ID);
    fireEvent.click(screen.getByRole("radio", { name: /Molde/ }));
    fireEvent.click(screen.getByRole("radio", { name: /Chat/ }));
    expect(screen.queryByRole("group", { name: "Aderência" })).toBeNull();
    fireEvent.click(screen.getByRole("radio", { name: /^Análise/ }));
    expect(screen.queryByRole("group", { name: "Aderência" })).toBeNull();
    gerar("Gerar análise");
    await waitFor(() => expect(capturado.corpo.modo).toBe("analise"));
    expect(capturado.corpo.aderencia).toBeUndefined();
  });

  it.each([
    [
      "o Molde precisa do modelo em .docx",
      /O Molde precisa do modelo em .docx. Escolha outro/,
    ],
    [
      "titulo, instrucao, documentos, modo, aderencia ou perfil fora do limite",
      /A aderência não vale para este pedido/,
    ],
  ])("422 %s mostra o motivo perto do botão", async (title, texto) => {
    capturarPedido(() =>
      HttpResponse.json({ status: 422, title }, { status: 422 }),
    );
    await irAoModelo();
    escolherModelo(DOCX_ID);
    fireEvent.click(screen.getByRole("radio", { name: /Molde/ }));
    gerar();
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      expect.stringMatching(texto),
    );
  });
});

describe("Veio de: aderência", () => {
  it("a lista mostra a aderência da minuta com modelo; sem modelo, não", async () => {
    const molde = minuta({
      estado: "pronta",
      modeloId: DOCX_ID,
      aderencia: "molde",
    });
    const semModelo = minuta({
      id: PDF_ID,
      titulo: "Recurso",
      estado: "pronta",
      aderencia: "rigoroso",
    });
    servidor.use(
      http.get("*/v1/minutas", () =>
        HttpResponse.json({ itens: [molde, semModelo] }),
      ),
    );
    montar(<ListaDeMinutas contatoId={CONTATO} aoAbrir={() => {}} />);
    expect(await screen.findByText("Aderência: Molde")).toBeTruthy();
    expect(screen.getAllByText(/Aderência/)).toHaveLength(1);
  });
});
