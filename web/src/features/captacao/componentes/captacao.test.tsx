import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDeCaptacao } from "../mocks/handlers";
import { TelaDeFontes } from "./tela-de-fontes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeFontes admin={admin} />
    </QueryClientProvider>,
  );
}

const templates = http.get("*/v1/templates", () => HttpResponse.json({ itens: [] }));

describe("TelaDeFontes", () => {
  it("lista a fonte com situação e abre o detalhe com URL, formulário e curl", async () => {
    servidor.use(...criarHandlersDeCaptacao(), templates);
    montar(true);
    expect(await screen.findByText("Ativa")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /^Abrir/ }));
    expect(await screen.findByLabelText("URL da fonte")).toBeTruthy();
    const form = screen.getByLabelText("Formulário para o site") as HTMLTextAreaElement;
    expect(form.readOnly).toBe(true);
    expect(form.value).toContain("Aceito receber mensagens no WhatsApp");
    expect(
      (screen.getByLabelText("Exemplo para Zapier e n8n") as HTMLTextAreaElement).value,
    ).toContain("curl");
    expect(await screen.findByText("Nenhum lead recebido por esta fonte ainda")).toBeTruthy();
  });

  it("gera o segredo e avisa que não aparece de novo", async () => {
    servidor.use(...criarHandlersDeCaptacao(), templates);
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: /^Abrir/ }));
    fireEvent.click(await screen.findByRole("button", { name: "Gerar segredo" }));
    expect(await screen.findByText("Copie agora, não aparece de novo.")).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Trocar segredo" }));
    expect(screen.getByText(/integrações que usam o segredo atual vão parar/)).toBeTruthy();
  });

  it("pausa a fonte", async () => {
    servidor.use(...criarHandlersDeCaptacao(), templates);
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: /^Abrir/ }));
    fireEvent.click(await screen.findByRole("button", { name: "Pausar fonte" }));
    await waitFor(() => expect(screen.getByText("Pausada")).toBeTruthy());
  });

  it("quem não é admin não cria nem vê a URL; o histórico recusado mostra o motivo", async () => {
    servidor.use(
      http.get("*/v1/fontes-de-lead/:id/chegadas", () =>
        HttpResponse.json({
          itens: [
            {
              id: "a",
              recebidaEm: "2026-10-23T15:30:00Z",
              resultado: "recusado",
              motivo: "Assinatura inválida",
            },
          ],
        }),
      ),
      ...criarHandlersDeCaptacao(),
    );
    montar(false);
    expect(screen.queryByRole("button", { name: "Nova fonte" })).toBeNull();
    fireEvent.click(await screen.findByRole("button", { name: /^Abrir/ }));
    expect(await screen.findByText("Assinatura inválida")).toBeTruthy();
    expect(screen.getByText("23/10/2026 12:30")).toBeTruthy();
    expect(screen.queryByLabelText("URL da fonte")).toBeNull();
  });

  it("vazio e erro têm texto próprio", async () => {
    servidor.use(...criarHandlersDeCaptacao({ fontes: [] }));
    montar(true);
    expect(await screen.findByText("Nenhuma fonte de leads")).toBeTruthy();
    servidor.use(http.get("*/v1/fontes-de-lead", () => new HttpResponse(null, { status: 503 })));
    montar(true);
    expect((await screen.findAllByRole("alert"))[0]?.textContent).toContain("fontes de leads");
  });
});
