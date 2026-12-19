import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { Minuta } from "../api/minutas";
import { MinutasDoCliente } from "./minutas-do-cliente";
import { TelaDoMinutoNM } from "./tela-do-minutonm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: crypto.randomUUID(),
    contatoId: CONTATO,
    contatoNome: "Cliente de exemplo",
    titulo: "Petição de exemplo",
    instrucao: "",
    documentoIds: [],
    estado: "pronta",
    versaoAtual: 1,
    custoCentavos: 1234.5,
    criadaEm: "2026-10-25T13:05:00Z",
    atualizadaEm: "2026-10-25T13:06:00Z",
    ...parcial,
  };
}

const vazio = { itens: [] };
const semModelos = http.get("*/v1/modelos-peca", () =>
  HttpResponse.json(vazio),
);
// a tela do escritório também lê o estilo e as orientações
const daTela = [
  semModelos,
  http.get("*/v1/estilo", () =>
    HttpResponse.json({ ativo: false, minimo: 3, pecas: [] }),
  ),
  http.get("*/v1/habilidades", () => HttpResponse.json(vazio)),
];
const semTimbrado = http.get("*/v1/timbrado", () =>
  HttpResponse.json({ status: 404, title: "sem timbrado" }, { status: 404 }),
);

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

describe("TelaDoMinutoNM", () => {
  it("lista com cliente, data, custo e o aviso de terceiros; abrir leva ao editor", async () => {
    const pronta = minuta({});
    servidor.use(
      http.get("*/v1/minutas", () => HttpResponse.json({ itens: [pronta] })),
      ...daTela,
    );
    const aoAbrir = vi.fn();
    montar(<TelaDoMinutoNM admin={false} gestor={false} aoAbrir={aoAbrir} />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Abrir minuta" }),
    );
    expect(aoAbrir).toHaveBeenCalledWith(pronta.id);
    expect(screen.getByText("Cliente de exemplo")).toBeTruthy();
    expect(screen.getByText("25/10/2026 10:05")).toBeTruthy();
    expect(screen.getByText(/12,35/)).toBeTruthy();
    expect(screen.getByText(/Confira nomes de terceiros/)).toBeTruthy();
    expect(screen.queryByText("Timbrado")).toBeNull();
  });

  it("falhou mostra o motivo e Tentar de novo chama a rota", async () => {
    const falhou = minuta({
      estado: "falhou",
      motivoFalha: "Provedor fora do ar",
    });
    let pedidos = 0;
    servidor.use(
      http.get("*/v1/minutas", () => HttpResponse.json({ itens: [falhou] })),
      http.post("*/v1/minutas/:id/tentar-de-novo", () => {
        pedidos += 1;
        return HttpResponse.json(
          { ...falhou, estado: "gerando" },
          { status: 202 },
        );
      }),
      ...daTela,
    );
    montar(<TelaDoMinutoNM admin={false} gestor={false} aoAbrir={() => {}} />);
    expect(await screen.findByText("Provedor fora do ar")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    await waitFor(() => expect(pedidos).toBe(1));
  });

  it("gerando relê sozinho até ficar pronta", async () => {
    let leituras = 0;
    const id = crypto.randomUUID();
    servidor.use(
      http.get("*/v1/minutas", () => {
        leituras += 1;
        return HttpResponse.json({
          itens: [
            minuta({ id, estado: leituras === 1 ? "gerando" : "pronta" }),
          ],
        });
      }),
      ...daTela,
    );
    montar(<TelaDoMinutoNM admin={false} gestor={false} aoAbrir={() => {}} />);
    expect(await screen.findByText("Gerando")).toBeTruthy();
    expect(
      await screen.findByRole(
        "button",
        { name: "Abrir minuta" },
        { timeout: 6000 },
      ),
    ).toBeTruthy();
  }, 8000);

  it("vazio e admin vê o timbrado", async () => {
    servidor.use(
      http.get("*/v1/minutas", () => HttpResponse.json(vazio)),
      ...daTela,
      semTimbrado,
    );
    montar(<TelaDoMinutoNM admin gestor aoAbrir={() => {}} />);
    expect(await screen.findByText("Nenhuma minuta ainda")).toBeTruthy();
    expect(
      await screen.findByText("O escritório ainda não tem timbrado."),
    ).toBeTruthy();
    expect(screen.getByText("Nenhum modelo enviado")).toBeTruthy();
  });

  it("erro da lista diz o que houve", async () => {
    servidor.use(
      http.get("*/v1/minutas", () => HttpResponse.json({}, { status: 500 })),
      ...daTela,
    );
    montar(<TelaDoMinutoNM admin={false} gestor={false} aoAbrir={() => {}} />);
    expect(
      await screen.findByText("Não foi possível ler as minutas."),
    ).toBeTruthy();
  });
});

describe("MinutasDoCliente", () => {
  const documentos = {
    itens: [
      {
        id: crypto.randomUUID(),
        tipo: "processo",
        nomeArquivo: "inicial.pdf",
        mime: "application/pdf",
        tamanho: 2048,
        estado: "pronto",
        criadoEm: "2026-10-25T13:00:00Z",
      },
      {
        id: crypto.randomUUID(),
        tipo: "processo",
        nomeArquivo: "scan.pdf",
        mime: "application/pdf",
        tamanho: 4096,
        estado: "ilegivel",
        motivo: "PDF protegido por senha",
        criadoEm: "2026-10-25T13:00:00Z",
      },
    ],
  };

  it("documento ilegível mostra o motivo e o pedido leva chave e documentos marcados", async () => {
    let corpo: Record<string, unknown> = {};
    servidor.use(
      http.get("*/v1/minutas", () => HttpResponse.json(vazio)),
      semModelos,
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json(documentos),
      ),
      http.get("*/v1/minutas/:id", () =>
        HttpResponse.json(minuta({ estado: "gerando" })),
      ),
      http.post("*/v1/minutas", async ({ request }) => {
        const recebido = await request.json();
        if (typeof recebido === "object" && recebido !== null)
          corpo = { ...recebido };
        return HttpResponse.json(minuta({ estado: "gerando" }), {
          status: 202,
        });
      }),
    );
    montar(<MinutasDoCliente contatoId={CONTATO} aoAbrir={() => {}} />);
    expect(await screen.findByText("PDF protegido por senha")).toBeTruthy();
    fireEvent.click(
      await screen.findByRole("checkbox", { name: "inicial.pdf" }),
    );
    expect(screen.getByRole("checkbox", { name: /scan\.pdf/ })).toHaveProperty(
      "disabled",
      true,
    );
    fireEvent.click(
      screen.getByRole("button", { name: "Seguir para o modelo" }),
    );
    fireEvent.change(screen.getByLabelText("Título"), {
      target: { value: "Contestação" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    await waitFor(() => expect(corpo.titulo).toBe("Contestação"));
    expect(corpo.contatoId).toBe(CONTATO);
    expect(corpo.documentoIds).toEqual([documentos.itens[0]?.id]);
    expect(corpo.chaveIdempotencia).toMatch(/^[0-9a-f-]{36}$/);
  });
});
