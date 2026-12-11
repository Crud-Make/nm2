import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { RascunhoDoAgente } from "../../api/rascunho-do-agente";
import { RascunhoDaConversa } from "./rascunho-do-agente";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

const RASCUNHO: RascunhoDoAgente = {
  id: "11111111-1111-1111-1111-111111111111",
  conversaId: "c-maria",
  turnoId: "22222222-2222-2222-2222-222222222222",
  textoOriginal: "Olá, Maria! Recebemos seus documentos.",
  estado: "pendente",
  criadoEm: "2026-11-05T12:00:00Z",
};

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RascunhoDaConversa conversaId="c-maria" />
    </QueryClientProvider>,
  );
}

const URL = "*/v1/conversas/:id/rascunho-do-agente";

describe("RascunhoDaConversa", () => {
  it("sem rascunho (204) não mostra nada", async () => {
    servidor.use(http.get(URL, () => new HttpResponse(null, { status: 204 })));
    montar();
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull(), {
      timeout: 3000,
    });
    expect(screen.queryByLabelText("Rascunho do agente")).toBeNull();
  });

  it("mostra o texto editado quando houver", async () => {
    servidor.use(
      http.get(URL, () =>
        HttpResponse.json({ ...RASCUNHO, textoEditado: "Texto novo" }),
      ),
    );
    montar();
    expect(await screen.findByText("Texto novo")).toBeTruthy();
    expect(screen.getByText(/Rascunho do agente \(editado\)/)).toBeTruthy();
  });

  it("erro ao ler mostra aviso com tentar de novo", async () => {
    servidor.use(
      http.get(URL, () => HttpResponse.json({ status: 500 }, { status: 500 })),
    );
    montar();
    expect(
      await screen.findByRole("button", { name: "Tentar de novo" }),
    ).toBeTruthy();
  });
});

describe("decisões do rascunho", () => {
  it("Enviar chama a rota e o cartão some", async () => {
    let enviado = false;
    servidor.use(
      http.get(URL, () =>
        enviado
          ? new HttpResponse(null, { status: 204 })
          : HttpResponse.json(RASCUNHO),
      ),
      http.post(`${URL}/enviar`, () => {
        enviado = true;
        return HttpResponse.json({ ...RASCUNHO, estado: "enviada" });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Enviar" }));
    await waitFor(() =>
      expect(screen.queryByLabelText("Rascunho do agente")).toBeNull(),
    );
    expect(enviado).toBe(true);
  });

  it("Enviar com janela fechada (409) mostra o motivo", async () => {
    servidor.use(
      http.get(URL, () => HttpResponse.json(RASCUNHO)),
      http.post(`${URL}/enviar`, () =>
        HttpResponse.json(
          { status: 409, title: "janela de 24h fechada" },
          { status: 409 },
        ),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Enviar" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "janela de 24h fechada",
    );
  });

  it("Editar salva o texto novo pelo PATCH", async () => {
    let corpo: unknown;
    servidor.use(
      http.get(URL, () => HttpResponse.json(RASCUNHO)),
      http.patch(URL, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({
          ...RASCUNHO,
          textoEditado: "Maria, recebemos tudo.",
        });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Editar" }));
    fireEvent.change(screen.getByLabelText("Texto do rascunho"), {
      target: { value: "Maria, recebemos tudo." },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar texto" }));
    expect(await screen.findByText("Maria, recebemos tudo.")).toBeTruthy();
    expect(corpo).toEqual({ texto: "Maria, recebemos tudo." });
  });

  it("Descartar pede confirmação antes do DELETE", async () => {
    let descartado = false;
    servidor.use(
      http.get(URL, () =>
        descartado
          ? new HttpResponse(null, { status: 204 })
          : HttpResponse.json(RASCUNHO),
      ),
      http.delete(URL, () => {
        descartado = true;
        return HttpResponse.json({ ...RASCUNHO, estado: "descartada" });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Descartar" }));
    expect(descartado).toBe(false);
    fireEvent.click(screen.getByRole("button", { name: "Confirmar descarte" }));
    await waitFor(() =>
      expect(screen.queryByLabelText("Rascunho do agente")).toBeNull(),
    );
    expect(descartado).toBe(true);
  });
});
