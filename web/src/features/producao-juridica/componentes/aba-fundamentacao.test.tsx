import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaProducao, NORMA_DE_EXEMPLO } from "../mocks/handlers";
import { AbaFundamentacao } from "./aba-fundamentacao";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ARTIGO = { norma: "CC", numero: "Art. 186", texto: "Aquele que, por ação ou omissão..." };

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <AbaFundamentacao />
    </QueryClientProvider>,
  );
}

function perguntar(texto: string) {
  fireEvent.change(screen.getByLabelText("Pergunta à legislação"), { target: { value: texto } });
  fireEvent.click(screen.getByRole("button", { name: "Consultar" }));
}

describe("AbaFundamentacao", () => {
  it("sem norma carregada mostra o estado vazio (cenário 28)", async () => {
    servidor.use(
      ...criarHandlersDaProducao({ normas: [{ ...NORMA_DE_EXEMPLO, carregadaEm: undefined }] }),
    );
    montar();
    expect(await screen.findByText("A legislação ainda não foi carregada")).toBeTruthy();
  });

  it("erro ao ler as normas oferece tentar de novo", async () => {
    servidor.use(http.get("*/v1/legislacao/normas", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("carregar a legislação");
  });

  it("pergunta curta avisa sem chamar o servidor", async () => {
    servidor.use(...criarHandlersDaProducao());
    montar();
    await screen.findByText("Pergunte à legislação");
    perguntar("abc");
    expect(screen.getByRole("alert").textContent).toBe(
      "Escreva a pergunta com um pouco mais de detalhe.",
    );
  });

  it("manda a norma escolhida e mostra resposta e artigo citado", async () => {
    let corpo: unknown;
    servidor.use(
      http.post("*/v1/legislacao/perguntas", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({
          encontrouArtigos: true,
          artigos: [ARTIGO],
          resposta: "Pelo Art. 186 do CC...",
        });
      }),
      ...criarHandlersDaProducao(),
    );
    montar();
    expect(await screen.findByText("2046")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Norma"), { target: { value: "CC" } });
    perguntar("responsabilidade civil");
    expect(await screen.findByText("Pelo Art. 186 do CC...")).toBeTruthy();
    expect(screen.getByText("Art. 186")).toBeTruthy();
    expect(corpo).toEqual({ pergunta: "responsabilidade civil", norma: "CC" });
  });

  it("IA fora devolve os artigos com o motivo (cenários 29-31)", async () => {
    servidor.use(
      ...criarHandlersDaProducao({
        resposta: { encontrouArtigos: true, artigos: [ARTIGO], motivoIA: "sem_credito" },
      }),
    );
    montar();
    await screen.findByText("Pergunte à legislação");
    perguntar("responsabilidade civil");
    expect((await screen.findByRole("status")).textContent).toContain("limite de gasto");
    expect(screen.getByText("Art. 186")).toBeTruthy();
  });

  it("sem artigo diz que não encontrou", async () => {
    servidor.use(...criarHandlersDaProducao());
    montar();
    await screen.findByText("Pergunte à legislação");
    perguntar("assunto inexistente");
    await waitFor(() => expect(screen.getByText("Nenhum artigo encontrado")).toBeTruthy());
  });
});
