import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDoAgente } from "../mocks/handlers";
import { TelaDoAgente } from "./tela-do-agente";

const servidor = setupServer(
  http.get("*/v1/conhecimento/fontes", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/agentes/:papel/fontes-conhecimento", () => HttpResponse.json({ fonteIds: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoAgente admin={admin} busca={{}} aoMudar={() => {}} />
    </QueryClientProvider>,
  );
}

describe("Modo assistido", () => {
  it("admin liga pelo PUT e a tela mostra o estado novo", async () => {
    let corpo: unknown;
    servidor.use(
      http.put("*/v1/agentes/:papel/modo-assistido", async ({ request }) => {
        corpo = await request.json();
        return undefined;
      }),
      ...criarHandlersDoAgente(),
    );
    montar(true);
    const chave = await screen.findByRole("switch", { name: "Modo assistido" });
    expect(chave.getAttribute("aria-checked")).toBe("false");
    fireEvent.click(chave);
    expect(
      await screen.findByText("As respostas esperam a equipe enviar na conversa."),
    ).toBeTruthy();
    expect(chave.getAttribute("aria-checked")).toBe("true");
    expect(corpo).toEqual({ modoAssistido: true });
  });

  it("falha ao salvar volta ao estado do servidor e avisa", async () => {
    servidor.use(
      http.put("*/v1/agentes/:papel/modo-assistido", () =>
        HttpResponse.json({ status: 500 }, { status: 500 }),
      ),
      ...criarHandlersDoAgente(),
    );
    montar(true);
    const chave = await screen.findByRole("switch", { name: "Modo assistido" });
    fireEvent.click(chave);
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(chave.getAttribute("aria-checked")).toBe("false");
  });

  it("quem não é admin só vê o estado", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar(false);
    expect(await screen.findByText("Modo assistido")).toBeTruthy();
    expect(screen.queryByRole("switch", { name: "Modo assistido" })).toBeNull();
  });
});
