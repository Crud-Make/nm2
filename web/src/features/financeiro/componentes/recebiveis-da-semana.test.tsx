import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Recebivel } from "../api/recebiveis";
import { hoje, segundaDaSemana, somarDias } from "../semana";
import { pontosDoGrafico } from "./grafico-de-desempenho";
import { RecebiveisDaSemana } from "./recebiveis-da-semana";
import { totaisDaSemana } from "./tabela-da-semana";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RecebiveisDaSemana />
    </QueryClientProvider>,
  );
}

function parcela(extra: Partial<Recebivel>): Recebivel {
  return {
    id: crypto.randomUUID(),
    honorarioId: crypto.randomUUID(),
    descricao: "Ação trabalhista",
    contato: { id: crypto.randomUUID(), nome: "Ana Souza" },
    numero: 1,
    valorCentavos: 10000,
    vencimento: "2026-11-03",
    situacao: "aberta",
    vencida: false,
    ...extra,
  };
}

const itens = [
  parcela({ situacao: "paga", valorCentavos: 20000 }),
  parcela({ vencida: true, contato: { id: crypto.randomUUID(), nome: "Bruno Lima" } }),
];

describe("RecebiveisDaSemana", () => {
  it("pede a semana corrente de segunda a domingo e mostra tabela e totais", async () => {
    const pedidos: string[] = [];
    servidor.use(
      http.get("*/v1/parcelas", ({ request }) => {
        const q = new URL(request.url).searchParams;
        pedidos.push(`${q.get("venceDe")}|${q.get("venceAte")}`);
        return HttpResponse.json({ itens, total: 2 });
      }),
    );
    montar();
    expect(await screen.findByText("Bruno Lima")).toBeTruthy();
    expect(screen.getByText("Atrasada")).toBeTruthy();
    expect(screen.getByText("Paga")).toBeTruthy();
    expect(screen.getByText("R$ 300,00")).toBeTruthy();
    const seg = segundaDaSemana(hoje());
    expect(pedidos[0]).toBe(`${seg}|${somarDias(seg, 6)}`);
    fireEvent.click(screen.getByRole("button", { name: "Semana anterior" }));
    await waitFor(() => expect(pedidos).toContain(`${somarDias(seg, -7)}|${somarDias(seg, -1)}`));
  });

  it("semana com mais de 50 parcelas busca todas as páginas e soma tudo", async () => {
    const todas = Array.from({ length: 80 }, (_, i) =>
      parcela({ contato: { id: crypto.randomUUID(), nome: `Cliente ${i}` } }),
    );
    const paginas: string[] = [];
    servidor.use(
      http.get("*/v1/parcelas", ({ request }) => {
        const pagina = Number(new URL(request.url).searchParams.get("pagina") ?? "1");
        paginas.push(String(pagina));
        return HttpResponse.json({ itens: todas.slice((pagina - 1) * 50, pagina * 50), total: 80 });
      }),
    );
    montar();
    expect(await screen.findByText("Cliente 79")).toBeTruthy();
    expect(paginas).toEqual(["1", "2"]);
    expect(screen.getAllByText("R$ 8.000,00")).toHaveLength(2);
  });

  it("semana vazia avisa e erro tenta de novo", async () => {
    servidor.use(http.get("*/v1/parcelas", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("Não deu para carregar");
    servidor.use(http.get("*/v1/parcelas", () => HttpResponse.json({ itens: [], total: 0 })));
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText(/Nenhuma parcela vence nesta semana/)).toBeTruthy();
  });

  it("baixa o PDF da semana gerado no servidor", async () => {
    const criar = vi.fn(() => "blob:pdf");
    URL.createObjectURL = criar;
    URL.revokeObjectURL = vi.fn();
    servidor.use(
      http.get("*/v1/parcelas", () => HttpResponse.json({ itens, total: 2 })),
      http.get("*/v1/parcelas/pdf", () =>
        HttpResponse.arrayBuffer(new Uint8Array([37, 80, 68, 70]).buffer, {
          headers: { "Content-Type": "application/pdf" },
        }),
      ),
    );
    montar();
    await screen.findByText("Bruno Lima");
    fireEvent.click(screen.getByRole("button", { name: "Baixar PDF" }));
    await waitFor(() => expect(criar).toHaveBeenCalled());
  });

  it("PDF com erro mostra o aviso perto do botão", async () => {
    servidor.use(
      http.get("*/v1/parcelas", () => HttpResponse.json({ itens, total: 2 })),
      http.get("*/v1/parcelas/pdf", () => new HttpResponse(null, { status: 422 })),
    );
    montar();
    await screen.findByText("Bruno Lima");
    fireEvent.click(screen.getByRole("button", { name: "Baixar PDF" }));
    expect((await screen.findByRole("alert")).textContent).toContain("gerar o PDF");
  });
});

describe("contas da semana e do gráfico", () => {
  it("segunda da semana: domingo volta seis dias", () => {
    expect(segundaDaSemana("2026-11-08")).toBe("2026-11-02");
    expect(segundaDaSemana("2026-11-02")).toBe("2026-11-02");
    expect(segundaDaSemana("2026-11-04")).toBe("2026-11-02");
  });

  it("totais separam recebido de em aberto", () => {
    expect(totaisDaSemana(itens)).toEqual({ previsto: 30000, recebido: 20000, emAberto: 10000 });
  });

  it("totais deixam a parcela cancelada fora", () => {
    const comCancelada = [...itens, parcela({ situacao: "cancelada", valorCentavos: 100000 })];
    expect(totaisDaSemana(comCancelada)).toEqual({
      previsto: 30000,
      recebido: 20000,
      emAberto: 10000,
    });
  });

  it("gráfico: o maior valor encosta no topo e zero na base", () => {
    const [a, b] = pontosDoGrafico([
      { inicio: "2026-09-01", fim: "2026-09-30", entrouCentavos: 0, previstoCentavos: 100 },
      { inicio: "2026-10-01", fim: "2026-10-31", entrouCentavos: 100, previstoCentavos: 100 },
    ]);
    expect(a?.entrou).toBe(176);
    expect(b?.entrou).toBe(12);
    expect(b?.previsto).toBe(12);
  });
});
