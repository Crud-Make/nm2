import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Comprovante } from "../api/comprovantes";
import { ComprovantesAConfirmar } from "./comprovantes-a-confirmar";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const SUGERIDA = "00000000-0000-7000-8000-000000000011";

const JOSEFA: Comprovante = {
  id: "00000000-0000-7000-8000-000000000100",
  contato: { id: "00000000-0000-7000-8000-000000000001", nome: "Josefa Almeida" },
  mensagemId: "00000000-0000-7000-8000-000000000200",
  valorCentavos: 33333,
  pagoEm: "2026-11-03",
  banco: "Nubank",
  temImagem: false,
  confianca: "media",
  situacao: "novo",
  recebidoEm: "2026-11-03T13:00:00Z",
  sugestao: {
    parcelaId: SUGERIDA,
    honorarioId: "00000000-0000-7000-8000-000000000010",
    descricao: "Aposentadoria rural",
    numero: 1,
    valorCentavos: 33333,
    vencimento: "2026-11-30",
  },
  motivoSugestao: "O valor bate com a parcela 1, de R$ 333,33.",
};

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <ComprovantesAConfirmar />
    </QueryClientProvider>,
  );
}

function lista(itens: Comprovante[]) {
  return http.get("*/v1/comprovantes", () => HttpResponse.json({ itens }));
}

describe("Comprovantes a confirmar", () => {
  it("mostra o vazio explicando de onde vêm os comprovantes", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByText("Nada esperando decisão.")).toBeTruthy();
  });

  it("mostra o erro e tenta de novo", async () => {
    servidor.use(http.get("*/v1/comprovantes", () => new HttpResponse(null, { status: 500 })));
    montar();
    expect(await screen.findByText("Não foi possível carregar os comprovantes.")).toBeTruthy();
    servidor.use(lista([]));
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Nada esperando decisão.")).toBeTruthy();
  });

  it("lista com valor, leitura, sugestão e motivo", async () => {
    servidor.use(lista([JOSEFA]));
    montar();
    expect(await screen.findByText("Josefa Almeida")).toBeTruthy();
    expect(screen.getAllByText("R$ 333,33").length).toBeGreaterThan(0);
    expect(screen.getAllByText("leitura media").length).toBeGreaterThan(0);
    const select = screen.getByLabelText<HTMLSelectElement>("A qual parcela: Josefa Almeida");
    expect(select.value).toBe(SUGERIDA);
    expect(screen.getByLabelText(/O valor bate com a parcela 1/)).toBeTruthy();
  });

  it("confirma com a parcela sugerida e avisa a baixa", async () => {
    let corpo: unknown;
    servidor.use(
      lista([JOSEFA]),
      http.post("*/v1/comprovantes/:id/confirmar", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ id: JOSEFA.id, situacao: "confirmado", parcelaId: SUGERIDA });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Confirmar" }));
    expect(await screen.findByText("Pagamento confirmado e parcela baixada.")).toBeTruthy();
    expect(corpo).toEqual({ parcelaId: SUGERIDA });
  });

  it("confirma avulso sem mandar parcela", async () => {
    let corpo: unknown;
    servidor.use(
      lista([{ ...JOSEFA, sugestao: undefined, motivoSugestao: undefined }]),
      http.get("*/v1/honorarios", () => HttpResponse.json({ itens: [], total: 0 })),
      http.post("*/v1/comprovantes/:id/confirmar", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ id: JOSEFA.id, situacao: "confirmado" });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Confirmar" }));
    expect(await screen.findByText("Pagamento confirmado como recebimento avulso.")).toBeTruthy();
    expect(corpo).toEqual({});
  });

  it("mostra o 409 de já decidido", async () => {
    servidor.use(
      lista([JOSEFA]),
      http.post("*/v1/comprovantes/:id/descartar", () =>
        HttpResponse.json(
          { title: "Este pagamento já foi decidido.", status: 409 },
          { status: 409, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Descartar" }));
    expect(await screen.findByText("Este pagamento já foi decidido.")).toBeTruthy();
  });
});
