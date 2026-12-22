import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ResultadoDeAtrasados, ResultadoDePrazo } from "../api/calculos";
import { catalogoDosTipos } from "./planilha/dados-de-teste-tipos";
import { TelaDeCalculos } from "./tela-de-calculos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// a tela abre em Planilhas, que já busca o catálogo e os recentes
const inicio = [
  http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogoDosTipos)),
  http.get("*/v1/calculos", () => HttpResponse.json({ itens: [] })),
];

function montar(ferramenta?: string) {
  servidor.use(...inicio);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeCalculos />
    </QueryClientProvider>,
  );
  if (ferramenta !== undefined) fireEvent.click(screen.getByRole("button", { name: ferramenta }));
}

const prazo: ResultadoDePrazo = {
  termoInicial: "2026-03-03",
  primeiroDiaContado: "2026-03-04",
  vencimento: "2026-03-24",
  diasAplicados: 15,
  passos: [{ rotulo: "Publicação", valor: "03/03/2026", fundamento: "CPC art. 224, §2º" }],
  diasPulados: [{ data: "2026-03-07", nome: "Sábado" }],
  avisos: ["Confira feriados locais do tribunal."],
};

const atrasados: ResultadoDeAtrasados = {
  parcelas: [
    {
      competencia: "2024-01",
      descricao: "jan/2024",
      valorOriginalCentavos: 141200,
      correcaoCentavos: 5012,
      jurosCentavos: 0,
      valorAtualizadoCentavos: 146212,
      prescrita: false,
    },
  ],
  somaOriginalCentavos: 141200,
  somaCorrecaoCentavos: 5012,
  somaJurosCentavos: 0,
  totalBrutoCentavos: 146212,
  jaRecebidoCentavos: 0,
  totalDevidoCentavos: 146212,
  quantasPrescritas: 0,
  valorPrescritoCentavos: 0,
  tetoRpvCentavos: 9726000,
  enquadramento: "rpv",
  avisos: [],
  fundamentos: ["Correção pelo INPC"],
  indicesAte: "2026-09",
};

const indices = http.get("*/v1/calculos/indices", () =>
  HttpResponse.json({
    series: [{ indice: "inpc", ultimoMes: "2026-09", importadoEm: "2026-10-01T03:00:00Z" }],
  }),
);

function abrirAtrasados() {
  servidor.use(indices);
  montar("Atrasados do INSS (tela anterior)");
  fireEvent.change(screen.getByLabelText("Início do benefício (DIB)"), {
    target: { value: "10032022" },
  });
  fireEvent.change(screen.getByLabelText("Renda mensal inicial (RMI)"), {
    target: { value: "1.412,00" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Calcular atrasados" }));
}

describe("TelaDeCalculos", () => {
  it("abre na primeira área da barra, a aba do Cível troca o tipo e o histórico abre ao lado", async () => {
    montar();
    const [primeira] = await screen.findAllByRole("tab");
    expect(primeira?.getAttribute("aria-selected")).toBe("true");
    fireEvent.click(screen.getByRole("tab", { name: "Cível" }));
    expect(
      await screen.findByRole("heading", { name: /Parâmetros do cálculo — Cível/ }),
    ).toBeTruthy();
    expect(screen.getByRole("tab", { name: "Cível" }).getAttribute("aria-selected")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Histórico de cálculos" }));
    expect(await screen.findByText("Nenhum cálculo feito ainda.")).toBeTruthy();
    fireEvent.click(screen.getAllByRole("button", { name: "Fechar o histórico" })[0]!);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("os links do cabeçalho abrem o prazo e voltam aos cálculos sem perder a área", async () => {
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Cível" }));
    fireEvent.click(screen.getByRole("button", { name: "Calcular prazo processual" }));
    expect(screen.getByRole("heading", { name: "Prazo processual" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Voltar aos cálculos" }));
    expect(screen.getByRole("tab", { name: "Cível" }).getAttribute("aria-selected")).toBe("true");
  });

  it("prazo: mostra o vencimento, o passo a passo e os dias pulados da API", async () => {
    let corpo: unknown;
    servidor.use(
      http.post("*/v1/calculos/prazo", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(prazo);
      }),
    );
    montar("Calcular prazo processual");
    fireEvent.change(screen.getByLabelText("Data"), { target: { value: "02032026" } });
    fireEvent.click(screen.getByRole("button", { name: "Calcular prazo" }));
    expect(await screen.findByText("24/03/2026")).toBeTruthy();
    expect(corpo).toMatchObject({ data: "2026-03-02", dias: 15, forma: "djen_disponibilizacao" });
    expect(screen.getByText("CPC art. 224, §2º")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /1 dias não contados/ }));
    expect(screen.getByText("07/03/2026")).toBeTruthy();
  });

  it("prazo: 422 com campo mostra o erro perto do campo", async () => {
    servidor.use(
      http.post("*/v1/calculos/prazo", () =>
        HttpResponse.json(
          { status: 422, title: "O prazo precisa ter pelo menos 1 dia.", campo: "dias" },
          { status: 422 },
        ),
      ),
    );
    montar("Calcular prazo processual");
    fireEvent.change(screen.getByLabelText("Data"), { target: { value: "02032026" } });
    fireEvent.click(screen.getByRole("button", { name: "Calcular prazo" }));
    const erro = await screen.findByText("O prazo precisa ter pelo menos 1 dia.");
    expect(erro.previousElementSibling?.getAttribute("name")).toBe("dias");
  });
});

describe("TelaDeCalculos, previdenciário", () => {
  it("atrasados: mostra o total em reais, o enquadramento e o último índice", async () => {
    servidor.use(
      http.post("*/v1/calculos/atrasados-previdenciarios", () => HttpResponse.json(atrasados)),
    );
    abrirAtrasados();
    expect(await screen.findByText(/Índices importados até: INPC set\/2026/)).toBeTruthy();
    expect(await screen.findByText("R$ 1.462,12")).toBeTruthy();
    expect(screen.getByText("Cabe em RPV")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Ver as 1 parcelas/ }));
    expect(screen.getByText("jan/2024")).toBeTruthy();
  });

  it("atrasados: 422 com faltando diz quais índices faltam, nunca zero", async () => {
    servidor.use(
      http.post("*/v1/calculos/atrasados-previdenciarios", () =>
        HttpResponse.json(
          {
            status: 422,
            title: "Faltam índices",
            faltando: [{ indice: "inpc", meses: ["2026-03"] }],
          },
          { status: 422 },
        ),
      ),
    );
    abrirAtrasados();
    expect(await screen.findByText("Faltam os índices de INPC de mar/2026")).toBeTruthy();
    expect(screen.queryByText("Total devido")).toBeNull();
  });

  it("atrasados: 503 avisa que os índices ainda não foram importados", async () => {
    servidor.use(
      http.post("*/v1/calculos/atrasados-previdenciarios", () =>
        HttpResponse.json({ status: 503, title: "x" }, { status: 503 }),
      ),
    );
    abrirAtrasados();
    expect(
      await screen.findByText(
        "Os índices ainda não foram importados. Tente de novo em alguns minutos.",
      ),
    ).toBeTruthy();
  });
});
