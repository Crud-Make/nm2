import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { PainelDoCaco } from "./painel-do-caco";

const memoria = (id: number, texto: string, dono: object) => ({
  id: `0193a5c0-0000-7000-8000-00000000000${id}`,
  tipo: "combinado",
  texto,
  criadaEm: "2026-03-12T12:00:00Z",
  atualizadaEm: "2026-03-12T12:00:00Z",
  ...dono,
});
const itens = [
  memoria(1, "Paga em 3 vezes", { clienteId: "c1", clienteNome: "Maria Souza" }),
  memoria(2, "Paga à vista", { clienteId: "c2", clienteNome: "Maria Souza" }),
  memoria(3, "Prefere tópicos", { usuarioId: "u1", usuarioNome: "Bia" }),
  memoria(4, "Fecha às 18h", {}),
];

const servidor = setupServer(
  http.get("*/v1/eu", () => HttpResponse.json({ papel: "atendente" })),
  http.get("*/v1/caco/acoes", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/caco/memorias", () => HttpResponse.json({ itens })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "bypass" }));
afterEach(() => cleanup());
afterAll(() => servidor.close());

describe("PainelDoCaco", () => {
  it("diz de quem é cada memória, sem juntar clientes de mesmo nome", async () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <PainelDoCaco />
      </QueryClientProvider>,
    );
    await screen.findByText("Fecha às 18h");
    const grupos = screen
      .getAllByRole("heading", { level: 4 })
      .map((h) => [h.textContent, within(h.parentElement ?? h).getAllByRole("listitem").length]);
    expect(grupos).toEqual([
      ["Cliente: Maria Souza", 1],
      ["Cliente: Maria Souza", 1],
      ["Bia", 1],
      ["Escritório", 1],
    ]);
  });
});
