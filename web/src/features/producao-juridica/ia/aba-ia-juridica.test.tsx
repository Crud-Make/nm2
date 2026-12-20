import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { AbaIaJuridica } from "./aba-ia-juridica";
import { lerAnexo } from "./ler-anexo";

vi.mock("pdfjs-dist", () => ({
  GlobalWorkerOptions: {},
  getDocument: () => ({
    promise: Promise.resolve({
      numPages: 1,
      getPage: () => Promise.resolve({ getTextContent: () => Promise.resolve({ items: [] }) }),
    }),
  }),
}));
vi.mock("pdfjs-dist/build/pdf.worker.min.mjs?url", () => ({ default: "worker.js" }));

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ROTA = "*/v1/ia-juridica/perguntar";

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <AbaIaJuridica />
    </QueryClientProvider>,
  );
}

function perguntar(texto: string) {
  fireEvent.change(screen.getByLabelText("Pergunta"), { target: { value: texto } });
  fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
}

describe("AbaIaJuridica", () => {
  it("mensagem vazia avisa sem chamar o servidor", () => {
    montar();
    perguntar("   ");
    expect(screen.getByRole("alert").textContent).toBe("Escreva sua pergunta.");
  });

  it("responde, manda o anexo de texto e copia a resposta", async () => {
    let corpo: unknown;
    servidor.use(
      http.post(ROTA, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ resposta: "Resposta de exemplo" });
      }),
    );
    const escrever = vi.fn().mockResolvedValue(undefined);
    Object.assign(navigator, { clipboard: { writeText: escrever } });
    montar();
    const arquivo = new File(["texto do anexo"], "nota.txt", { type: "text/plain" });
    fireEvent.change(screen.getByLabelText("Arquivo do anexo"), { target: { files: [arquivo] } });
    expect(await screen.findByText("nota.txt")).toBeTruthy();
    perguntar("Resuma");
    expect(await screen.findByText("Resposta de exemplo")).toBeTruthy();
    expect(corpo).toEqual({
      pergunta: "Resuma",
      historico: [],
      anexo: "texto do anexo",
      anexoNome: "nota.txt",
    });
    fireEvent.click(screen.getByRole("button", { name: "Copiar" }));
    await waitFor(() => expect(escrever).toHaveBeenCalledWith("Resposta de exemplo"));
  });
});

describe("AbaIaJuridica: fontes oficiais (spec 093)", () => {
  it("mostra as fontes oficiais da resposta e manda o histórico só com papel e texto", async () => {
    let corpo: unknown;
    servidor.use(
      http.post(ROTA, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({
          resposta: "Resposta com fonte",
          fontes: [{ url: "https://www.planalto.gov.br/cf.htm", titulo: "Constituição Federal" }],
        });
      }),
    );
    montar();
    perguntar("Primeira");
    const link = await screen.findByRole("link", { name: "Constituição Federal" });
    expect(link.getAttribute("target")).toBe("_blank");
    perguntar("Segunda");
    await waitFor(() =>
      expect(corpo).toMatchObject({
        historico: [
          { papel: "usuario", texto: "Primeira" },
          { papel: "assistente", texto: "Resposta com fonte" },
        ],
      }),
    );
    expect(Object.keys((corpo as { historico: object[] }).historico[1] ?? {})).toEqual([
      "papel",
      "texto",
    ]);
  });

  it("sem consulta aos sites oficiais, avisa embaixo da resposta", async () => {
    servidor.use(
      http.post(ROTA, () =>
        HttpResponse.json({
          resposta: "Resposta sem busca",
          fontes: [],
          pesquisaWebIndisponivel: true,
        }),
      ),
    );
    montar();
    perguntar("Qual o prazo?");
    expect(
      await screen.findByText(
        "Não consegui consultar os sites oficiais agora; a resposta veio sem consulta.",
      ),
    ).toBeTruthy();
  });
});

describe("AbaIaJuridica: falha", () => {
  it("falha mostra o motivo e devolve a pergunta ao campo", async () => {
    servidor.use(
      http.post(ROTA, () =>
        HttpResponse.json(
          { status: 503, title: "IA fora", motivo: "sem_chave" },
          { status: 503, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    montar();
    perguntar("Qual o prazo?");
    expect((await screen.findByRole("alert")).textContent).toContain(
      "A IA ainda não foi conectada",
    );
    expect((screen.getByLabelText("Pergunta") as HTMLTextAreaElement).value).toBe("Qual o prazo?");
  });
});

describe("lerAnexo", () => {
  it("PDF sem texto é tratado como digitalizado", async () => {
    const r = await lerAnexo(new File(["%PDF"], "scan.pdf", { type: "application/pdf" }));
    expect(r).toEqual({ ok: false, motivo: expect.stringContaining("digitalizado") });
  });

  it("corta o texto em 24.000 caracteres e recusa outro tipo", async () => {
    const r = await lerAnexo(new File(["a".repeat(30000)], "longo.md"));
    expect(r.ok && r.texto.length).toBe(24000);
    expect((await lerAnexo(new File(["x"], "foto.png"))).ok).toBe(false);
  });
});
