import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaAgenda } from "../mocks/handlers";
import { ConfigDoAgendamento } from "./config-do-agendamento";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <ConfigDoAgendamento admin={admin} />
    </QueryClientProvider>,
  );
}

describe("ConfigDoAgendamento", () => {
  it("admin altera e salva", async () => {
    servidor.use(...criarHandlersDaAgenda());
    montar(true);
    const nome = await screen.findByLabelText("Nome do escritório");
    fireEvent.change(nome, { target: { value: "NM Advocacia" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar agendamento" }));
    expect(await screen.findByText("Salvo.")).toBeTruthy();
  });

  it("quem não é admin só lê", async () => {
    servidor.use(...criarHandlersDaAgenda());
    montar(false);
    const nome = await screen.findByLabelText("Nome do escritório");
    expect(nome.matches(":disabled")).toBe(true);
    expect(screen.queryByRole("button", { name: "Salvar agendamento" })).toBeNull();
  });

  it("403 ao salvar avisa que só o admin altera", async () => {
    servidor.use(...criarHandlersDaAgenda({ statusAoSalvar: 403 }));
    montar(true);
    await screen.findByLabelText("Nome do escritório");
    fireEvent.click(screen.getByRole("button", { name: "Salvar agendamento" }));
    expect(await screen.findByText(/Só o administrador pode alterar/)).toBeTruthy();
  });

  it("erro ao ler mostra tentar de novo", async () => {
    servidor.use(http.get("*/v1/agenda/config", () => new HttpResponse(null, { status: 500 })));
    montar(true);
    expect(await screen.findByText(/Não foi possível ler a configuração/)).toBeTruthy();
  });
});
