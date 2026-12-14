import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, delay } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from "vitest";

import type { PainelEmpresarial } from "../api/painel";
import { MeuPainel } from "./meu-painel";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
beforeEach(() => servidor.use(http.get("*/v1/lembretes", () => HttpResponse.json([]))));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(ambiente: "juridico" | "empresarial" = "empresarial") {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <MeuPainel ambiente={ambiente} admin={false} />
    </QueryClientProvider>,
  );
}

const exemplo: PainelEmpresarial = {
  periodo: "semanal",
  inicio: "2026-11-02",
  fim: "2026-11-08",
  hoje: "2026-11-03",
  saudacao: {
    cumprimento: "Bom dia",
    primeiroNome: "Ana",
    frases: ["Você está em 40% da meta.", "2 comprovante(s) esperando conferência."],
  },
  entrou: { centavos: 150000, variacao: 12, fio: [0, 10000, 20000, 40000, 80000, 150000] },
  comprovantes: {
    total: 4,
    conferidos: 2,
    somaCentavos: 90000,
    variacao: 33,
    fio: [1, 2, 3, 2, 3, 4],
  },
  contatosNovos: { periodo: 3, mes: 8, semTriagem: 1, variacao: -25, fio: [4, 3, 5, 2, 4, 3] },
  emAtraso: { centavos: 33334, parcelas: 2 },
  curva: {
    alvoCentavos: 300000,
    pctMeta: 40,
    dias: [
      { data: "2026-11-02", acumulado: 50000, anterior: 20000 },
      { data: "2026-11-03", acumulado: 150000, anterior: 40000 },
      { data: "2026-11-04", acumulado: null, anterior: 60000 },
    ],
  },
  funil: {
    emAndamento: 5,
    etapas: [
      { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Lead novo", quantidade: 3 },
      { id: "0199a1f0-0000-7000-8000-000000000002", nome: "Fechamento", quantidade: 2 },
    ],
  },
  aConferir: Array.from({ length: 6 }, (_, i) => ({
    id: `0199a1f0-0000-7000-8000-00000000001${i}`,
    cliente: `Cliente ${i + 1}`,
    valorCentavos: 25000,
    recebidoEm: "2026-11-03T14:00:00.000Z",
  })),
  proximosSeteDias: [
    { data: "2026-11-03", centavos: 10000, parcelas: 1 },
    { data: "2026-11-04", centavos: 20000, parcelas: 2 },
  ],
  proximasParcelas: [
    {
      parcelaId: "0199a1f0-0000-7000-8000-000000000031",
      cliente: "Dona Maria",
      vencimento: "2026-11-03",
      centavos: 10000,
    },
    {
      parcelaId: "0199a1f0-0000-7000-8000-000000000032",
      cliente: "Seu João",
      vencimento: "2026-11-06",
      centavos: 20000,
    },
  ],
};

const vazio: PainelEmpresarial = {
  ...exemplo,
  saudacao: { cumprimento: "Boa noite", primeiroNome: null, frases: [] },
  entrou: { centavos: 0, variacao: null, fio: [0, 0, 0, 0, 0, 0] },
  comprovantes: { total: 0, conferidos: 0, somaCentavos: 0, variacao: null, fio: [] },
  contatosNovos: { periodo: 0, mes: 0, semTriagem: 0, variacao: null, fio: [] },
  emAtraso: { centavos: 0, parcelas: 0 },
  curva: {
    alvoCentavos: null,
    pctMeta: null,
    dias: [
      { data: "2026-11-02", acumulado: 0, anterior: 0 },
      { data: "2026-11-03", acumulado: 0, anterior: 0 },
    ],
  },
  funil: { emAndamento: 0, etapas: [] },
  aConferir: [],
  proximosSeteDias: [],
  proximasParcelas: [],
};

function responder(corpo: PainelEmpresarial, periodos: string[] = []) {
  servidor.use(
    http.get("*/v1/painel/empresarial", ({ request }) => {
      const periodo = new URL(request.url).searchParams.get("periodo") ?? "";
      periodos.push(periodo);
      const pedido = periodo === "mensal" ? "mensal" : "semanal";
      return HttpResponse.json({ ...corpo, periodo: pedido });
    }),
  );
}

describe("Painel Empresarial com dados", () => {
  it("mostra saudação, cartões, curva, funil, comprovantes e os próximos dias", async () => {
    responder(exemplo);
    montar();
    expect(await screen.findByRole("heading", { name: /Bom dia/ })).toBeTruthy();
    expect(screen.getByText("Ana")).toBeTruthy();
    expect(screen.getByText("Você está em 40% da meta.")).toBeTruthy();
    expect(screen.getByText("12%")).toBeTruthy();
    expect(screen.getByText("R$ 1,5 mil")).toBeTruthy();
    expect(screen.getByText("2 a 8 de nov")).toBeTruthy();
    expect(screen.getByText("2 já conferidos · R$ 900,00 somados")).toBeTruthy();
    expect(screen.getByText("8 no mês · 1 sem triagem")).toBeTruthy();
    expect(screen.getByText("2 parcelas vencidas")).toBeTruthy();
    expect(screen.getByText("40%")).toBeTruthy();
    expect(screen.getByText("5 contatos em andamento")).toBeTruthy();
    expect(screen.getByText("Lead novo")).toBeTruthy();
    expect(screen.getByText("A IA leu, você decide — nada baixa sozinho")).toBeTruthy();
    expect(screen.getByText("Cliente 1")).toBeTruthy();
    expect(screen.queryByText("Cliente 6")).toBeNull();
    expect(screen.getByText("e mais 1 no Financeiro.")).toBeTruthy();
    expect(screen.getByText("vence hoje")).toBeTruthy();
    expect(screen.getByText("Seu João")).toBeTruthy();
    expect(screen.getByText("vence em 3 dias")).toBeTruthy();
    expect(screen.getByRole("link", { name: /Entrou nesta semana/ }).getAttribute("href")).toBe(
      "/financeiro",
    );
    expect(screen.getByRole("link", { name: /Contatos novos/ }).getAttribute("href")).toBe(
      "/funil-vendas",
    );
  });

  it.each([
    [/Entrou nesta semana/, "entrou"],
    [/Comprovantes recebidos/, "comprovantes"],
    [/Contatos novos/, "contatos_novos"],
    [/Em atraso/, "em_atraso"],
  ] as const)("clicar em %s registra %s e não segura a navegação", async (nome, cartao) => {
    let corpo: unknown;
    responder(exemplo);
    servidor.use(
      http.post("*/v1/painel/cartao-clicado", async ({ request }) => {
        corpo = await request.json();
        return new HttpResponse(null, { status: 204 });
      }),
    );
    montar();
    const link = await screen.findByRole("link", { name: nome });
    expect(fireEvent.click(link)).toBe(true);
    await waitFor(() => expect(corpo).toEqual({ cartao }));
  });
});

describe("Painel Empresarial sem dados e com falha", () => {
  it("período anterior sem base não mostra seta nem porcentagem, e a curva vazia explica", async () => {
    responder(vazio);
    montar();
    expect(
      await screen.findByText(
        "A curva começa a subir assim que uma parcela for baixada no Financeiro.",
      ),
    ).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Boa noite" })).toBeTruthy();
    expect(screen.queryByText("Ana")).toBeNull();
    expect(screen.queryByText(/%/)).toBeNull();
    expect(screen.getByText("Nenhuma parcela vencida")).toBeTruthy();
    expect(screen.getByText("Nenhum contato no funil ainda.")).toBeTruthy();
    expect(screen.getByText("Nenhum comprovante esperando. Tudo conferido.")).toBeTruthy();
    expect(
      screen.getByText("Nada a receber na próxima semana pelo que está cadastrado."),
    ).toBeTruthy();
  });

  it("troca para o mês pedindo o período à API", async () => {
    const periodos: string[] = [];
    responder(exemplo, periodos);
    montar();
    await screen.findByText("R$ 1,5 mil");
    fireEvent.click(screen.getByRole("button", { name: "Mês" }));
    expect(await screen.findByText(/Entrou nesta mês/)).toBeTruthy();
    expect(periodos).toEqual(["semanal", "mensal"]);
  });

  it("carregando mostra o esqueleto", () => {
    servidor.use(
      http.get("*/v1/painel/empresarial", async () => {
        await delay("infinite");
        return HttpResponse.json(exemplo);
      }),
    );
    montar();
    expect(screen.getByRole("status", { name: "Carregando o painel" })).toBeTruthy();
  });

  it("erro mostra o aviso e tenta de novo", async () => {
    servidor.use(
      http.get("*/v1/painel/empresarial", () => new HttpResponse(null, { status: 503 })),
    );
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("Não deu para carregar");
    responder(exemplo);
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("R$ 1,5 mil")).toBeTruthy();
  });
});
