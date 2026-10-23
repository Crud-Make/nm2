import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDeTemplates } from "../mocks/handlers";
import { TelaDeTemplates } from "./tela-de-templates";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeTemplates admin={admin} />
    </QueryClientProvider>,
  );
}

describe("TelaDeTemplates", () => {
  it("lista com situação e motivo da recusa", async () => {
    servidor.use(...criarHandlersDeTemplates());
    montar(false);
    expect(await screen.findAllByText("retorno_do_processo")).toHaveLength(2);
    expect(screen.getByText("Texto promocional em categoria de utilidade")).toBeTruthy();
    expect(screen.getByText("Recusado")).toBeTruthy();
  });

  it("quem não é admin não vê Novo template nem Apagar", async () => {
    servidor.use(...criarHandlersDeTemplates());
    montar(false);
    await screen.findAllByText("retorno_do_processo");
    expect(screen.queryByRole("button", { name: "Novo template" })).toBeNull();
    expect(screen.queryByRole("button", { name: /^Apagar/ })).toBeNull();
  });

  it("vazio e erro têm texto próprio", async () => {
    servidor.use(...criarHandlersDeTemplates({ templates: [] }));
    montar(true);
    expect(await screen.findByText("Nenhum template nesta conta")).toBeTruthy();
    servidor.use(http.get("*/v1/templates", () => new HttpResponse(null, { status: 503 })));
    montar(true);
    expect((await screen.findAllByRole("alert"))[0]?.textContent).toContain("templates da Meta");
  });

  it("cria pedindo um exemplo por variável", async () => {
    servidor.use(...criarHandlersDeTemplates({ templates: [] }));
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Novo template" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "aviso_novo" } });
    fireEvent.change(screen.getByLabelText("Texto"), { target: { value: "Oi {{1}}, tudo bem?" } });
    const enviar = screen.getByRole("button", { name: "Enviar para análise" }) as HTMLButtonElement;
    expect(enviar.disabled).toBe(true);
    fireEvent.change(screen.getByLabelText("Exemplo para {{1}}"), { target: { value: "Maria" } });
    expect(enviar.disabled).toBe(false);
    fireEvent.click(enviar);
    expect(await screen.findByText("Em análise")).toBeTruthy();
  });

  it("apagar confirma e avisa que é só aquele idioma", async () => {
    servidor.use(...criarHandlersDeTemplates());
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Apagar retorno_do_processo pt" }));
    expect(screen.getByText(/Apagar só o idioma pt de retorno_do_processo/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apagar pt" }));
    await waitFor(() => expect(screen.getAllByText("retorno_do_processo")).toHaveLength(1));
  });
});
