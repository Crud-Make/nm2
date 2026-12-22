import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { calculoDeExemplo, catalogoDeExemplo } from "./dados-de-teste";
import { TelaDeCalculos } from "../tela-de-calculos";
import { PlanilhaDeCalculo } from "./planilha-de-calculo";
import { abrirMemoria, pdfDeTeste } from "./memoria-de-teste";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const base = [
  http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogoDeExemplo)),
  http.get("*/v1/calculos", () => HttpResponse.json({ itens: [] })),
  pdfDeTeste,
];

function montar(...extras: Parameters<typeof servidor.use>) {
  servidor.use(...extras, ...base);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PlanilhaDeCalculo />
    </QueryClientProvider>,
  );
}

// os recentes ficam no painel "Histórico de cálculos", aberto pelo cabeçalho
function montarInicio(...extras: Parameters<typeof servidor.use>) {
  servidor.use(...extras, ...base);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeCalculos />
    </QueryClientProvider>,
  );
}

async function preencherECalcular() {
  fireEvent.change(await screen.findByLabelText(/^DIB/), { target: { value: "10012022" } });
  fireEvent.change(screen.getByLabelText(/^Data da conta/), { target: { value: "102026" } });
  fireEvent.click(screen.getByRole("button", { name: "Calcular" }));
}

function calculaCom(resposta: () => Response, corpos: unknown[] = []) {
  return http.post("*/v1/calculos", async ({ request }) => {
    corpos.push(await request.json());
    return resposta();
  });
}

describe("PlanilhaDeCalculo, formulário", () => {
  it("monta os campos do catálogo com os padrões e os avisos do tipo", async () => {
    montar();
    expect(await screen.findByRole("heading", { name: "Dados do processo" })).toBeTruthy();
    expect(screen.getByLabelText<HTMLInputElement>(/^RMI/).value).toBe("1.412,00");
    expect(screen.getByLabelText<HTMLInputElement>("Incluir 13º").checked).toBe(true);
    expect(screen.getByText("Res. CJF 990/2026")).toBeTruthy();
    expect(screen.getByLabelText<HTMLInputElement>(/^Valor \(R\$\) \(linha 2\)/).value).toBe(
      "100,00",
    );
    expect(screen.getByText(/ainda sem gabarito oficial/)).toBeTruthy();
    expect(screen.getByText(/o último mês importado é 10\/2026/)).toBeTruthy();
    expect(screen.getByLabelText("Observações")).toBeTruthy();
  });

  it("a condição esconde o campo e o valor dele não vai ao servidor", async () => {
    const corpos: unknown[] = [];
    montar(calculaCom(() => HttpResponse.json(calculoDeExemplo, { status: 201 }), corpos));
    await screen.findByRole("heading", { name: "Dados do processo" });
    expect(screen.queryByLabelText(/^Juros do título/)).toBeNull();
    fireEvent.change(screen.getByLabelText(/^Índice de correção/), { target: { value: "titulo" } });
    expect(screen.getByLabelText<HTMLInputElement>(/^Juros do título/).value).toBe("1");
    fireEvent.change(screen.getByLabelText(/^Índice de correção/), { target: { value: "padrao" } });
    await preencherECalcular();
    await screen.findByText("Total devido");
    expect(corpos[0]).toMatchObject({
      tipo: "previdenciario_atrasados",
      formulario: { dib: "2022-01-10", rmi: "1412.00", dataBase: "2026-10", indice: "padrao" },
    });
    expect(corpos[0]).not.toHaveProperty("formulario.jurosDoTitulo");
  });

  it("422 com campo de lista aparece embaixo do campo da linha", async () => {
    const problema = {
      status: 422,
      title: "inválido",
      campo: "recebidos[1].valor",
      motivo: "Valor acima da RMI.",
    };
    montar(calculaCom(() => HttpResponse.json(problema, { status: 422 })));
    await preencherECalcular();
    const erro = await screen.findByText("Valor acima da RMI.");
    const campo = screen.getByLabelText(/^Valor \(R\$\) \(linha 2\)/);
    expect(campo.getAttribute("aria-describedby")).toBe(erro.id);
    // o foco vai ao campo e o bloco dele fica marcado no cabeçalho
    expect(document.activeElement).toBe(campo);
    const bloco = screen.getByRole("region", { name: "Valores já recebidos" });
    expect(within(bloco).getByText("falta corrigir")).toBeTruthy();
  });

  it("422 com faltando diz o mês que falta e até quando dá para calcular", async () => {
    const problema = {
      status: 422,
      title: "falta",
      faltando: [{ serie: "inpc", meses: ["2026-11"] }],
    };
    montar(calculaCom(() => HttpResponse.json(problema, { status: 422 })));
    await preencherECalcular();
    expect(
      await screen.findByText(
        "Falta INPC de 11/2026; o Banco Central ainda não publicou. Use a data da conta até 10/2026.",
      ),
    ).toBeTruthy();
  });
});

describe("PlanilhaDeCalculo, resultado", () => {
  it("mostra o total em reais, a linha prescrita e os totais da tabela", async () => {
    montar(calculaCom(() => HttpResponse.json(calculoDeExemplo, { status: 201 })));
    await preencherECalcular();
    expect(await screen.findByText("R$ 48.210,37")).toBeTruthy();
    const memoria = await abrirMemoria();
    const prescrita = memoria.getByText("prescrita").closest("tr");
    expect(prescrita?.getAttribute("data-marca")).toBe("prescrita");
    expect(within(prescrita ?? document.body).getByText("jan/2019")).toBeTruthy();
    expect(memoria.getByText("R$ 2.210,00")).toBeTruthy();
    expect(memoria.getByText("fixado pelo título")).toBeTruthy();
  });

  it("baixar chama o arquivo com o formato e o 503 do PDF manda baixar o Word", async () => {
    const formatos: (string | null)[] = [];
    vi.stubGlobal(
      "URL",
      Object.assign(URL, { createObjectURL: () => "blob:x", revokeObjectURL: () => undefined }),
    );
    montar(
      calculaCom(() => HttpResponse.json(calculoDeExemplo, { status: 201 })),
      http.get("*/v1/calculos/:id/arquivo", ({ request }) => {
        const formato = new URL(request.url).searchParams.get("formato");
        formatos.push(formato);
        if (formato === "pdf")
          return HttpResponse.json({ status: 503, title: "x" }, { status: 503 });
        return new HttpResponse("x", {
          headers: { "Content-Disposition": 'attachment; filename="calculo.xlsx"' },
        });
      }),
    );
    await preencherECalcular();
    fireEvent.click(await screen.findByRole("button", { name: "Baixar Excel" }));
    await waitFor(() =>
      expect(screen.getByRole<HTMLButtonElement>("button", { name: "Baixar PDF" }).disabled).toBe(
        false,
      ),
    );
    fireEvent.click(screen.getByRole("button", { name: "Baixar PDF" }));
    expect(await screen.findByText("PDF indisponível agora; baixe o Word.")).toBeTruthy();
    // o primeiro "pdf" é o da prévia; depois os dois botões, na ordem
    expect(formatos.filter((f) => f !== "pdf")).toEqual(["xlsx"]);
    expect(formatos.filter((f) => f === "pdf")).toHaveLength(2);
    expect(formatos.at(-1)).toBe("pdf");
    expect(screen.getByText(/^Prévia indisponível/)).toBeTruthy();
  });

  it("anexar manda a Idempotency-Key e mostra o nome do anexo", async () => {
    let chave: string | null = null;
    let corpo: unknown = null;
    montar(
      calculaCom(() => HttpResponse.json(calculoDeExemplo, { status: 201 })),
      http.post("*/v1/calculos/:id/anexar", async ({ request }) => {
        chave = request.headers.get("Idempotency-Key");
        corpo = await request.json();
        return HttpResponse.json(
          { anexoClienteId: calculoDeExemplo.id, nome: "Cálculo.pdf" },
          { status: 201 },
        );
      }),
    );
    await preencherECalcular();
    fireEvent.click(await screen.findByRole("button", { name: "Anexar à pasta do cliente" }));
    expect(await screen.findByText("Cálculo.pdf")).toBeTruthy();
    expect(corpo).toEqual({ formato: "pdf" });
    expect(chave).toMatch(/^[0-9a-f-]{36}$/);
  });
});

describe("PlanilhaDeCalculo, cálculos recentes", () => {
  it("abre um cálculo recente e refaz com o formulário gravado e o refazId", async () => {
    const corpos: unknown[] = [];
    const resumo = { ...calculoDeExemplo, titulo: "Atrasados — exemplo gravado" };
    montarInicio(
      http.get("*/v1/calculos", () => HttpResponse.json({ itens: [resumo] })),
      http.get(`*/v1/calculos/${calculoDeExemplo.id}`, () => HttpResponse.json(calculoDeExemplo)),
      calculaCom(
        () =>
          HttpResponse.json(
            { ...calculoDeExemplo, id: "0b8d7c55-0000-4000-8000-000000000002" },
            { status: 201 },
          ),
        corpos,
      ),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Histórico de cálculos" }));
    fireEvent.click(await screen.findByRole("button", { name: "Atrasados — exemplo gravado" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(await screen.findByRole("button", { name: "Refazer" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({
      refazId: calculoDeExemplo.id,
      processoId: calculoDeExemplo.processoId,
      formulario: { dib: "2022-01-10", rmi: "1412.00" },
    });
    expect(screen.getByLabelText<HTMLInputElement>(/^DIB/).value).toBe("10/01/2022");
  });
});
