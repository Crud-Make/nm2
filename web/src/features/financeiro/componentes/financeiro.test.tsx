import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { comprovantesVazios, painelVazio, semanaVazia } from "../mocks/painel";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Honorario, Parcela } from "../api/honorarios";
import { TelaDoFinanceiro } from "./tela-do-financeiro";

const servidor = setupServer(painelVazio, semanaVazia, comprovantesVazios);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(parcela?: string, busca?: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoFinanceiro admin={false} euId="u-1" parcela={parcela} busca={busca} />
    </QueryClientProvider>,
  );
}

function parcela(id: string, numero: number, extra: Partial<Parcela> = {}): Parcela {
  return {
    id,
    numero,
    valorCentavos: 50000,
    vencimento: "2026-12-01",
    situacao: "aberta",
    vencida: false,
    ...extra,
  };
}

const JOSEFA: Honorario = {
  id: "00000000-0000-7000-8000-000000000010",
  contato: {
    id: "00000000-0000-7000-8000-000000000001",
    nome: "Josefa Almeida",
    telefone: "5511999990000",
  },
  descricao: "Aposentadoria rural",
  valorTotalCentavos: 100000,
  forma: "parcelado",
  situacao: "ativo",
  observacao: "Entrada combinada na reunião",
  criadoEm: "2026-10-02T15:00:00Z",
  parcelas: [
    parcela("00000000-0000-7000-8000-000000000011", 1, {
      valorCentavos: 33333,
      vencimento: "2027-01-31",
      vencida: true,
    }),
    parcela("00000000-0000-7000-8000-000000000012", 2, {
      valorCentavos: 33333,
      vencimento: "2027-02-28",
    }),
    parcela("00000000-0000-7000-8000-000000000013", 3, {
      valorCentavos: 33334,
      vencimento: "2027-03-31",
    }),
  ],
};

const CARLOS: Honorario = {
  id: "00000000-0000-7000-8000-000000000020",
  contato: { id: "00000000-0000-7000-8000-000000000002", nome: "Carlos Mendes" },
  descricao: "Revisão de benefício",
  valorTotalCentavos: 20000,
  forma: "avista",
  situacao: "ativo",
  criadoEm: "2026-09-01T15:00:00Z",
  parcelas: [
    parcela("00000000-0000-7000-8000-000000000021", 1, {
      valorCentavos: 20000,
      vencimento: "2020-01-01",
      vencida: false,
    }),
  ],
};

function lista(itens: Honorario[], total = itens.length) {
  return http.get("*/v1/honorarios", () => HttpResponse.json({ itens, total }));
}

describe("link do Bom dia", () => {
  it("?parcela= busca o cliente, abre o contrato e destaca a parcela", async () => {
    let termo: string | null = null;
    servidor.use(
      http.get("*/v1/honorarios", ({ request }) => {
        termo = new URL(request.url).searchParams.get("busca");
        return HttpResponse.json({ itens: [JOSEFA], total: 1 });
      }),
    );
    montar("00000000-0000-7000-8000-000000000012", "Josefa Almeida");
    expect(await screen.findByText("Entrada combinada na reunião")).toBeTruthy();
    expect(termo).toBe("Josefa Almeida");
    expect(document.querySelectorAll('[aria-current="true"]').length).toBe(1);
  });
});

describe("estados da lista", () => {
  it("mostra vazio com o botão de cadastrar", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByText("Nenhum honorário cadastrado ainda.")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Financeiro" })).toBeTruthy();
    expect(screen.getByText("0 contratos")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Novo honorário" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Cancelar/ })).toBeNull();
  });

  it("mostra o erro e a nova tentativa traz a lista", async () => {
    let falhou = true;
    servidor.use(
      http.get("*/v1/honorarios", () => {
        if (falhou) return HttpResponse.json({ title: "erro interno" }, { status: 500 });
        return HttpResponse.json({ itens: [JOSEFA], total: 1 });
      }),
    );
    montar();
    expect(
      await screen.findByText("Não foi possível carregar os honorários. Tente de novo."),
    ).toBeTruthy();
    falhou = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Josefa Almeida")).toBeTruthy();
  });

  it("enquanto carrega, o esqueleto ocupa o lugar da lista", async () => {
    servidor.use(
      http.get("*/v1/honorarios", async () => {
        await delay("infinite");
        return HttpResponse.json({ itens: [], total: 0 });
      }),
    );
    montar();
    expect(await screen.findByRole("status", { name: "Carregando honorários" })).toBeTruthy();
  });
});

describe("leitura da lista", () => {
  it("lista nome, telefone, valor e a vencida que o servidor mandou", async () => {
    servidor.use(lista([JOSEFA, CARLOS]));
    montar();
    const josefa = await screen.findByText("Josefa Almeida");
    const carlos = screen.getByText("Carlos Mendes");
    expect(josefa.compareDocumentPosition(carlos) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(screen.getByText("5511999990000")).toBeTruthy();
    expect(screen.getByText("Aposentadoria rural")).toBeTruthy();
    expect(screen.getByText("R$ 1.000,00")).toBeTruthy();
    expect(screen.getByText("1 vencida")).toBeTruthy();
    expect(screen.queryByText("2 vencidas")).toBeNull();
    expect(screen.getByText("2 contratos")).toBeTruthy();
  });

  it("abre o contrato com as parcelas em ordem e a observação", async () => {
    servidor.use(lista([JOSEFA]));
    montar();
    fireEvent.click(await screen.findByRole("button", { name: /Josefa Almeida/ }));
    const valores = screen.getAllByText("R$ 333,33");
    expect(valores).toHaveLength(2);
    expect(screen.getByText("R$ 333,34")).toBeTruthy();
    expect(screen.getByText("vence 31/01/2027")).toBeTruthy();
    expect(screen.getByText("vencida")).toBeTruthy();
    expect(screen.getByText("Entrada combinada na reunião")).toBeTruthy();
    const um = screen.getByText("1");
    const tres = screen.getByText("3");
    expect(um.compareDocumentPosition(tres) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("busca por nome no servidor e avisa quando não acha", async () => {
    servidor.use(
      http.get("*/v1/honorarios", ({ request }) => {
        const busca = new URL(request.url).searchParams.get("busca") ?? "";
        const itens = busca.toLowerCase().includes("josefa") ? [JOSEFA] : [JOSEFA, CARLOS];
        if (busca.toLowerCase().includes("ninguem"))
          return HttpResponse.json({ itens: [], total: 0 });
        return HttpResponse.json({ itens, total: itens.length });
      }),
    );
    montar();
    expect(await screen.findByText("Carlos Mendes")).toBeTruthy();
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar cliente" }), {
      target: { value: "Josefa" },
    });
    expect(await screen.findByText("1 contrato")).toBeTruthy();
    expect(screen.queryByText("Carlos Mendes")).toBeNull();
    fireEvent.change(screen.getByRole("searchbox", { name: "Buscar cliente" }), {
      target: { value: "ninguem" },
    });
    expect(
      await screen.findByText("Nenhum cliente com esse nome. Tente outro trecho."),
    ).toBeTruthy();
  });

  it("pede a página seguinte", async () => {
    servidor.use(
      http.get("*/v1/honorarios", ({ request }) => {
        const pagina = new URL(request.url).searchParams.get("pagina");
        if (pagina === "2") return HttpResponse.json({ itens: [CARLOS], total: 2 });
        return HttpResponse.json({ itens: [JOSEFA], total: 2 });
      }),
    );
    montar();
    expect(await screen.findByText("Josefa Almeida")).toBeTruthy();
    expect(screen.queryByText("Carlos Mendes")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Ver mais contratos" }));
    expect(await screen.findByText("Carlos Mendes")).toBeTruthy();
  });
});

describe("baixa e desfazer", () => {
  it("marca a parcela como paga e o contrato como quitado", async () => {
    let atual = CARLOS;
    servidor.use(
      http.get("*/v1/honorarios", () => HttpResponse.json({ itens: [atual], total: 1 })),
      http.post("*/v1/parcelas/:id/baixar", () => {
        atual = {
          ...CARLOS,
          situacao: "quitado",
          parcelas: [
            {
              ...CARLOS.parcelas[0]!,
              situacao: "paga",
              pagoEm: "2026-11-01T15:00:00Z",
              vencida: false,
            },
          ],
        };
        return HttpResponse.json(atual);
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: /Carlos Mendes/ }));
    fireEvent.click(screen.getByRole("button", { name: "Marcar a parcela 1 como paga" }));
    expect(await screen.findByText("quitado")).toBeTruthy();
    expect(screen.getByText("paga em 01/11/2026")).toBeTruthy();
    expect(screen.getByText("R$ 200,00 recebido")).toBeTruthy();
  });

  it("desfaz a baixa e volta o contrato a ativo", async () => {
    const pago: Honorario = {
      ...CARLOS,
      situacao: "quitado",
      parcelas: [{ ...CARLOS.parcelas[0]!, situacao: "paga", pagoEm: "2026-11-01T15:00:00Z" }],
    };
    let atual = pago;
    servidor.use(
      http.get("*/v1/honorarios", () => HttpResponse.json({ itens: [atual], total: 1 })),
      http.post("*/v1/parcelas/:id/reabrir", () => {
        atual = CARLOS;
        return HttpResponse.json(atual);
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: /Carlos Mendes/ }));
    fireEvent.click(screen.getByRole("button", { name: "Desfazer a baixa da parcela 1" }));
    expect(await screen.findByText("vence 01/01/2020")).toBeTruthy();
    expect(screen.queryByText("quitado")).toBeNull();
  });

  it("mostra o título do 409 perto da parcela", async () => {
    servidor.use(
      lista([CARLOS]),
      http.post("*/v1/parcelas/:id/baixar", () =>
        HttpResponse.json({ title: "Esta parcela já foi baixada" }, { status: 409 }),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: /Carlos Mendes/ }));
    fireEvent.click(screen.getByRole("button", { name: "Marcar a parcela 1 como paga" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Esta parcela já foi baixada");
  });
});

describe("êxito e parcela cancelada", () => {
  it("êxito não gera parcela", async () => {
    const exito: Honorario = {
      ...CARLOS,
      id: "00000000-0000-7000-8000-000000000030",
      forma: "exito",
      descricao: "Só se ganhar",
      parcelas: [],
    };
    servidor.use(lista([exito]));
    montar();
    fireEvent.click(await screen.findByRole("button", { name: /Carlos Mendes/ }));
    expect(screen.getByText("só no êxito")).toBeTruthy();
    expect(
      screen.getByText("Honorário por êxito — o valor entra quando o resultado sair."),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: /parcela/ })).toBeNull();
  });

  it("parcela cancelada permanece na lista e não se baixa", async () => {
    const cancelado: Honorario = {
      ...CARLOS,
      situacao: "cancelado",
      parcelas: [{ ...CARLOS.parcelas[0]!, situacao: "cancelada" }],
    };
    servidor.use(lista([cancelado]));
    montar();
    expect(await screen.findByText("cancelado")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Carlos Mendes/ }));
    expect(screen.getByText("cancelada")).toBeTruthy();
    const botao = screen.getByRole("button", { name: "Marcar a parcela 1 como paga" });
    expect((botao as HTMLButtonElement).disabled).toBe(true);
  });
});
