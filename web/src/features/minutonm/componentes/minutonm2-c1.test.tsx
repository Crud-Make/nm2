import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { DocumentoDoProcesso } from "../api/arquivos";
import { DocumentosDoProcesso } from "./documentos-do-processo";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const ENDERECO = "https://www.exemplo.com.br/noticia";

function documento(parcial: Partial<DocumentoDoProcesso>): DocumentoDoProcesso {
  return {
    id: crypto.randomUUID(),
    tipo: "processo",
    nomeArquivo: "inicial.pdf",
    mime: "application/pdf",
    tamanho: 2048,
    estado: "pronto",
    origem: "pdf",
    criadoEm: "2026-11-05T13:05:00Z",
    ...parcial,
  };
}

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <DocumentosDoProcesso contatoId={CONTATO} />
    </QueryClientProvider>,
  );
}

const objeto = (v: unknown): Record<string, unknown> =>
  typeof v === "object" && v !== null ? { ...v } : {};

const problema = (status: number, detail: string) =>
  HttpResponse.json({ status, title: "erro", detail }, { status });

// a lista começa com `inicial`; cada POST captura o corpo e responde com `resposta`
function servir(
  inicial: DocumentoDoProcesso[],
  rota: "texto" | "link",
  resposta: () => Response,
) {
  const corpos: Record<string, unknown>[] = [];
  servidor.use(
    http.get("*/v1/contatos/:id/documentos-minuta", () =>
      HttpResponse.json({ itens: inicial }),
    ),
    http.post(
      `*/v1/contatos/:id/documentos-minuta/${rota}`,
      async ({ request }) => {
        corpos.push(objeto(await request.json()));
        return resposta();
      },
    ),
  );
  return corpos;
}

describe("Colar texto", () => {
  it("conta os caracteres, manda título, texto e chave e fecha o formulário", async () => {
    const corpos = servir([], "texto", () =>
      HttpResponse.json(
        documento({ origem: "texto", titulo: "Petição do réu" }),
        { status: 201 },
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Colar texto" }));
    const form = screen.getByRole("form", { name: "Colar texto" });
    fireEvent.change(within(form).getByLabelText("Título"), {
      target: { value: "Petição do réu" },
    });
    fireEvent.change(within(form).getByLabelText("Texto"), {
      target: { value: "Excelentíssimo" },
    });
    expect(within(form).getByText("14 de 600.000 caracteres")).toBeTruthy();
    fireEvent.click(
      within(form).getByRole("button", { name: "Guardar texto" }),
    );
    await waitFor(() =>
      expect(screen.queryByRole("form", { name: "Colar texto" })).toBeNull(),
    );
    expect(corpos[0]).toMatchObject({
      titulo: "Petição do réu",
      texto: "Excelentíssimo",
    });
    expect(corpos[0]?.chaveIdempotencia).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("422 mostra o motivo e o reenvio troca a chave", async () => {
    const corpos = servir([], "texto", () =>
      problema(422, "o texto tem byte nulo"),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Colar texto" }));
    fireEvent.change(screen.getByLabelText("Título"), {
      target: { value: "Decisão" },
    });
    fireEvent.change(screen.getByLabelText("Texto"), {
      target: { value: "x" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Guardar texto" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "o texto tem byte nulo",
    );
    fireEvent.click(screen.getByRole("button", { name: "Guardar texto" }));
    await waitFor(() => expect(corpos).toHaveLength(2));
    expect(corpos[1]?.chaveIdempotencia).not.toBe(corpos[0]?.chaveIdempotencia);
  });

  it("queda de conexão: o mesmo texto de novo reusa a chave", async () => {
    const corpos = servir([], "texto", () => HttpResponse.error());
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Colar texto" }));
    fireEvent.change(screen.getByLabelText("Título"), {
      target: { value: "Decisão" },
    });
    fireEvent.change(screen.getByLabelText("Texto"), {
      target: { value: "x" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Guardar texto" }));
    await screen.findByRole("alert");
    fireEvent.click(screen.getByRole("button", { name: "Guardar texto" }));
    await waitFor(() => expect(corpos).toHaveLength(2));
    expect(corpos[1]?.chaveIdempotencia).toBe(corpos[0]?.chaveIdempotencia);
  });

  it("conta e corta por caractere, não por unidade UTF-16", async () => {
    servir([], "texto", () =>
      HttpResponse.json(documento({}), { status: 201 }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Colar texto" }));
    fireEvent.change(screen.getByLabelText("Texto"), {
      target: { value: "§𝄞😀" },
    });
    expect(screen.getByText("3 de 600.000 caracteres")).toBeTruthy();
    const titulo = screen.getByLabelText("Título");
    fireEvent.change(titulo, { target: { value: "😀".repeat(161) } });
    expect(titulo).toHaveProperty("value", "😀".repeat(160));
  });
});

describe("Adicionar link", () => {
  it("mostra baixando enquanto espera e 422 com o motivo (cenário 31)", async () => {
    let soltar: () => void = () => {};
    const espera = new Promise<void>((r) => (soltar = r));
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json({ itens: [] }),
      ),
      http.post("*/v1/contatos/:id/documentos-minuta/link", async () => {
        await espera;
        return problema(422, "o endereço é da rede interna");
      }),
    );
    montar();
    fireEvent.click(
      await screen.findByRole("button", { name: "Adicionar link" }),
    );
    fireEvent.change(screen.getByLabelText("Endereço"), {
      target: { value: ENDERECO },
    });
    fireEvent.click(screen.getByRole("button", { name: "Baixar link" }));
    expect(
      await screen.findByRole("button", { name: "Baixando…" }),
    ).toHaveProperty("disabled", true);
    soltar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "o endereço é da rede interna",
    );
    expect(screen.getByRole("form", { name: "Adicionar link" })).toBeTruthy();
  });

  it("manda a URL e a chave e fecha o formulário", async () => {
    const corpos = servir([], "link", () =>
      HttpResponse.json(documento({ origem: "link", url: ENDERECO }), {
        status: 201,
      }),
    );
    montar();
    fireEvent.click(
      await screen.findByRole("button", { name: "Adicionar link" }),
    );
    fireEvent.change(screen.getByLabelText("Endereço"), {
      target: { value: ` ${ENDERECO} ` },
    });
    fireEvent.click(screen.getByRole("button", { name: "Baixar link" }));
    await waitFor(() =>
      expect(screen.queryByRole("form", { name: "Adicionar link" })).toBeNull(),
    );
    expect(corpos[0]).toMatchObject({ url: ENDERECO });
    expect(corpos[0]?.chaveIdempotencia).toMatch(/^[0-9a-f-]{36}$/);
  });
});

describe("lista dos documentos", () => {
  it("mostra a origem, o título e o endereço do link", async () => {
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json({
          itens: [
            documento({}),
            documento({
              origem: "texto",
              titulo: "Petição do réu",
              nomeArquivo: "texto.txt",
            }),
            documento({
              origem: "link",
              titulo: "Notícia do caso",
              url: ENDERECO,
            }),
          ],
        }),
      ),
    );
    montar();
    const itens = await screen.findAllByRole("listitem");
    expect(itens[0]?.textContent).toContain("inicial.pdf");
    expect(itens[0]?.textContent).toContain("PDF");
    expect(itens[1]?.textContent).toContain("Petição do réu");
    expect(itens[1]?.textContent).not.toContain("texto.txt");
    expect(itens[1]?.textContent).toContain("Texto");
    const link = within(itens[2] ?? document.body).getByRole("link", {
      name: ENDERECO,
    });
    expect(link.getAttribute("href")).toBe(ENDERECO);
    expect(itens[2]?.textContent).toContain("Notícia do caso");
  });
});
