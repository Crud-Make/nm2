import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Recebimento } from "../api/recebimentos";
import { dataComDeslocamento } from "../prazo";
import { TelaDeRecebimentos } from "./tela-de-recebimentos";

const servidor = setupServer(
  http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeRecebimentos />
    </QueryClientProvider>,
  );
}

function recebimento(
  id: string,
  nome: string,
  extra: Partial<Recebimento> = {},
): Recebimento {
  return {
    id,
    tipo: "administrativo",
    cliente: { id: "00000000-0000-7000-8000-0000000000c1", nome },
    prazoEsperadoDias: 60,
    status: "aguardando",
    valorAguardandoCentavos: 0,
    diasParaPagamento: 999,
    criadoEm: "2026-06-01T12:00:00Z",
    atualizadoEm: "2026-06-01T12:00:00Z",
    ...extra,
  };
}

const MARIA = recebimento(
  "00000000-0000-7000-8000-000000000011",
  "Maria Souza",
  {
    dataPrevistaPagamento: dataComDeslocamento(10),
    valorAguardandoCentavos: 150000,
    diasParaPagamento: -99,
  },
);
const JOAO = recebimento("00000000-0000-7000-8000-000000000012", "João Lima", {
  cliente: { id: "00000000-0000-7000-8000-0000000000c2", nome: "João Lima" },
  dataPrevistaPagamento: dataComDeslocamento(-3),
  valorAguardandoCentavos: 20000,
});
const ANA = recebimento("00000000-0000-7000-8000-000000000013", "Ana Costa", {
  cliente: { id: "00000000-0000-7000-8000-0000000000c3", nome: "Ana Costa" },
});
const PEDRO = recebimento(
  "00000000-0000-7000-8000-000000000014",
  "Pedro Alves",
  {
    tipo: "judicial",
    tipoPagamento: "rpv",
    cliente: {
      id: "00000000-0000-7000-8000-0000000000c4",
      nome: "Pedro Alves",
    },
    dataMigracaoRpv: dataComDeslocamento(-70),
    numeroProcesso: "0001234-55.2024.4.03.6100",
    valorAguardandoCentavos: 800000,
    responsavel: {
      id: "00000000-0000-7000-8000-0000000000a1",
      nome: "Carla Dias",
    },
  },
);

function lista(itens: Recebimento[]) {
  return http.get("*/v1/recebimentos", () =>
    HttpResponse.json({ itens, total: itens.length }),
  );
}

describe("estados da lista", () => {
  it("mostra vazio com o resumo de cálculo direto", async () => {
    servidor.use(lista([]));
    montar();
    expect(
      await screen.findByText("Nenhum recebimento encontrado"),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { name: "Recebimentos Previdenciários" }),
    ).toBeTruthy();
    expect(
      screen.getByText("Hoje é só cálculo direto dos dados."),
    ).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Novo recebimento" }),
    ).toBeTruthy();
    expect(screen.getByText("0 benefícios administrativos")).toBeTruthy();
  });

  it("mostra o erro e a nova tentativa traz a lista", async () => {
    let falhou = true;
    servidor.use(
      http.get("*/v1/recebimentos", () => {
        if (falhou)
          return HttpResponse.json({ title: "erro interno" }, { status: 500 });
        return HttpResponse.json({ itens: [MARIA], total: 1 });
      }),
    );
    montar();
    expect(
      await screen.findByText(
        "Não foi possível carregar os recebimentos. Tente de novo.",
      ),
    ).toBeTruthy();
    falhou = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Maria Souza")).toBeTruthy();
  });

  it("enquanto carrega, o esqueleto ocupa o lugar da lista", async () => {
    servidor.use(
      http.get("*/v1/recebimentos", async () => {
        await delay("infinite");
        return HttpResponse.json({ itens: [], total: 0 });
      }),
    );
    montar();
    expect(
      await screen.findByRole("status", { name: "Carregando recebimentos" }),
    ).toBeTruthy();
  });
});

describe("prazo na tabela", () => {
  it("calcula no front e ignora o diasParaPagamento da resposta", async () => {
    servidor.use(lista([MARIA, JOAO, ANA, PEDRO]));
    montar();
    expect(await screen.findByText("10d restantes")).toBeTruthy();
    expect(screen.getByText("3d atrasado")).toBeTruthy();
    expect(screen.getByText("sem previsão")).toBeTruthy();
    expect(screen.getByText("10d atrasado")).toBeTruthy();
    expect(screen.queryByText("999d restantes")).toBeNull();
    expect(
      screen.getByText("Hoje é só cálculo direto dos dados."),
    ).toBeTruthy();
    expect(screen.getByText(/previsão de liberação de/).textContent).toContain(
      "R$ 1.500,00",
    );
    expect(screen.queryByText("99d atrasado")).toBeNull();
    expect(screen.queryByText("999d restantes")).toBeNull();
    expect(
      screen.getByText(/já ultrapassaram o prazo esperado/).textContent,
    ).toContain("1 RPVs");
    expect(screen.getByText(/passaram da data prevista/).textContent).toContain(
      "1 benefícios administrativos",
    );

    fireEvent.click(screen.getByRole("button", { name: "Somente atrasados" }));
    expect(screen.queryByText("10d restantes")).toBeNull();
    expect(screen.queryByText("sem previsão")).toBeNull();
    expect(screen.getByText("3d atrasado")).toBeTruthy();
    expect(screen.getByText("10d atrasado")).toBeTruthy();
  });
});
