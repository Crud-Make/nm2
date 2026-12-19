import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { PainelMinutas, PainelUso } from "../api/painel";
import { formatarTempoMedio, somarMes } from "../formatacao-do-painel";
import { TelaDoPainel } from "./tela-do-painel";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const zerado: PainelUso = {
  minutas: 0,
  chats: 0,
  analises: 0,
  exportadas: 0,
  descartadas: 0,
  revisoes: 0,
  custoCentavos: 0,
};
const ANA = {
  advogadoId: "11111111-1111-4111-8111-111111111111",
  nome: "Ana Souza",
  minutas: 30,
  chats: 4,
  analises: 2,
  exportadas: 20,
  descartadas: 1,
  revisoes: 3,
  custoCentavos: 123456,
  tempoMedioSeg: 150,
};
const BRUNO = {
  ...zerado,
  advogadoId: "22222222-2222-4222-8222-222222222222",
  nome: "Bruno Lima",
  minutas: 12,
  custoCentavos: 900,
};

const CAMPOS = [
  "minutas",
  "chats",
  "analises",
  "exportadas",
  "descartadas",
  "revisoes",
  "custoCentavos",
] as const;

const painel = (
  mes: string,
  advogados: PainelMinutas["advogados"],
): PainelMinutas => {
  const total = { ...zerado };
  for (const a of advogados) {
    for (const k of CAMPOS) total[k] += a[k];
  }
  return {
    mes,
    planoReferencia: 100,
    total: { ...total, tempoMedioSeg: 150 },
    advogados,
  };
};

type Pedido = { mes: string | null; advogadoId: string | null };

function responder(
  fn: (p: Pedido) => Response | PainelMinutas,
  pedidos: Pedido[] = [],
) {
  servidor.use(
    http.get("*/v1/minutas/painel", ({ request }) => {
      const url = new URL(request.url);
      const p = {
        mes: url.searchParams.get("mes"),
        advogadoId: url.searchParams.get("advogadoId"),
      };
      pedidos.push(p);
      const r = fn(p);
      return r instanceof Response ? r : HttpResponse.json(r);
    }),
  );
  return pedidos;
}

function montar(gestor: boolean, aoPedirMinuta = () => {}) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoPainel gestor={gestor} aoPedirMinuta={aoPedirMinuta} />
    </QueryClientProvider>,
  );
}

describe("Painel de uso (056-G)", () => {
  it("gestor vê o total, o plano e uma linha por advogado; filtra por pessoa", async () => {
    const pedidos = responder((p) =>
      p.advogadoId === BRUNO.advogadoId
        ? painel("2026-11", [BRUNO])
        : painel("2026-11", [ANA, BRUNO]),
    );
    montar(true);
    expect(await screen.findByText("Uso em novembro de 2026")).toBeTruthy();
    await screen.findByRole("table");
    expect(screen.getByText(/^R\$\s1\.243,56$/)).toBeTruthy();
    expect(screen.getAllByText("2,5 min").length).toBeGreaterThan(0);
    expect(screen.getByText(/minutas do plano do MinutaIA/).textContent).toBe(
      "Você usou 42 de 100 minutas do plano do MinutaIA.",
    );
    const linhas = within(screen.getByRole("table")).getAllByRole("row");
    expect(
      linhas.map((l) => within(l).queryByRole("rowheader")?.textContent),
    ).toEqual([undefined, "Ana Souza", "Bruno Lima"]);
    expect(
      within(linhas[1] ?? document.body).getByText(/^R\$\s1\.234,56$/),
    ).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Advogado"), {
      target: { value: BRUNO.advogadoId },
    });
    await waitFor(() =>
      expect(
        within(screen.getByRole("table")).getAllByRole("row"),
      ).toHaveLength(2),
    );
    expect(pedidos.at(-1)).toEqual({ mes: null, advogadoId: BRUNO.advogadoId });
    expect(screen.getByText(/minutas do plano/).textContent).toContain(
      "usou 12 de 100",
    );
  });

  it("atendente vê só a própria linha, sem filtro de pessoa", async () => {
    const pedidos = responder(() => painel("2026-11", [BRUNO]));
    montar(false);
    expect(await screen.findByText("Bruno Lima")).toBeTruthy();
    expect(screen.queryByLabelText("Advogado")).toBeNull();
    expect(within(screen.getByRole("table")).getAllByRole("row")).toHaveLength(
      2,
    );
    expect(pedidos.every((p) => p.advogadoId === null)).toBe(true);
  });

  it("mês sem uso mostra o vazio com a ação de pedir minuta (cenário 29)", async () => {
    responder(() => ({
      mes: "2026-11",
      planoReferencia: 100,
      total: zerado,
      advogados: [],
    }));
    const aoPedir = vi.fn();
    montar(false, aoPedir);
    expect(await screen.findByText("Nenhuma minuta neste mês")).toBeTruthy();
    expect(screen.queryByRole("table")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Pedir minuta" }));
    expect(aoPedir).toHaveBeenCalledOnce();
  });
});

describe("Painel de uso (056-G): mês e erro", () => {
  it("troca de mês pede o anterior e volta; o próximo do corrente fica desligado", async () => {
    const pedidos = responder((p) =>
      p.mes === "2026-10"
        ? painel("2026-10", [ANA])
        : painel("2026-11", [ANA, BRUNO]),
    );
    vi.useFakeTimers({
      toFake: ["Date"],
      now: new Date("2026-11-20T12:00:00-03:00"),
    });
    try {
      montar(true);
      expect(await screen.findByText("Uso em novembro de 2026")).toBeTruthy();
      expect(
        screen
          .getByRole("button", { name: "Próximo mês" })
          .hasAttribute("disabled"),
      ).toBe(true);
      fireEvent.click(screen.getByRole("button", { name: "Mês anterior" }));
      expect(await screen.findByText("Uso em outubro de 2026")).toBeTruthy();
      await waitFor(() =>
        expect(
          within(screen.getByRole("table")).getAllByRole("row"),
        ).toHaveLength(2),
      );
      expect(pedidos.some((p) => p.mes === "2026-10")).toBe(true);
      fireEvent.click(screen.getByRole("button", { name: "Próximo mês" }));
      expect(await screen.findByText("Uso em novembro de 2026")).toBeTruthy();
      expect(pedidos.at(-1)?.mes).toBe("2026-11");
    } finally {
      vi.useRealTimers();
    }
  });

  it("403 mostra a frase do servidor e deixa tentar de novo", async () => {
    responder(() =>
      HttpResponse.json(
        { title: "proibido", detail: "Você só pode ver o próprio uso." },
        {
          status: 403,
          headers: { "Content-Type": "application/problem+json" },
        },
      ),
    );
    montar(false);
    expect(
      await screen.findByText("Você só pode ver o próprio uso."),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });

  it("formata o mês e o tempo médio", () => {
    expect(somarMes("2026-01", -1)).toBe("2025-12");
    expect(somarMes("2026-12", 1)).toBe("2027-01");
    expect(formatarTempoMedio(undefined)).toBe("—");
    expect(formatarTempoMedio(30)).toBe("menos de 1 min");
    expect(formatarTempoMedio(600)).toBe("10 min");
  });
});
