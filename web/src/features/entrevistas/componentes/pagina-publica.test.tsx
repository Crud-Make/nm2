import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { PaginaPublica } from "./pagina-publica";

const PUBLICO = { nome: "Maria Souza", vaga: "Estagiária", fotoEnviada: false };

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaPublica token="tokendeteste" />
    </QueryClientProvider>,
  );
}

describe("página pública da foto", () => {
  it("pede a foto do nome e da assinatura e confirma recebido", async () => {
    servidor.use(
      http.get("*/v1/publico/candidato/:token", () => HttpResponse.json(PUBLICO)),
      http.post("*/v1/publico/candidato/:token/foto", () =>
        HttpResponse.json({ ...PUBLICO, fotoEnviada: true }, { status: 202 }),
      ),
    );
    montar();
    expect(await screen.findByRole("heading", { name: "Cadastro de entrevista" })).toBeTruthy();
    expect(screen.getByText("Maria Souza · Estagiária")).toBeTruthy();
    const input = screen.getByLabelText("Foto com nome e assinatura");
    const foto = new File(["foto"], "assinatura.png", { type: "image/png" });
    fireEvent.change(input, { target: { files: [foto] } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar foto" }));
    expect(await screen.findByRole("heading", { name: "Recebido" })).toBeTruthy();
  });

  it("link vencido, usado ou inexistente dá a mesma frase", async () => {
    servidor.use(
      http.get("*/v1/publico/candidato/:token", () =>
        HttpResponse.json(
          { status: 404, title: "Não encontrado" },
          { status: 404, headers: { "content-type": "application/problem+json" } },
        ),
      ),
    );
    montar();
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(screen.getByText(/Este link não vale mais/)).toBeTruthy();
    expect(screen.queryByText("Não encontrado")).toBeNull();
  });

  it("foto já enviada mostra recebido e deixa substituir", async () => {
    servidor.use(
      http.get("*/v1/publico/candidato/:token", () =>
        HttpResponse.json({ ...PUBLICO, fotoEnviada: true }),
      ),
    );
    montar();
    expect(await screen.findByRole("heading", { name: "Recebido" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Enviar outra foto" }));
    expect(screen.getByRole("heading", { name: "Cadastro de entrevista" })).toBeTruthy();
  });
});
