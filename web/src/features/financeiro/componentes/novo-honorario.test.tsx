import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { comprovantesVazios, painelVazio, semanaVazia } from "../mocks/painel";
import { afterAll, afterEach, beforeAll, expect, it } from "vitest";

import { TelaDoFinanceiro } from "./tela-do-financeiro";

const servidor = setupServer(painelVazio, semanaVazia, comprovantesVazios);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = {
  id: "00000000-0000-7000-8000-000000000001",
  nome: "Josefa Almeida",
  canal: "whatsapp",
};

interface Pedido {
  chave: string | null;
  corpo: unknown;
}

function preparar(responder: (n: number) => Response) {
  const pedidos: Pedido[] = [];
  servidor.use(
    http.get("*/v1/honorarios", () => HttpResponse.json({ itens: [], total: 0 })),
    http.get("*/v1/contatos", () => HttpResponse.json({ itens: [CONTATO] })),
    http.post("*/v1/honorarios", async ({ request }) => {
      pedidos.push({
        chave: request.headers.get("Idempotency-Key"),
        corpo: await request.json(),
      });
      return responder(pedidos.length);
    }),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoFinanceiro admin={false} euId="u-1" />
    </QueryClientProvider>,
  );
  return pedidos;
}

async function preencher() {
  fireEvent.click(await screen.findByRole("button", { name: "Novo honorário" }));
  fireEvent.change(screen.getByLabelText("Contato"), {
    target: { value: "Jo" },
  });
  fireEvent.click(await screen.findByRole("button", { name: "Josefa Almeida" }));
  fireEvent.change(screen.getByLabelText("Descrição"), {
    target: { value: "Ação previdenciária" },
  });
  fireEvent.change(screen.getByLabelText("Valor total"), {
    target: { value: "R$ 1.000,00" },
  });
  fireEvent.change(screen.getByLabelText("Parcelas"), {
    target: { value: "3" },
  });
  fireEvent.change(screen.getByLabelText("Primeiro vencimento"), {
    target: { value: "2027-01-31" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Salvar honorário" }));
}

const problema = (status: number, title: string) =>
  HttpResponse.json(
    { status, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

it("cria em centavos com o contato escolhido e fecha", async () => {
  const pedidos = preparar(() => HttpResponse.json({}, { status: 201 }));
  await preencher();
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(pedidos[0]?.corpo).toEqual({
    contatoId: CONTATO.id,
    descricao: "Ação previdenciária",
    valorTotalCentavos: 100000,
    forma: "parcelado",
    parcelas: 3,
    primeiroVencimento: "2027-01-31",
  });
  expect(pedidos[0]?.chave).toMatch(/^[0-9a-f-]{36}$/);
});

it("mostra o 422 junto ao campo do valor", async () => {
  preparar(() => problema(422, "Valor precisa ser maior que zero"));
  await preencher();
  const alerta = await screen.findByRole("alert");
  expect(alerta.textContent).toBe("Valor precisa ser maior que zero");
  expect(alerta.parentElement?.textContent).toContain("Valor total");
  expect(screen.getByRole("dialog")).toBeTruthy();
});

it("tenta de novo com a mesma Idempotency-Key", async () => {
  const pedidos = preparar((n) =>
    n === 1 ? problema(500, "erro interno") : HttpResponse.json({}, { status: 201 }),
  );
  await preencher();
  expect((await screen.findByRole("alert")).textContent).toBe(
    "Não foi possível salvar. Tente de novo.",
  );
  fireEvent.click(screen.getByRole("button", { name: "Salvar honorário" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(pedidos).toHaveLength(2);
  expect(pedidos[1]?.chave).toBe(pedidos[0]?.chave);
});
