import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { LinkUtm } from "../api/links-utm";
import { mascararWhatsapp } from "../mascara";
import { PaginaDeTrack } from "./pagina-de-track";
import { TelaDeLinksUtm } from "./tela-de-links-utm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(no: ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

const link: LinkUtm = {
  id: "5b1c7c52-0000-4000-8000-000000000009",
  codigo: "abc123",
  url: "http://localhost/track?l=abc123",
  utmSource: "instagram",
  utmMedium: "social",
  utmCampaign: "black_friday",
  whatsapp: "+5511999999999",
  cliques: 42,
  criadoEm: "2026-11-03T12:00:00Z",
};

describe("TelaDeLinksUtm", () => {
  it("lista os links com cliques e mostra o vazio", async () => {
    servidor.use(http.get("*/v1/links-utm", () => HttpResponse.json({ itens: [link] })));
    montar(<TelaDeLinksUtm />);
    expect(await screen.findByText("42")).toBeTruthy();
    expect(screen.getByLabelText("Link de black_friday")).toBeTruthy();
  });

  it("gera o link e mostra a URL para copiar", async () => {
    let corpo: unknown;
    servidor.use(
      http.get("*/v1/links-utm", () => HttpResponse.json({ itens: [] })),
      http.post("*/v1/links-utm", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(link, { status: 201 });
      }),
    );
    montar(<TelaDeLinksUtm />);
    expect(await screen.findByText("Nenhum link gerado")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("UTM Source"), { target: { value: "instagram" } });
    fireEvent.change(screen.getByLabelText("UTM Medium"), { target: { value: "social" } });
    fireEvent.change(screen.getByLabelText("UTM Campaign"), { target: { value: "black_friday" } });
    fireEvent.change(screen.getByLabelText("Número do WhatsApp"), {
      target: { value: "11999999999" },
    });
    fireEvent.submit(screen.getByRole("form", { name: "Gerar link UTM" }));
    expect(await screen.findByLabelText("Link gerado")).toBeTruthy();
    expect(corpo).toEqual({
      utmSource: "instagram",
      utmMedium: "social",
      utmCampaign: "black_friday",
      whatsapp: "11999999999",
    });
  });

  it("mostra erro quando a lista falha", async () => {
    servidor.use(http.get("*/v1/links-utm", () => HttpResponse.json({}, { status: 500 })));
    montar(<TelaDeLinksUtm />);
    expect(await screen.findByText("Não foi possível ler os links.")).toBeTruthy();
  });
});

describe("PaginaDeTrack", () => {
  it("envia nome e WhatsApp com +55 e redireciona", async () => {
    const aoRedirecionar = vi.fn();
    servidor.use(
      http.get("*/v1/publico/track/abc123", () => HttpResponse.json({ nomeEscritorio: "Novaes" })),
      http.post("*/v1/publico/track/abc123", () =>
        HttpResponse.json({ redirect: "https://wa.me/5511999999999" }),
      ),
    );
    montar(<PaginaDeTrack codigo="abc123" aoRedirecionar={aoRedirecionar} />);
    fireEvent.change(await screen.findByLabelText("Nome"), { target: { value: "Ana" } });
    fireEvent.change(screen.getByLabelText("WhatsApp"), { target: { value: "11988887777" } });
    fireEvent.submit(screen.getByRole("form", { name: "Iniciar conversa" }));
    await waitFor(() => expect(aoRedirecionar).toHaveBeenCalledWith("https://wa.me/5511999999999"));
  });

  it("código inexistente mostra o erro sem formulário", async () => {
    servidor.use(http.get("*/v1/publico/track/x", () => HttpResponse.json({}, { status: 404 })));
    montar(<PaginaDeTrack codigo="x" aoRedirecionar={vi.fn()} />);
    expect(await screen.findByText("Este link não existe ou foi desativado.")).toBeTruthy();
  });

  it("máscara sempre começa em +55", () => {
    expect(mascararWhatsapp("5511988887777")).toBe("+55 (11) 98888-7777");
    expect(mascararWhatsapp("1133334444")).toBe("+55 (11) 3333-4444");
  });
});
