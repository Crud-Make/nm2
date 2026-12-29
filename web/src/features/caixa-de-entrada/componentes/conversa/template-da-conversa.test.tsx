import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { aprovadosDeExemplo } from "../../mocks/templates";
import { TemplateDaConversa } from "./template-da-conversa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONVERSA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const enviada = {
  id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c12",
  direcao: "enviada",
  autor: "humano",
  tipo: "texto",
  texto: "Exemplo",
  status: "enviada",
  enviadaEm: "2026-12-28T12:00:00Z",
};

async function enviar(responder: () => Response) {
  const chaves: unknown[] = [];
  servidor.use(
    http.get("*/v1/templates", () => HttpResponse.json({ itens: aprovadosDeExemplo })),
    http.post("*/v1/conversas/:id/mensagens/template", async ({ request }) => {
      const corpo: unknown = await request.json();
      if (typeof corpo === "object" && corpo !== null && "chaveIdempotencia" in corpo)
        chaves.push(corpo.chaveIdempotencia);
      return responder();
    }),
  );
  const aoFechar = vi.fn();
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <TemplateDaConversa conversaId={CONVERSA} autorNome="Pessoa Exemplo" aoFechar={aoFechar} />
    </QueryClientProvider>,
  );
  fireEvent.click(await screen.findByRole("button", { name: /retorno_do_processo/ }));
  fireEvent.change(screen.getByLabelText(/Valor de/), { target: { value: "Cliente Exemplo" } });
  fireEvent.click(screen.getByRole("button", { name: "Enviar template" }));
  return { aoFechar, chaves };
}

describe("template fora da caixa", () => {
  it("diz que foi enviado, sem fechar antes", async () => {
    const { aoFechar } = await enviar(() => HttpResponse.json(enviada, { status: 201 }));
    expect(await screen.findByText("Template enviado.")).toBeTruthy();
    expect(aoFechar).not.toHaveBeenCalled();
  });

  it("recusado diz o motivo e tenta de novo com a mesma chave", async () => {
    let recusar = true;
    const { chaves } = await enviar(() =>
      recusar
        ? HttpResponse.json({ status: 422, title: "Número sem WhatsApp" }, { status: 422 })
        : HttpResponse.json(enviada, { status: 201 }),
    );
    expect(await screen.findByText("Não enviado: Número sem WhatsApp")).toBeTruthy();
    recusar = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Template enviado.")).toBeTruthy();
    expect(chaves).toHaveLength(2);
    expect(chaves[0]).toBe(chaves[1]);
  });
});
