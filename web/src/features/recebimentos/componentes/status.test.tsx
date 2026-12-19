import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, it } from "vitest";

import type { Recebimento } from "../api/recebimentos";
import { TelaDeRecebimentos } from "./tela-de-recebimentos";

const ID = "00000000-0000-7000-8000-000000000011";

const MARIA: Recebimento = {
  id: ID,
  tipo: "administrativo",
  cliente: { id: "00000000-0000-7000-8000-0000000000c1", nome: "Maria Souza" },
  numeroBeneficio: "1234567890",
  prazoEsperadoDias: 60,
  status: "aguardando",
  valorAguardandoCentavos: 900000,
  diasParaPagamento: 4,
  criadoEm: "2026-06-01T12:00:00Z",
  atualizadoEm: "2026-06-01T12:00:00Z",
};

const servidor = setupServer(
  http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

interface Pedido {
  status: string;
  chave: string | null;
}

function montar(responder: (pedido: Pedido) => Response) {
  const pedidos: Pedido[] = [];
  const caixa = { atual: [MARIA] };
  servidor.use(
    http.get("*/v1/recebimentos", () =>
      HttpResponse.json({ itens: caixa.atual, total: caixa.atual.length }),
    ),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeRecebimentos />
    </QueryClientProvider>,
  );
  const prepararMudanca = () =>
    servidor.use(
      http.patch(
        /\/v1\/recebimentos\/[^/]+$/,
        patchDe(pedidos, caixa, responder),
      ),
    );
  return { pedidos, prepararMudanca };
}

function patchDe(
  pedidos: Pedido[],
  caixa: { atual: Recebimento[] },
  responder: (pedido: Pedido) => Response,
) {
  return async ({ request }: { request: Request }) => {
    const corpo = (await request.json()) as { status: string };
    const pedido = {
      status: corpo.status,
      chave: request.headers.get("Idempotency-Key"),
    };
    pedidos.push(pedido);
    const resposta = responder(pedido);
    if (resposta.status === 200) caixa.atual = [];
    return resposta;
  };
}

const problema = (status: number, title: string) =>
  HttpResponse.json(
    { status, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

it("leva aguardando a pago e tira da lista", async () => {
  const { pedidos, prepararMudanca } = montar(() =>
    HttpResponse.json({ ...MARIA, status: "pago" }),
  );
  const botao = await screen.findByRole("button", { name: "Marcar pago" });
  prepararMudanca();
  fireEvent.click(botao);
  expect(await screen.findByText("Nenhum recebimento encontrado")).toBeTruthy();
  expect(pedidos[0]?.status).toBe("pago");
  expect(pedidos[0]?.chave).toMatch(/^[0-9a-f-]{36}$/);
});

it("leva aguardando a cancelado", async () => {
  const { pedidos, prepararMudanca } = montar(() =>
    HttpResponse.json({ ...MARIA, status: "cancelado" }),
  );
  const botao = await screen.findByRole("button", { name: "Marcar cancelado" });
  prepararMudanca();
  fireEvent.click(botao);
  expect(await screen.findByText("Nenhum recebimento encontrado")).toBeTruthy();
  expect(pedidos[0]?.status).toBe("cancelado");
});

it("mostra o 409 quando o recebimento já saiu de aguardando", async () => {
  const { prepararMudanca } = montar(() =>
    problema(409, "Já pago ou cancelado"),
  );
  const botao = await screen.findByRole("button", { name: "Marcar pago" });
  prepararMudanca();
  fireEvent.click(botao);
  expect((await screen.findByRole("alert")).textContent).toBe(
    "Já pago ou cancelado",
  );
  expect(screen.getByText("Maria Souza")).toBeTruthy();
});
