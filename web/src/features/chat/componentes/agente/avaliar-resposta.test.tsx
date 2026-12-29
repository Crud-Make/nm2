import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { AvaliarResposta } from "./avaliar-resposta";

const ID = "0193a5c0-0000-7000-8000-000000000060";
let papel = "admin";
let corpo: unknown;
let destino: string | undefined;

const servidor = setupServer(
  http.get("*/v1/eu", () => HttpResponse.json({ papel })),
  http.put("*/v1/caco/mensagens/:id/avaliacao", async ({ request }) => {
    corpo = await request.json();
    return HttpResponse.json({ mensagemId: ID, nota: -1, destino });
  }),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "bypass" }));
afterEach(() => cleanup());
afterAll(() => servidor.close());

function montar() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <AvaliarResposta id={ID} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByLabelText("Resposta errada"));
}

describe("AvaliarResposta", () => {
  it("admin vê que vale para o escritório e envia a resposta certa", async () => {
    papel = "admin";
    montar();
    await screen.findByText(/^Vale para todo o escritório e entra em Correções do Caco\./);
    fireEvent.change(screen.getByLabelText("O que errou?"), { target: { value: "prazo" } });
    fireEvent.change(screen.getByLabelText("Qual é a resposta certa?"), {
      target: { value: " São 15 dias úteis. " },
    });
    fireEvent.click(screen.getByText("Enviar"));
    await waitFor(() =>
      expect(corpo).toEqual({ nota: -1, motivo: "prazo", respostaCerta: "São 15 dias úteis." }),
    );
  });

  it("quem não é admin vê que vale só para si", async () => {
    papel = "membro";
    montar();
    await screen.findByText(/^Vale para você; se servir a todos, a direção decide\./);
  });

  it.each([
    ["escritorio", "Vale para todo o escritório"],
    ["proposta", "Foi para a direção decidir; até lá vale para você"],
    ["cliente", "Ficou na memória do cliente"],
    ["pessoa", "Ficou só na sua memória"],
    [undefined, "Obrigado"],
  ])("depois de enviar diz para onde a correção foi: %s", async (para, recado) => {
    destino = para;
    montar();
    fireEvent.change(screen.getByLabelText("Qual é a resposta certa?"), { target: { value: "15 dias" } });
    fireEvent.click(screen.getByText("Enviar"));
    expect((await screen.findByRole("status")).textContent).toBe(recado);
  });
});
