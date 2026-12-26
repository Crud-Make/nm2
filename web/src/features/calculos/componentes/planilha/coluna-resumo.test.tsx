import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Calculo } from "../../api/planilha";
import { ColunaResumo } from "./coluna-resumo";
import { catalogoTrabalhista } from "./dados-de-teste-trabalhista";
import { calculoTrabalhista } from "./resultado-de-teste-trabalhista";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

type Estado = { calculo?: Calculo | null; calculando?: boolean; erro?: string | null };

function montar(e: Estado, pdf: () => Response = () => new HttpResponse("x")) {
  const pedidos: string[] = [];
  servidor.use(
    http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogoTrabalhista)),
    http.get("*/v1/calculos/:id/arquivo", ({ request }) => {
      pedidos.push(new URL(request.url).searchParams.get("formato") ?? "");
      return pdf();
    }),
  );
  const aoRefazer = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <ColunaResumo
        calculo={e.calculo ?? null}
        calculando={e.calculando ?? false}
        erro={e.erro ?? null}
        aoRefazer={aoRefazer}
      />
    </QueryClientProvider>,
  );
  return { pedidos, aoRefazer };
}

describe("Coluna Resumo e prévia do PDF", () => {
  it("antes de calcular explica o que aparece ali, sem botões", () => {
    montar({});
    expect(screen.getByRole("heading", { name: "Resumo e prévia do PDF" })).toBeTruthy();
    expect(screen.getByText(/Ao calcular, aqui aparecem o total/)).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("calculando mostra o esqueleto no formato real", () => {
    montar({ calculando: true });
    expect(screen.getByRole("status", { name: "Calculando" })).toBeTruthy();
  });

  it("mostra o erro de abrir do histórico", () => {
    montar({ erro: "Este cálculo não foi encontrado; pode ser de outro escritório." });
    expect(screen.getByRole("alert").textContent).toMatch(/não foi encontrado/);
  });

  it("total, até três parciais, avisos uma vez e a prévia do PDF gravado", async () => {
    const { pedidos } = montar({ calculo: calculoTrabalhista });
    const resumo = screen.getByRole("region", { name: "Resumo do cálculo" });
    expect(within(resumo).getByText("R$ 15.216,74")).toBeTruthy();
    expect(
      within(resumo)
        .getAllByRole("term")
        .map((t) => t.textContent),
    ).toEqual(["Dias de aviso", "Data projetada"]);
    expect(within(resumo).getAllByText(/^Em conferência/)).toHaveLength(1);
    // o arquivo de teste não é PDF: a miniatura cai no link para abrir o PDF
    expect(await screen.findByText(/Clique para ver o PDF/)).toBeTruthy();
    expect(pedidos).toEqual(["pdf"]);
  });

  it("PDF fora do ar (503): a prévia diz o motivo e o Word continua", async () => {
    montar({ calculo: calculoTrabalhista }, () =>
      HttpResponse.json({ status: 503, title: "x" }, { status: 503 }),
    );
    expect(await screen.findByText(/Prévia indisponível/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Baixar Word" })).toBeTruthy();
  });

  it("sem processo nem cliente, anexar fica desabilitado com o motivo", () => {
    montar({ calculo: calculoTrabalhista });
    const anexar = screen.getByRole<HTMLButtonElement>("button", {
      name: "Anexar à pasta do cliente",
    });
    expect(anexar.disabled).toBe(true);
    expect(screen.getByText(/Sem processo nem cliente/)).toBeTruthy();
  });

  it("anexar manda o PDF com a Idempotency-Key e mostra o nome", async () => {
    let corpo: unknown = null;
    let chave: string | null = null;
    servidor.use(
      http.post("*/v1/calculos/:id/anexar", async ({ request }) => {
        chave = request.headers.get("Idempotency-Key");
        corpo = await request.json();
        return HttpResponse.json({ anexoClienteId: "a", nome: "Cálculo.pdf" }, { status: 201 });
      }),
    );
    montar({
      calculo: { ...calculoTrabalhista, clienteId: "0b8d7c55-0000-4000-8000-0000000000cc" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Anexar à pasta do cliente" }));
    expect(await screen.findByText("Cálculo.pdf")).toBeTruthy();
    expect(corpo).toEqual({ formato: "pdf" });
    expect(chave).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("Ver memória completa abre o resultado inteiro e Refazer chama a planilha", async () => {
    const { aoRefazer } = montar({ calculo: calculoTrabalhista });
    fireEvent.click(screen.getByRole("button", { name: "Ver memória completa" }));
    const janela = screen.getByRole("dialog", { name: "Memória completa do cálculo" });
    expect(
      within(janela).getByRole("heading", { name: "Rescisão e verbas — exemplo" }),
    ).toBeTruthy();
    expect(within(janela).getByRole("heading", { name: "Rescisórias" })).toBeTruthy();
    expect(within(janela).getByRole("heading", { name: "Critérios adotados" })).toBeTruthy();
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Refazer" }));
    expect(aoRefazer).toHaveBeenCalledOnce();
  });
});
