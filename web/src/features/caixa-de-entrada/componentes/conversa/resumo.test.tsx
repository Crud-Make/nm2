import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { handlersDeResumo } from "../../mocks/resumo";
import { ResumoDaConversa } from "./resumo-da-conversa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(conversaId: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <ResumoDaConversa conversaId={conversaId} />
    </QueryClientProvider>,
  );
}

const bloco = () => screen.getByRole("region", { name: "Resumo da conversa" });

describe("ResumoDaConversa", () => {
  it("mostra o resumo numa linha e abre com os compromissos", async () => {
    servidor.use(...handlersDeResumo({}));
    montar("c-joao");
    expect(
      await screen.findByText(/Inquilino com três aluguéis atrasados/),
    ).toBeTruthy();
    expect(screen.getByText("2 compromissos")).toBeTruthy();
    const abrir = screen.getByRole("button", { name: "Ver resumo" });
    expect(abrir.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(abrir);
    const lista = within(bloco()).getByRole("list");
    expect(
      within(lista)
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual([
      "Enviar o contrato de locação hoje",
      "Mandar os comprovantes de cobrança",
    ]);
    expect(screen.getByText(/^Atualizado:/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Recolher" }));
    expect(within(bloco()).queryByRole("list")).toBeNull();
  });

  it("sem resumo ainda: diz quando ele aparece", async () => {
    servidor.use(...handlersDeResumo({}));
    montar("c-beatriz");
    expect(
      await screen.findByText(
        "O resumo aparece depois da primeira resposta automática.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("carregando e erro com tentar de novo", async () => {
    let falhar = true;
    servidor.use(
      http.get("*/v1/conversas/:id/resumo", async () => {
        await delay(10);
        return falhar
          ? new HttpResponse(null, { status: 503 })
          : HttpResponse.json({
              resumo: "Pediu cópia do processo.",
              compromissos: [],
            });
      }),
    );
    montar("c-maria");
    expect(screen.getByRole("status", { name: "Lendo o resumo" })).toBeTruthy();
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível ler o resumo.",
    );
    falhar = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText(/Pediu cópia do processo/)).toBeTruthy();
    expect(screen.queryByText(/compromisso/)).toBeNull();
  });
});
