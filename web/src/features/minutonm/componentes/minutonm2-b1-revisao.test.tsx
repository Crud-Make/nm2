import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Estilo } from "../api/estilo";
import type { PerfilEscrita } from "../api/perfis";
import { MeuEstilo } from "./meu-estilo";
import { PedirMinuta } from "./pedir-minuta";
import { PerfisDeEscrita } from "./perfis-de-escrita";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  window.localStorage.clear();
});
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const PERFIL = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c20";
const VIVA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c21";
const MORTA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c22";
const vazio = { itens: [] };

const estilo: Estilo = {
  ativo: false,
  minimo: 3,
  pecas: [
    {
      id: VIVA,
      tipo: "estilo",
      nomeArquivo: "Peça de exemplo 1.docx",
      mime: "application/pdf",
      tamanho: 1000,
      estado: "pronto",
      criadoEm: "2026-11-05T13:00:00Z",
    },
  ],
};

const perfil: PerfilEscrita = {
  id: PERFIL,
  nome: "Contestação trabalhista",
  campos: { tom: "firme", formalidade: "formal", extensao: "media" },
  pecaIds: [VIVA, MORTA],
  criadoEm: "2026-11-05T13:00:00Z",
  atualizadoEm: "2026-11-05T13:10:00Z",
};

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const raiz = createRootRoute({ component: Outlet });
  const inicio = createRoute({
    getParentRoute: () => raiz,
    path: "/",
    component: () => ui,
  });
  const router = createRouter({
    routeTree: raiz.addChildren([inicio]),
    history: createMemoryHistory({ initialEntries: ["/"] }),
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

const objeto = (v: unknown): Record<string, unknown> =>
  typeof v === "object" && v !== null ? { ...v } : {};

// conta as leituras da lista de perfis; `itens` muda entre leituras
function servirPerfis(itens: () => PerfilEscrita[]) {
  const leituras = { total: 0 };
  servidor.use(
    http.get("*/v1/perfis-escrita", () => {
      leituras.total += 1;
      return HttpResponse.json({ itens: itens() });
    }),
    http.get("*/v1/estilo", () => HttpResponse.json(estilo)),
  );
  return leituras;
}

describe("peças mortas e perfil apagado", () => {
  it("o PUT só leva as peças que ainda estão em Meu estilo", async () => {
    servirPerfis(() => [perfil]);
    let corpo: Record<string, unknown> = {};
    servidor.use(
      http.put("*/v1/perfis-escrita/:id", async ({ request }) => {
        corpo = objeto(await request.json());
        return HttpResponse.json(perfil);
      }),
    );
    montar(<PerfisDeEscrita />);
    fireEvent.click(
      await screen.findByRole("button", {
        name: "Editar Contestação trabalhista",
      }),
    );
    await screen.findByRole("checkbox", { name: /Peça de exemplo 1/ });
    fireEvent.click(screen.getByRole("button", { name: "Salvar perfil" }));
    await waitFor(() => expect(corpo.pecaIds).toEqual([VIVA]));
  });

  it("tirar peça de Meu estilo relê os perfis", async () => {
    const leituras = servirPerfis(() => [perfil]);
    servidor.use(
      http.delete(
        "*/v1/estilo/:id",
        () => new HttpResponse(null, { status: 204 }),
      ),
    );
    montar(
      <>
        <MeuEstilo />
        <PerfisDeEscrita />
      </>,
    );
    fireEvent.click(
      await screen.findByRole("button", { name: /^Tirar Peça de exemplo 1/ }),
    );
    await waitFor(() => expect(leituras.total).toBe(2));
  });

  it("404 de perfil apagado avisa, relê os perfis e volta a Sem perfil", async () => {
    let apagado = false;
    const leituras = servirPerfis(() => (apagado ? [] : [perfil]));
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json(vazio),
      ),
      http.get("*/v1/modelos-peca", () => HttpResponse.json(vazio)),
      http.post("*/v1/minutas", () => {
        apagado = true;
        const problema = { status: 404, title: "perfil nao encontrado" };
        return HttpResponse.json(problema, { status: 404 });
      }),
    );
    montar(<PedirMinuta contatoId={CONTATO} aoAbrir={() => {}} />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Seguir para o modelo" }),
    );
    fireEvent.change(screen.getByLabelText("Título"), {
      target: { value: "Contestação" },
    });
    await screen.findByRole("option", { name: "Contestação trabalhista" });
    fireEvent.change(screen.getByLabelText("Perfil"), {
      target: { value: PERFIL },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    fireEvent.click(
      screen.getByRole("button", { name: "Gerar sem documentos" }),
    );
    expect(
      await screen.findByText(/O perfil escolhido não existe mais/),
    ).toBeTruthy();
    await waitFor(() => expect(leituras.total).toBeGreaterThan(1));
    await waitFor(() =>
      expect(screen.getByLabelText("Perfil")).toHaveProperty("value", ""),
    );
  });
});
