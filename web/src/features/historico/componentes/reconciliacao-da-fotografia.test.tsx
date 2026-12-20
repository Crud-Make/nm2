import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Reconciliacao } from "../api/tipos";
import { ReconciliacaoDaFotografia } from "./reconciliacao-da-fotografia";

// onUnhandledRequest: "error" também prova que a tela não faz POST, PUT nem DELETE
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const resposta: Reconciliacao = {
  resumo: { em_todos: 1, so_historico: 1, metadado_divergente: 1 },
  assinatura: "assinatura-de-exemplo",
  itens: [
    { idExterno: "exemplo1", categoria: "so_historico", causa: "sem causa registrada" },
    {
      idExterno: "exemplo2",
      categoria: "metadado_divergente",
      causa: "status sem par na importação",
      divergencias: [{ campo: "status", historico: "aberta", atual: null }],
    },
  ],
};

describe("ReconciliacaoDaFotografia", () => {
  it("mostra causas e divergências e não tem ação que altere dados", async () => {
    servidor.use(
      http.get("*/v1/historico/fotografias/:id/reconciliacao", () => HttpResponse.json(resposta)),
    );
    render(
      <QueryClientProvider client={new QueryClient()}>
        <ReconciliacaoDaFotografia id="00000000-0000-4000-8000-000000000001" />
      </QueryClientProvider>,
    );
    expect(await screen.findByText("sem causa registrada")).toBeTruthy();
    expect(screen.getByText("status sem par na importação")).toBeTruthy();
    const divergencias = screen.getByRole("table", { name: "Divergências de exemplo2" });
    expect(divergencias.textContent).toContain("statusabertanulo");
    const rotulos = screen.getAllByRole("button").map((b) => b.textContent ?? "");
    for (const r of rotulos) expect(r).not.toMatch(/corrig|alter|gravar|apagar|importar|sincron/i);
    expect(screen.queryByRole("button", { name: /Próxima página/ })).toBeNull();
  });
});
