import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Pasta } from "../api/pasta";
import { PropriedadesDaPasta } from "./propriedades-da-pasta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-4000-8000-000000000101";
const pasta: Pasta = {
  id: ID,
  nome: "Cliente Exemplo",
  area: "previdenciario",
  status: "em_andamento",
  urgencia: "normal",
  contatos: [],
  criadoEm: "2026-10-01T12:00:00Z",
  atualizadoEm: "2026-10-01T12:00:00Z",
};

function montar(corpos: unknown[], extra: HttpHandler[] = []) {
  servidor.use(
    ...extra,
    http.get("*/v1/listas/:tipo", () => HttpResponse.json([])),
    http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
    http.get("*/v1/processos", () => HttpResponse.json({ itens: [] })),
    http.patch("*/v1/clientes/:id", async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json(pasta);
    }),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <PropriedadesDaPasta pasta={pasta} aoAbrirProcesso={() => undefined} />
    </QueryClientProvider>,
  );
}

describe("propriedades da pasta (spec 070, cenário 3)", () => {
  it("valor vazio aparece como Vazio e o processo sem nenhum também", async () => {
    montar([]);
    expect(
      screen.getByRole("button", { name: "Prazo estimado: vazio. Editar" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Etiquetas: vazio. Editar" }),
    ).toBeTruthy();
    // prazo, etiquetas, processo, responsáveis e cor
    await waitFor(() => expect(screen.getAllByText("Vazio")).toHaveLength(5));
  });

  it("a seta passa para o próximo status e o ✓ conclui", async () => {
    const corpos: unknown[] = [];
    montar(corpos);
    fireEvent.click(
      screen.getByRole("button", { name: "Passar para Pronto para protocolo" }),
    );
    await waitFor(() =>
      expect(corpos).toEqual([{ status: "pronto_para_protocolo" }]),
    );
    fireEvent.click(screen.getByRole("button", { name: "Concluir" }));
    await waitFor(() => expect(corpos).toContainEqual({ status: "concluido" }));
  });

  it("clicar no valor edita ali mesmo e grava ao sair", async () => {
    const corpos: unknown[] = [];
    montar(corpos);
    fireEvent.click(
      screen.getByRole("button", { name: "Etiquetas: vazio. Editar" }),
    );
    const campo = screen.getByRole("textbox", { name: "Etiquetas" });
    fireEvent.change(campo, { target: { value: "INSS, rural" } });
    fireEvent.blur(campo);
    await waitFor(() =>
      expect(corpos).toEqual([{ palavrasChave: "INSS, rural" }]),
    );
  });

  it("escolher uma cor grava a cor do cliente", async () => {
    const corpos: unknown[] = [];
    montar(corpos);
    fireEvent.click(screen.getByRole("button", { name: /^Cor: .*Trocar$/ }));
    fireEvent.click(screen.getByRole("radio", { name: "Verde" }));
    await waitFor(() => expect(corpos).toEqual([{ cor: "verde" }]));
  });
});
