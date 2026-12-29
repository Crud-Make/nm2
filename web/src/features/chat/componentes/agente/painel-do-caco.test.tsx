import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { PainelDoCaco } from "./painel-do-caco";

const memoria = (id: number, texto: string, dono: object) => ({
  id: `0193a5c0-0000-7000-8000-00000000000${id}`,
  tipo: "combinado",
  texto,
  criadaEm: "2026-03-12T12:00:00Z",
  atualizadaEm: "2026-03-12T12:00:00Z",
  podeEditar: true,
  ...dono,
});
const itens = [
  memoria(1, "Paga em 3 vezes", { clienteId: "c1", clienteNome: "Maria Souza" }),
  memoria(2, "Paga à vista", { clienteId: "c2", clienteNome: "Maria Souza" }),
  memoria(3, "Prefere tópicos", { usuarioId: "u1", usuarioNome: "Bia" }),
  memoria(4, "Fecha às 18h", { podeEditar: false }),
];

const servidor = setupServer(
  http.get("*/v1/eu", () => HttpResponse.json({ papel: "atendente" })),
  http.get("*/v1/caco/acoes", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/caco/memorias", () => HttpResponse.json({ itens })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "bypass" }));
afterEach(() => cleanup());
afterAll(() => servidor.close());

function montar() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PainelDoCaco />
    </QueryClientProvider>,
  );
}

const linha = async (texto: string) => {
  const li = (await screen.findByText(texto)).closest("li");
  if (li === null) throw new Error(`sem linha: ${texto}`);
  return within(li);
};

describe("PainelDoCaco", () => {
  it("diz de quem é cada memória, sem juntar clientes de mesmo nome", async () => {
    montar();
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

  it("só mostra editar e apagar no que a pessoa pode mudar", async () => {
    montar();
    expect((await linha("Fecha às 18h")).queryAllByRole("button")).toHaveLength(0);
    const minha = await linha("Prefere tópicos");
    expect(minha.getAllByRole("button").map((b) => b.textContent)).toEqual(["Editar", "Apagar"]);
  });

  it("o 403 ao editar e ao apagar mostra o motivo do servidor", async () => {
    const motivo = "só a direção muda a memória do escritório";
    const recusar = () => HttpResponse.json({ title: motivo, status: 403 }, { status: 403 });
    servidor.use(http.patch("*/v1/caco/memorias/:id", recusar), http.delete("*/v1/caco/memorias/:id", recusar));
    vi.stubGlobal("confirm", () => true);
    montar();
    fireEvent.click((await linha("Prefere tópicos")).getByText("Apagar"));
    expect((await screen.findByRole("alert")).textContent).toBe(motivo);
    fireEvent.click((await linha("Paga à vista")).getByText("Editar"));
    fireEvent.click(screen.getByText("Salvar"));
    await waitFor(() => expect(screen.getAllByRole("alert").map((a) => a.textContent)).toEqual([motivo, motivo]));
    vi.unstubAllGlobals();
  });
});
