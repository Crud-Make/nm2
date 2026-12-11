import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, it } from "vitest";

import { TelaDeRecebimentos } from "./tela-de-recebimentos";

const CLIENTE_ID = "00000000-0000-7000-8000-0000000000c1";
const RESPONSAVEL_ID = "00000000-0000-7000-8000-0000000000a1";

const servidor = setupServer(
  http.get("*/v1/recebimentos", () =>
    HttpResponse.json({ itens: [], total: 0 }),
  ),
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({
      itens: [{ id: RESPONSAVEL_ID, nome: "Carla Dias", papel: "atendente" }],
    }),
  ),
  http.get("*/v1/clientes", () =>
    HttpResponse.json({
      itens: [{ id: CLIENTE_ID, nome: "Maria Souza" }],
      total: 1,
      pagina: 1,
      porPagina: 8,
    }),
  ),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

interface Pedido {
  chave: string | null;
  corpo: Record<string, unknown>;
}

function montar(responder: () => Response) {
  const pedidos: Pedido[] = [];
  servidor.use(
    http.post("*/v1/recebimentos", async ({ request }) => {
      pedidos.push({
        chave: request.headers.get("Idempotency-Key"),
        corpo: (await request.json()) as Record<string, unknown>,
      });
      return responder();
    }),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeRecebimentos />
    </QueryClientProvider>,
  );
  return pedidos;
}

async function abrir() {
  fireEvent.click(
    await screen.findByRole("button", { name: "Novo recebimento" }),
  );
  expect(await screen.findByRole("dialog")).toBeTruthy();
}

async function escolherMaria() {
  fireEvent.change(screen.getByLabelText("Cliente"), {
    target: { value: "Ma" },
  });
  fireEvent.click(await screen.findByRole("button", { name: "Maria Souza" }));
}

const problema = (status: number, title: string) =>
  HttpResponse.json(
    { status, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

it("sem cliente não grava; processo e responsável são opcionais", async () => {
  const pedidos = montar(() =>
    HttpResponse.json({ id: CLIENTE_ID }, { status: 201 }),
  );
  await abrir();
  fireEvent.click(screen.getByRole("button", { name: "Cadastrar" }));
  expect((await screen.findByRole("alert")).textContent).toBe(
    "Selecione o cliente.",
  );
  expect(pedidos).toHaveLength(0);

  await escolherMaria();
  fireEvent.click(screen.getByRole("button", { name: "Cadastrar" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(pedidos).toHaveLength(1);
  expect(pedidos[0]?.corpo).toEqual({
    tipo: "administrativo",
    clienteId: CLIENTE_ID,
  });
  expect(pedidos[0]?.corpo).not.toHaveProperty("processoId");
  expect(pedidos[0]?.corpo).not.toHaveProperty("responsavelId");
  expect(pedidos[0]?.chave).toMatch(/^[0-9a-f-]{36}$/);
});

it("mostra o 422 do servidor e mantém o formulário", async () => {
  montar(() => problema(422, "Sem cliente."));
  await abrir();
  await escolherMaria();
  fireEvent.click(screen.getByRole("button", { name: "Cadastrar" }));
  expect((await screen.findByRole("alert")).textContent).toBe("Sem cliente.");
  expect(screen.getByRole("dialog")).toBeTruthy();
});
