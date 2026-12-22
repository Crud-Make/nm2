import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Calculo } from "../../api/planilha";
import { catalogoTrabalhista, trabalhista } from "./dados-de-teste-trabalhista";
import { ResultadoDoCalculo } from "./resultado-do-calculo";
import { calculoTrabalhista } from "./resultado-de-teste-trabalhista";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const texto = (chave: string, rotulo: string) => ({
  chave,
  rotulo,
  tipo: "texto" as const,
  obrigatorio: false,
});
const catalogo = {
  ...catalogoTrabalhista,
  itens: [
    {
      ...trabalhista,
      grupos: [
        {
          chave: "processo",
          titulo: "Processo",
          campos: [texto("autor", "Reclamante"), texto("reu", "Reclamada")],
        },
      ],
    },
  ],
};

function abrir(calculo: Calculo) {
  servidor.use(
    http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogo)),
    http.get("*/v1/processos/:id", () =>
      HttpResponse.json({
        numeroCnj: "00012345620258050001",
        cliente: { id: "c", nome: "Cliente Exemplo" },
      }),
    ),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <ResultadoDoCalculo calculo={calculo} aoRefazer={() => undefined} />
    </QueryClientProvider>,
  );
}

describe("Resultado, faixa do topo", () => {
  it("identifica pelo formulário com o rótulo do catálogo, na ordem do documento", async () => {
    abrir({
      ...calculoTrabalhista,
      formulario: {
        numeroProcesso: "00012345620258050001",
        autor: "Reclamante Exemplo",
        reu: "Reclamada Exemplo",
      },
    });
    const faixa = screen.getByRole("banner");
    expect(await within(faixa).findByText("Reclamante")).toBeTruthy();
    const rotulos = within(faixa)
      .getAllByRole("term")
      .map((t) => t.textContent);
    expect(rotulos).toEqual([
      "Processo",
      "Reclamante",
      "Reclamada",
      "Data base",
      "Calculado em",
      "Versão das regras",
    ]);
    expect(within(faixa).getByText("0001234-56.2025.8.05.0001")).toBeTruthy();
    expect(within(faixa).getByRole("button", { name: "Baixar PDF" })).toBeTruthy();
    expect(screen.getByText(/Sem processo nem cliente/)).toBeTruthy();
  });

  it("sem número no formulário, mostra o número e o cliente do processo escolhido", async () => {
    abrir({
      ...calculoTrabalhista,
      processoId: "0b8d7c55-0000-4000-8000-0000000000aa",
    });
    const faixa = screen.getByRole("banner");
    expect(await within(faixa).findByText("Cliente Exemplo")).toBeTruthy();
    expect(within(faixa).getByText("0001234-56.2025.8.05.0001")).toBeTruthy();
  });

  it("fonte que é endereço vira link; a que não é fica em texto", () => {
    const r = calculoTrabalhista.resultado;
    const criterios = [
      {
        chave: "a",
        rotulo: "Juros",
        escolha: "Selic",
        fonte: "Lei 14.905/2024 https://www.planalto.gov.br/x",
        padrao: true,
      },
      {
        chave: "b",
        rotulo: "Imputação",
        escolha: "Mais antiga",
        fonte: "CC 355",
        padrao: false,
      },
    ];
    abrir({ ...calculoTrabalhista, resultado: { ...r, criterios } });
    const link = screen.getByRole("link", { name: "planalto.gov.br" });
    expect(link.getAttribute("href")).toBe("https://www.planalto.gov.br/x");
    expect(link.className).toContain("text-quente-texto");
    expect(screen.getByText("CC 355")).toBeTruthy();
    expect(screen.getByText("não é o padrão")).toBeTruthy();
    expect(
      screen.getAllByRole("columnheader", {
        name: /^(Critério|Escolha|Fonte)$/,
      }),
    ).toHaveLength(3);
  });
});
