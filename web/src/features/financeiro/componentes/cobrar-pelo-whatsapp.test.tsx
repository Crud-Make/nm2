import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { CobrarPeloWhatsApp } from "./cobrar-pelo-whatsapp";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-0000-0000-000000000001";
const ROTA = `*/v1/parcelas/${ID}/cobranca`;
const COBRAR = `*/v1/parcelas/${ID}/cobrar`;

function previa(extra: { pixCadastrado?: boolean; contatoBloqueado?: boolean } = {}) {
  servidor.use(
    http.get(ROTA, () =>
      HttpResponse.json({
        texto: "Olá, Maria! A parcela 2 de 5 vence hoje.",
        pixCadastrado: true,
        contatoBloqueado: false,
        ...extra,
      }),
    ),
  );
}

function montar(aoFechar = vi.fn()) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <CobrarPeloWhatsApp parcelaId={ID} nome="Maria Souza" aoFechar={aoFechar} />
    </QueryClientProvider>,
  );
  return aoFechar;
}

describe("CobrarPeloWhatsApp", () => {
  it("mostra o texto pronto, editável, e envia o que a pessoa escreveu", async () => {
    previa();
    let corpo: unknown;
    servidor.use(
      http.post(COBRAR, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ cobradoEm: "2026-11-04T12:00:00Z" });
      }),
    );
    montar();
    expect(screen.getByRole("status")).toBeTruthy();
    const caixa = await screen.findByRole("textbox");
    expect((caixa as HTMLTextAreaElement).value).toBe("Olá, Maria! A parcela 2 de 5 vence hoje.");
    fireEvent.change(caixa, { target: { value: "Oi, Maria! Segue a parcela." } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar pelo WhatsApp" }));
    expect(await screen.findByText(/Cobrança enviada para Maria Souza/)).toBeTruthy();
    expect(corpo).toMatchObject({ texto: "Oi, Maria! Segue a parcela." });
  });

  it("volta ao texto pronto depois de editar", async () => {
    previa();
    montar();
    const caixa = await screen.findByRole("textbox");
    fireEvent.change(caixa, { target: { value: "outro" } });
    fireEvent.click(screen.getByRole("button", { name: "Voltar ao texto pronto" }));
    expect((caixa as HTMLTextAreaElement).value).toBe("Olá, Maria! A parcela 2 de 5 vence hoje.");
  });

  it("contato com opt-out não deixa enviar e avisa", async () => {
    previa({ contatoBloqueado: true });
    montar();
    expect(await screen.findByText(/pediu para não receber mensagens/)).toBeTruthy();
    const enviar = screen.getByRole("button", { name: "Enviar pelo WhatsApp" });
    expect((enviar as HTMLButtonElement).disabled).toBe(true);
  });

  it("avisa quando o PIX não foi cadastrado", async () => {
    previa({ pixCadastrado: false });
    montar();
    expect(await screen.findByText(/PIX do escritório ainda não foi cadastrado/)).toBeTruthy();
  });
});

describe("CobrarPeloWhatsApp com falha", () => {
  it("mostra o motivo do 422 vindo do servidor", async () => {
    previa();
    servidor.use(
      http.post(COBRAR, () =>
        HttpResponse.json(
          {
            title: "O modelo de lembrete de pagamento ainda não foi aprovado pela Meta.",
            status: 422,
          },
          { status: 422, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    montar();
    await screen.findByRole("textbox");
    fireEvent.click(screen.getByRole("button", { name: "Enviar pelo WhatsApp" }));
    expect(await screen.findByText(/ainda não foi aprovado pela Meta/)).toBeTruthy();
  });

  it("502 da Meta mostra a mensagem padrão", async () => {
    previa();
    servidor.use(
      http.post(COBRAR, () => HttpResponse.json({ title: "upstream" }, { status: 502 })),
    );
    montar();
    await screen.findByRole("textbox");
    fireEvent.click(screen.getByRole("button", { name: "Enviar pelo WhatsApp" }));
    expect(
      await screen.findByText("Não foi possível enviar pelo WhatsApp. Tente de novo."),
    ).toBeTruthy();
  });

  it("reenvio depois de 502 repete a chave; depois de 422 ou texto novo, troca", async () => {
    previa();
    const chaves: string[] = [];
    const status = [502, 422, 502];
    servidor.use(
      http.post(COBRAR, async ({ request }) => {
        const corpo = (await request.json()) as { chaveIdempotencia: string };
        chaves.push(corpo.chaveIdempotencia);
        return HttpResponse.json({ title: "falha" }, { status: status[chaves.length - 1] ?? 502 });
      }),
    );
    montar();
    const caixa = await screen.findByRole("textbox");
    const botao = screen.getByRole("button", { name: "Enviar pelo WhatsApp" });
    const enviar = async (n: number) => {
      fireEvent.click(botao);
      await vi.waitFor(() => expect(chaves).toHaveLength(n));
      await vi.waitFor(() => expect(screen.getByRole("alert")).toBeTruthy());
    };
    await enviar(1);
    await enviar(2);
    expect(chaves[1]).toBe(chaves[0]);
    await enviar(3);
    expect(chaves[2]).not.toBe(chaves[1]);
    fireEvent.change(caixa, { target: { value: "Outro texto" } });
    await enviar(4);
    expect(chaves[3]).not.toBe(chaves[2]);
  });

  it("erro ao montar mostra tentar de novo", async () => {
    servidor.use(http.get(ROTA, () => HttpResponse.json({}, { status: 500 })));
    montar();
    expect(await screen.findByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });

  it("cancelar fecha sem enviar", async () => {
    previa();
    const aoFechar = montar();
    await screen.findByRole("textbox");
    fireEvent.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(aoFechar).toHaveBeenCalled();
  });
});
