import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDoUso } from "../mocks/uso";
import { UsoDoMes } from "./uso-do-mes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const { container } = render(
    <QueryClientProvider client={queryClient}>
      <UsoDoMes />
    </QueryClientProvider>,
  );
  return container;
}

const mes = "2026-10-01";

describe("UsoDoMes", () => {
  it("mostra o uso em % com a barra, sem dinheiro", async () => {
    servidor.use(...criarHandlersDoUso({ uso: { mes, percentual: 63.4, bloqueado: false } }));
    const container = montar();
    expect(await screen.findByText("Uso do atendimento automático neste mês:")).toBeTruthy();
    expect(screen.getByText("63%")).toBeTruthy();
    expect(screen.getByRole("meter").getAttribute("aria-valuenow")).toBe("63.4");
    expect(container.textContent).not.toMatch(/R\$|US\$|\bIA\b/);
  });

  it("acima de 100 pelo turno em curso: o número é o do servidor, a barra para em 100", async () => {
    servidor.use(...criarHandlersDoUso({ uso: { mes, percentual: 104, bloqueado: false } }));
    montar();
    expect(await screen.findByText("104%")).toBeTruthy();
    expect(screen.getByRole("meter").getAttribute("aria-valuenow")).toBe("100");
  });

  it("bloqueado: diz que o limite acabou e que a equipe assume", async () => {
    servidor.use(...criarHandlersDoUso({ uso: { mes, percentual: 100, bloqueado: true } }));
    montar();
    expect(
      await screen.findByText("O limite deste mês acabou: as conversas novas passam à equipe"),
    ).toBeTruthy();
    expect(screen.queryByRole("meter")).toBeNull();
  });

  it("sem teto (0): não mostra nada", async () => {
    servidor.use(...criarHandlersDoUso());
    const container = montar();
    expect(screen.getByRole("status")).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
    expect(container.innerHTML).toBe("");
  });

  it("falha ao ler: uma linha discreta com Tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/agentes/uso-do-mes", () => new HttpResponse(null, { status: 503 }), {
        once: true,
      }),
      ...criarHandlersDoUso({ uso: { mes, percentual: 80, bloqueado: false } }),
    );
    montar();
    expect(await screen.findByText("Não foi possível ler o uso deste mês.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("80%")).toBeTruthy();
  });
});
