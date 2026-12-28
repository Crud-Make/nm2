import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ResultadoDePrazo } from "../api/calculos";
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

  it("o link do cabeçalho abre o prazo e volta aos cálculos sem perder a área; a tela anterior do INSS saiu", async () => {
    montar();
    expect(screen.queryByRole("button", { name: /tela anterior/ })).toBeNull();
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
