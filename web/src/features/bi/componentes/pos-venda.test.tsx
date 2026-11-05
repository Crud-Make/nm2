import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { PainelPosVenda } from "../api/pos-venda";
import { mensagemSugerida, primeiroNome } from "../pos-venda";
import { TelaDeBI } from "./tela-de-bi";

const CLIENTE = "0192f0a0-0000-7000-8000-000000000001";
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function painel(parcial: Partial<PainelPosVenda> = {}): PainelPosVenda {
  return {
    janela: 30,
    aniversarios: [
      {
        clienteId: CLIENTE,
        nome: "LUCIANA SANTANA",
        contatoId: null,
        data: "2026-11-10",
        dias: 6,
        idade: 61,
        ocasiao: "aniversario:2026",
      },
    ],
    semNascimento: [],
    jaFalamos: [],
    contatos30Dias: 2,
    clientesNaBase: 40,
    ...parcial,
  };
}

type Resposta = PainelPosVenda | "erro" | "espera";

function montar(resposta: Resposta, janelas: string[] = []) {
  servidor.use(
    http.get("*/v1/bi/semanas", () => HttpResponse.json([])),
    http.get("*/v1/bi/semana", () => new Promise<never>(() => {})),
    http.get("*/v1/bi/pos-venda", ({ request }) => {
      janelas.push(new URL(request.url).searchParams.get("janela") ?? "");
      if (resposta === "espera") return new Promise<never>(() => {});
      if (resposta === "erro") return HttpResponse.json({ title: "x" }, { status: 500 });
      return HttpResponse.json(resposta);
    }),
  );
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <TelaDeBI aoAbrirConversa={vi.fn()} aoAbrirCaixa={vi.fn()} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("tab", { name: "Pós-venda" }));
}

describe("aba Pós-venda", () => {
  it("mostra o esqueleto enquanto carrega", () => {
    montar("espera");
    expect(screen.getByRole("status", { name: "Carregando a pós-venda" })).toBeTruthy();
  });

  it("mostra o erro com como tentar de novo", async () => {
    montar("erro");
    expect(await screen.findByText("Não foi possível carregar a pós-venda.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });

  it("explica o vazio quando ninguém está na base", async () => {
    montar(painel({ clientesNaBase: 0, aniversarios: [] }));
    expect(await screen.findByText("Ainda não há ninguém na pós-venda.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Abrir a Controladoria" })).toBeTruthy();
  });

  it("lista o aniversário, a mensagem sugerida e o link da pasta", async () => {
    montar(painel());
    fireEvent.click(await screen.findByRole("button", { name: /LUCIANA SANTANA/ }));
    expect(screen.getByText("Faz 61 anos · 10/11/2026")).toBeTruthy();
    expect(screen.getByText(/Oi, Luciana! Aqui é do escritório/)).toBeTruthy();
    const pasta = screen.getByRole("link", { name: "Abrir a pasta" });
    expect(pasta.getAttribute("href")).toBe(`/controladoria/${CLIENTE}`);
    expect(screen.getAllByText("Ainda não disponível.")).toHaveLength(2);
  });

  it("troca a janela e pede de novo ao servidor", async () => {
    const janelas: string[] = [];
    montar(painel(), janelas);
    await screen.findByRole("button", { name: /LUCIANA/ });
    fireEvent.change(screen.getByRole("combobox", { name: "Janela" }), { target: { value: "90" } });
    await waitFor(() => expect(janelas).toContain("90"));
    expect(janelas[0]).toBe("30");
  });
});

describe("aba Pós-venda, ações", () => {
  it("registra o contato com motivo, ocasião e canal", async () => {
    let corpo: unknown;
    montar(painel());
    servidor.use(
      http.post("*/v1/bi/pos-venda/contatos", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(
          { id: CLIENTE, registradoEm: "2026-11-04T12:00:00Z" },
          { status: 201 },
        );
      }),
    );
    fireEvent.click(await screen.findByRole("button", { name: /LUCIANA/ }));
    fireEvent.click(screen.getByRole("button", { name: "Registrar contato" }));
    fireEvent.change(screen.getByLabelText("Como falou"), { target: { value: "ligacao" } });
    fireEvent.click(screen.getByRole("button", { name: "Registrar" }));
    await waitFor(() =>
      expect(corpo).toEqual({
        clienteId: CLIENTE,
        motivo: "aniversario",
        ocasiao: "aniversario:2026",
        canal: "ligacao",
        observacao: null,
      }),
    );
  });

  it("o 409 diz que alguém já registrou", async () => {
    montar(painel());
    servidor.use(
      http.post("*/v1/bi/pos-venda/contatos", () =>
        HttpResponse.json({ title: "já registrado" }, { status: 409 }),
      ),
    );
    fireEvent.click(await screen.findByRole("button", { name: /LUCIANA/ }));
    fireEvent.click(screen.getByRole("button", { name: "Registrar contato" }));
    fireEvent.click(screen.getByRole("button", { name: "Registrar" }));
    expect(await screen.findByText("Alguém do escritório já registrou este contato.")).toBeTruthy();
  });

  it("salva a data de nascimento pelo PATCH da pasta", async () => {
    let corpo: unknown;
    montar(painel({ semNascimento: [{ clienteId: CLIENTE, nome: "José Lima" }] }));
    servidor.use(
      http.patch("*/v1/clientes/:id", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({});
      }),
    );
    const campo = await screen.findByLabelText("Data de nascimento de José Lima");
    fireEvent.change(campo, { target: { value: "1960-02-29" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    await waitFor(() => expect(corpo).toEqual({ nascimento: "1960-02-29" }));
  });

  it("mostra quem já falou e o vazio de Já falamos", async () => {
    montar(
      painel({
        jaFalamos: [
          {
            clienteId: CLIENTE,
            nome: "Ana Paula",
            motivo: "aniversario",
            ocasiao: "aniversario:2026",
            canal: "whatsapp",
            observacao: "Agradeceu.",
            registradoPor: "Carla",
            registradoEm: "2026-11-03T15:00:00Z",
          },
        ],
      }),
    );
    expect(await screen.findByText("Aniversário · WhatsApp · Carla")).toBeTruthy();
    expect(screen.getByText("Agradeceu.")).toBeTruthy();
  });
});

describe("mensagem sugerida", () => {
  it("usa o primeiro nome e o tratamento você", () => {
    expect(primeiroNome("  MARIA DAS DORES ")).toBe("Maria");
    expect(mensagemSugerida("outro", "JOÃO")).toBe(
      "Oi, João! Aqui é do escritório. Tudo bem por aí?",
    );
  });
});
