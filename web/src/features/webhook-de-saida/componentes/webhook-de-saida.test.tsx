import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { EntregaWebhook } from "../api/destinos";
import { criarHandlersDeWebhookDeSaida } from "../mocks/handlers";
import { TelaDeDestinos } from "./tela-de-destinos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeDestinos />
    </QueryClientProvider>,
  );
}

const entrega = (n: number, extra: Partial<EntregaWebhook> = {}): EntregaWebhook => ({
  id: `e-${n}`,
  idEntrega: `i-${n}`,
  evento: "lead.recebido",
  criadaEm: "2026-10-23T15:30:00Z",
  status: "entregue",
  tentativas: 1,
  ultimoStatusHttp: 200,
  ...extra,
});

async function abrir() {
  fireEvent.click(await screen.findByRole("button", { name: /^Abrir/ }));
}

describe("TelaDeDestinos", () => {
  it("cria com só Lead novo marcado e mostra o segredo uma vez", async () => {
    servidor.use(...criarHandlersDeWebhookDeSaida({ destinos: [] }));
    montar();
    expect(await screen.findByText("Nenhum destino cadastrado")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Novo destino" }));
    expect((screen.getByLabelText("Lead novo") as HTMLInputElement).checked).toBe(true);
    expect((screen.getByLabelText("Mensagem recebida") as HTMLInputElement).checked).toBe(false);
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "ERP" } });
    fireEvent.change(screen.getByLabelText("URL"), { target: { value: "https://erp.exemplo/h" } });
    fireEvent.click(screen.getByRole("button", { name: "Cadastrar destino" }));
    expect(await screen.findByText("Copie agora, não aparece de novo.")).toBeTruthy();
    expect((screen.getByLabelText("Segredo") as HTMLInputElement).value).toBe(
      "exemplo-segredo-0000",
    );
    fireEvent.click(screen.getByRole("button", { name: "Já copiei" }));
    expect(screen.queryByLabelText("Segredo")).toBeNull();
    expect(await screen.findByText("ERP")).toBeTruthy();
  });

  it("mostra no campo o motivo do 422 da URL", async () => {
    servidor.use(...criarHandlersDeWebhookDeSaida({ destinos: [] }));
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Novo destino" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Interno" } });
    fireEvent.change(screen.getByLabelText("URL"), { target: { value: "https://recusada.x" } });
    fireEvent.click(screen.getByRole("button", { name: "Cadastrar destino" }));
    const erro = await screen.findByText(/URL recusada/);
    expect(erro.id).toBe("destino-url-erro");
  });

  it("testa, pausa e mostra o motivo da pausa", async () => {
    servidor.use(...criarHandlersDeWebhookDeSaida());
    montar();
    await abrir();
    fireEvent.click(screen.getByRole("button", { name: "Testar destino" }));
    expect(await screen.findByText(/HTTP 200, 184 ms/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Pausar destino" }));
    expect(await screen.findByRole("button", { name: "Reativar destino" })).toBeTruthy();
    expect(screen.getByText("Pausado")).toBeTruthy();
  });

  it("troca o segredo só depois de confirmar e apaga com confirmação", async () => {
    servidor.use(...criarHandlersDeWebhookDeSaida());
    montar();
    await abrir();
    expect(screen.getByText("Definido.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Trocar segredo" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar troca" }));
    expect(await screen.findByDisplayValue("exemplo-segredo-novo-0000")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apagar destino" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar e apagar" }));
    expect(await screen.findByText("Nenhum destino cadastrado")).toBeTruthy();
  });
});

describe("Entregas do destino", () => {
  it("pagina o histórico e reenvia uma entrega", async () => {
    const entregas = Array.from({ length: 25 }, (_, n) =>
      entrega(
        n,
        n === 0 ? { status: "falhou", ultimoStatusHttp: 500, ultimoErro: "Erro 500" } : {},
      ),
    );
    let reenviada = "";
    servidor.use(
      http.post("*/v1/entregas-webhook/:id/reenviar", ({ params }) => {
        reenviada = String(params.id);
        return HttpResponse.json({ ...entregas[0], status: "pendente" }, { status: 202 });
      }),
      ...criarHandlersDeWebhookDeSaida({ entregas }),
    );
    montar();
    await abrir();
    expect(await screen.findByText("Erro 500")).toBeTruthy();
    expect(screen.getAllByRole("button", { name: /^Reenviar/ })).toHaveLength(20);
    fireEvent.click(screen.getByRole("button", { name: "Ver entregas anteriores" }));
    await waitFor(() =>
      expect(screen.getAllByRole("button", { name: /^Reenviar/ })).toHaveLength(25),
    );
    fireEvent.click(screen.getAllByRole("button", { name: /^Reenviar/ })[0]!);
    await waitFor(() => expect(reenviada).toBe("e-0"));
  });

  it("erro da lista tem texto próprio", async () => {
    servidor.use(http.get("*/v1/destinos-webhook", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("ler os destinos");
  });
});
