import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PastaDaCarteira } from "../api/clientes";
import { campoDoErro } from "./nova-pasta";
import { paginasVisiveis } from "./paginacao";
import { TelaDaControladoria } from "./tela-da-controladoria";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ANA = { id: "00000000-0000-4000-8000-000000000001", nome: "Ana Exemplo" };

function exemplo(n: number, extra: Partial<PastaDaCarteira> = {}): PastaDaCarteira {
  return {
    id: `00000000-0000-4000-8000-0000000001${String(n).padStart(2, "0")}`,
    nome: `Cliente Exemplo ${String(n).padStart(2, "0")}`,
    area: "previdenciario",
    status: "falta_documento",
    processos: 0,
    barema: { recebidos: 0, total: 0 },
    ...extra,
  };
}

interface Estado {
  pastas: PastaDaCarteira[];
  consultas: URLSearchParams[];
  chaves: (string | null)[];
}

function handlers(estado: Estado) {
  return [
    http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [{ ...ANA, papel: "atendente" }] })),
    http.get("*/v1/clientes/resumo", () =>
      HttpResponse.json({
        total: estado.pastas.length,
        ativas: estado.pastas.filter((p) => p.status !== "concluido").length,
      }),
    ),
    http.get("*/v1/clientes", ({ request }) => {
      const q = new URL(request.url).searchParams;
      estado.consultas.push(q);
      const pagina = Number(q.get("pagina") ?? "1");
      const filtradas = estado.pastas.filter((p) =>
        q.get("foco") === "ativas" ? p.status !== "concluido" : true,
      );
      return HttpResponse.json({
        itens: filtradas.slice((pagina - 1) * 12, pagina * 12),
        total: filtradas.length,
        pagina,
        porPagina: 12,
      });
    }),
    http.post("*/v1/clientes", async ({ request }) => {
      estado.chaves.push(request.headers.get("Idempotency-Key"));
      const corpo = (await request.json()) as { nome: string; cpfCnpj?: string };
      if (corpo.cpfCnpj === "111") {
        return HttpResponse.json(
          { status: 422, title: "CPF/CNPJ inválido: confira os dígitos" },
          { status: 422 },
        );
      }
      const nova = exemplo(99, { nome: corpo.nome });
      estado.pastas = [nova, ...estado.pastas];
      return HttpResponse.json(nova, { status: 201 });
    }),
    http.delete("*/v1/clientes/:id", ({ params }) => {
      estado.pastas = estado.pastas.filter((p) => p.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}

function montar(pastas: PastaDaCarteira[], admin = true, extra: HttpHandler[] = []) {
  const estado: Estado = { pastas, consultas: [], chaves: [] };
  servidor.use(...extra, ...handlers(estado));
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDaControladoria admin={admin} aoAbrir={() => undefined} />
    </QueryClientProvider>,
  );
  return estado;
}

describe("lista da Controladoria", () => {
  it("mostra a linha com status, área, CPF, processos e responsáveis; documentos ainda indisponíveis", async () => {
    montar([
      exemplo(1, { cpfCnpj: "52998224725", processos: 2, advogado: ANA, status: "concluido" }),
    ]);
    const lista = await screen.findByRole("list", { name: "Pastas" });
    expect(within(lista).getByText("Cliente Exemplo 01")).toBeTruthy();
    expect(within(lista).getByLabelText(/^Status de Cliente Exemplo 01: Concluído\./)).toBeTruthy();
    expect(within(lista).getByText("Previdenciário")).toBeTruthy();
    expect(within(lista).getByText("529.982.247-25")).toBeTruthy();
    expect(within(lista).getByTitle("Processos").textContent).toBe("2");
    expect(within(lista).getByTitle("Advogado: Ana Exemplo").textContent).toBe("AE");
    expect(within(lista).getByTitle("Documentos: ainda não disponível")).toBeTruthy();
  });

  it("status desconhecido aparece como falta documento", async () => {
    const estranho = { ...exemplo(1), status: "sumido" };
    const bruto = () =>
      HttpResponse.json({ itens: [estranho], total: 1, pagina: 1, porPagina: 12 });
    montar([], true, [http.get("*/v1/clientes", bruto)]);
    expect(
      await screen.findByLabelText(/^Status de Cliente Exemplo 01: Falta documento\./),
    ).toBeTruthy();
  });

  it("vazio sem filtro pede a primeira pasta; erro oferece tentar de novo", async () => {
    montar([]);
    expect(await screen.findByText("Cadastre a primeira pasta de cliente")).toBeTruthy();
    servidor.use(
      http.get("*/v1/clientes", () =>
        HttpResponse.json({ status: 500, title: "x" }, { status: 500 }),
      ),
    );
    fireEvent.click(screen.getByRole("button", { name: "Visão em grade" }));
    fireEvent.change(screen.getByLabelText("Pesquisar pastas"), { target: { value: "x" } });
    expect(await screen.findByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });

  it("o número de pastas ativas filtra a lista e o vazio com filtro oferece limpar", async () => {
    const estado = montar([exemplo(1, { status: "concluido" })]);
    fireEvent.click(await screen.findByRole("button", { name: /pastas ativas/ }));
    expect(await screen.findByText("Ajuste os filtros para ver mais resultados")).toBeTruthy();
    expect(estado.consultas.at(-1)?.get("foco")).toBe("ativas");
    fireEvent.click(screen.getByRole("button", { name: "Limpar filtros" }));
    expect(await screen.findByText("Cliente Exemplo 01")).toBeTruthy();
    expect(screen.getByText(/documentos pendentes/).textContent).toContain("—");
  });

  it("pagina de 12 em 12 e o filtro volta à página 1", async () => {
    const estado = montar(Array.from({ length: 14 }, (_, i) => exemplo(i + 1)));
    expect(await screen.findByText("1–12 de 14 pastas")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Próxima página" }));
    expect(await screen.findByText("13–14 de 14 pastas")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Filtros/ }));
    fireEvent.change(screen.getByLabelText("Status"), { target: { value: "em_andamento" } });
    await waitFor(() => expect(estado.consultas.at(-1)?.get("pagina")).toBe("1"));
    expect(estado.consultas.at(-1)?.get("status")).toBe("em_andamento");
    expect(paginasVisiveis(5, 9)).toEqual([1, -1, 4, 5, 6, -1, 9]);
  });
});

describe("nova pasta e apagar", () => {
  it("cria com Idempotency-Key, mostra o 422 no campo e a pasta aparece sem recarregar", async () => {
    const estado = montar([exemplo(1)]);
    fireEvent.click(await screen.findByRole("button", { name: "Nova Pasta" }));
    const form = screen.getByRole("dialog");
    fireEvent.click(within(form).getByRole("button", { name: "Criar pasta" }));
    expect(within(form).getByRole("alert").textContent).toBe("Nome do cliente é obrigatório");
    fireEvent.change(within(form).getByLabelText("Nome completo *"), {
      target: { value: "Maria Nova" },
    });
    fireEvent.change(within(form).getByLabelText("Área jurídica *"), {
      target: { value: "civel" },
    });
    fireEvent.change(within(form).getByLabelText("CPF/CNPJ"), { target: { value: "111" } });
    fireEvent.click(within(form).getByRole("button", { name: "Criar pasta" }));
    expect(await within(form).findByText("CPF/CNPJ inválido: confira os dígitos")).toBeTruthy();
    fireEvent.change(within(form).getByLabelText("CPF/CNPJ"), { target: { value: "" } });
    fireEvent.click(within(form).getByRole("button", { name: "Criar pasta" }));
    expect(await screen.findByText("Maria Nova")).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(estado.chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
    expect(estado.chaves[1]).toBe(estado.chaves[0]);
    expect(campoDoErro("Responsável não é da equipe do escritório")).toBe("responsavel");
  });

  it("apagar pede confirmação e a pasta some da lista", async () => {
    montar([exemplo(1), exemplo(2)]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Ações da pasta de Cliente Exemplo 01" }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Apagar pasta" }));
    const dialogo = screen.getByRole("dialog");
    expect(within(dialogo).getByText("Cliente Exemplo 01")).toBeTruthy();
    fireEvent.click(within(dialogo).getByRole("button", { name: "Apagar pasta" }));
    await waitFor(() => expect(screen.queryByText("Cliente Exemplo 01")).toBeNull());
    expect(screen.getByText("Cliente Exemplo 02")).toBeTruthy();
  });

  it("sem ser admin não vê Nova Pasta nem o menu de apagar", async () => {
    montar([exemplo(1)], false);
    await screen.findByText("Cliente Exemplo 01");
    expect(screen.queryByRole("button", { name: "Nova Pasta" })).toBeNull();
    expect(screen.queryByRole("button", { name: /Ações da pasta/ })).toBeNull();
  });
});
