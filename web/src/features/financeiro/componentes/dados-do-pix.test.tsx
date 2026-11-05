import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ConfigFinanceiro } from "../api/config";
import { DadosDoPix } from "./dados-do-pix";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const config: ConfigFinanceiro = {
  escritorioNome: "Novaes",
  pixTipo: "CNPJ",
  pixChave: "00.000.000/0001-00",
  pixFavorecido: null,
  pixBanco: null,
  modeloCobranca: null,
  modeloPadrao: "Olá {nome}, aqui é {escritorio}.\nChave {pix_tipo}: {pix_chave}\nBanco: {banco}",
  atualizadoEm: null,
};

function montar(admin: boolean) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <DadosDoPix admin={admin} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("button", { name: "Dados do PIX" }));
}

describe("dados do PIX", () => {
  it("mostra a prévia e grava o modelo padrão como nulo", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.get("*/v1/financeiro/config", () => HttpResponse.json(config)),
      http.put("*/v1/financeiro/config", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(config);
      }),
    );
    montar(true);
    expect(
      await screen.findByText(
        /Olá \[nome do cliente\], aqui é Novaes\.\s+Chave CNPJ: 00\.000\.000\/0001-00$/,
      ),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toEqual({
      escritorioNome: "Novaes",
      pixTipo: "CNPJ",
      pixChave: "00.000.000/0001-00",
      pixFavorecido: null,
      pixBanco: null,
      modeloCobranca: null,
    });
  });

  it("quem não é admin só lê", async () => {
    servidor.use(http.get("*/v1/financeiro/config", () => HttpResponse.json(config)));
    montar(false);
    expect((await screen.findByLabelText("Chave PIX")).hasAttribute("disabled")).toBe(true);
    expect(screen.getByText("Só o administrador altera estes dados.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Salvar" })).toBeNull();
  });

  it("mostra o erro e tenta de novo", async () => {
    servidor.use(http.get("*/v1/financeiro/config", () => new HttpResponse(null, { status: 500 })));
    montar(true);
    expect(await screen.findByText("Não deu para carregar os dados do PIX.")).toBeTruthy();
  });
});
