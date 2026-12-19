import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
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

import type { PastaDaCarteira } from "../api/clientes";
import { dataRelativa } from "./marcas-da-pasta";
import { campoDoErro } from "./nova-pasta";
import { paginasVisiveis } from "./paginacao";
import { TelaDaControladoria } from "./tela-da-controladoria";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ANA = { id: "00000000-0000-4000-8000-000000000001", nome: "Ana Exemplo" };

function exemplo(
  n: number,
  extra: Partial<PastaDaCarteira> = {},
): PastaDaCarteira {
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
  status: string[];
}

function handlers(estado: Estado) {
  return [
    http.get("*/v1/grupos-clientes", () => HttpResponse.json({ itens: [] })),
    http.get("*/v1/usuarios", () =>
      HttpResponse.json({ itens: [{ ...ANA, papel: "atendente" }] }),
    ),
    http.get("*/v1/clientes/resumo", () =>
      HttpResponse.json({
        total: estado.pastas.length,
        ativas: estado.pastas.filter((p) => p.status !== "concluido").length,
        documentosPendentes: 7,
        audienciaMarcada: 1,
        prazosFatais: 2,
        finalizadasSemana: 5,
        finalizadasSemanaPassada: 3,
        pastasComDocumentoPendente: 4,
        precisamAtencao: 6,
        atencaoPrazos: 2,
        atencaoPendencias: 4,
      }),
    ),
    http.get("*/v1/clientes", ({ request }) => {
      const q = new URL(request.url).searchParams;
      estado.consultas.push(q);
      const pagina = Number(q.get("pagina") ?? "1");
      const foco = q.get("foco");
      const filtradas = estado.pastas.filter((p) => {
        if (foco === "finalizadas") return p.status === "concluido";
        if (foco === "documentos") return p.barema.recebidos < p.barema.total;
        return true;
      });
      return HttpResponse.json({
        itens: filtradas.slice((pagina - 1) * 12, pagina * 12),
        total: filtradas.length,
        pagina,
        porPagina: 12,
      });
    }),
    http.post("*/v1/clientes", async ({ request }) => {
      estado.chaves.push(request.headers.get("Idempotency-Key"));
      const corpo = (await request.json()) as {
        nome: string;
        cpfCnpj?: string;
      };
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
    http.patch("*/v1/clientes/:id", async ({ params, request }) => {
      const corpo = (await request.json()) as {
        status: PastaDaCarteira["status"];
      };
      estado.status.push(corpo.status);
      estado.pastas = estado.pastas.map((p) =>
        p.id === params.id ? { ...p, status: corpo.status } : p,
      );
      return HttpResponse.json({
        id: params.id,
        nome: "x",
        area: "civel",
        status: corpo.status,
      });
    }),
    http.delete("*/v1/clientes/:id", ({ params }) => {
      estado.pastas = estado.pastas.filter((p) => p.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}

function montar(
  pastas: PastaDaCarteira[],
  admin = true,
  extra: HttpHandler[] = [],
  aoAbrir: (id: string) => void = () => undefined,
) {
  const estado: Estado = { pastas, consultas: [], chaves: [], status: [] };
  servidor.use(...extra, ...handlers(estado));
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDaControladoria
        caco={null}
        usuarioId="u1"
        admin={admin}
        aoAbrir={aoAbrir}
      />
    </QueryClientProvider>,
  );
  return estado;
}

describe("lista da Controladoria", () => {
  it("mostra a linha com status, área, CPF, processos, responsáveis, sinais e documentos", async () => {
    montar([
      exemplo(1, {
        cpfCnpj: "52998224725",
        processos: 2,
        advogado: ANA,
        status: "concluido",
      }),
    ]);
    const lista = await screen.findByRole("list", { name: "Pastas" });
    expect(within(lista).getByText("Cliente Exemplo 01")).toBeTruthy();
    expect(
      within(lista).getByLabelText(
        /^Status de Cliente Exemplo 01: Concluído\./,
      ),
    ).toBeTruthy();
    expect(within(lista).getByText("Previdenciário")).toBeTruthy();
    expect(within(lista).getByText("529.982.247-25")).toBeTruthy();
    expect(within(lista).getByTitle("Processos").textContent).toBe("2");
    expect(within(lista).getByTitle("Advogado: Ana Exemplo").textContent).toBe(
      "AE",
    );
    expect(
      within(lista).getByTitle("Nenhum barema atribuído a esta pasta"),
    ).toBeTruthy();
  });

  it("chip de documentos, sinais de audiência e prazo, e a linha inteira abre a pasta", async () => {
    const aoAbrir = vi.fn();
    const pasta = exemplo(1, {
      barema: { recebidos: 3, total: 5 },
      audienciaMarcada: true,
      prazoFatal: true,
    });
    montar(
      [pasta, exemplo(2, { barema: { recebidos: 4, total: 4 } })],
      false,
      [],
      aoAbrir,
    );
    const lista = await screen.findByRole("list", { name: "Pastas" });
    expect(
      within(lista).getByTitle("2 de 5 documentos faltando").textContent,
    ).toBe("2/5");
    expect(within(lista).getByTitle("Documentação completa").textContent).toBe(
      "ok",
    );
    expect(within(lista).getByText("Audiência marcada")).toBeTruthy();
    expect(within(lista).getByText("Prazo fatal em aberto")).toBeTruthy();
    fireEvent.click(within(lista).getAllByRole("listitem")[0] ?? lista);
    expect(aoAbrir).toHaveBeenCalledWith(pasta.id);
  });
});

describe("linha, status e números do topo (spec 071)", () => {
  it("data relativa em hoje, ontem e dd/mm/aaaa no fuso do escritório", () => {
    const agora = new Date("2026-12-14T18:00:00Z");
    expect(dataRelativa("2026-12-14T17:32:00Z", agora)).toBe("Hoje, 14:32");
    expect(dataRelativa("2026-12-13T12:05:00Z", agora)).toBe("Ontem, 09:05");
    expect(dataRelativa("2026-11-02T12:00:00Z", agora)).toBe("02/11/2026");
  });

  it("troca o status pelo menu agrupado e desfaz voltando ao anterior", async () => {
    const estado = montar([exemplo(1)]);
    fireEvent.click(
      await screen.findByLabelText(/^Status de Cliente Exemplo 01/),
    );
    const grupo = screen.getByRole("group", { name: "Em andamento" });
    expect(within(grupo).getByText("Pronto para protocolo")).toBeTruthy();
    fireEvent.click(
      within(grupo).getByRole("button", { name: /Em andamento/ }),
    );
    expect(
      await screen.findByText("Cliente Exemplo 01: Em andamento"),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Desfazer" }));
    await waitFor(() =>
      expect(estado.status).toEqual(["em_andamento", "falta_documento"]),
    );
  });

  it("status desconhecido aparece como falta documento", async () => {
    const estranho = { ...exemplo(1), status: "sumido" };
    const bruto = () =>
      HttpResponse.json({
        itens: [estranho],
        total: 1,
        pagina: 1,
        porPagina: 12,
      });
    montar([], true, [http.get("*/v1/clientes", bruto)]);
    expect(
      await screen.findByLabelText(
        /^Status de Cliente Exemplo 01: Falta documento\./,
      ),
    ).toBeTruthy();
  });

  it("vazio sem filtro pede a primeira pasta; erro oferece tentar de novo", async () => {
    montar([]);
    expect(
      await screen.findByText("Cadastre o primeiro cliente"),
    ).toBeTruthy();
    expect(screen.getByText("Nenhum cliente ainda")).toBeTruthy();
    servidor.use(
      http.get("*/v1/clientes", () =>
        HttpResponse.json({ status: 500, title: "x" }, { status: 500 }),
      ),
    );
    fireEvent.change(screen.getByLabelText("Pesquisar pastas"), {
      target: { value: "x" },
    });
    expect(
      await screen.findByRole("button", { name: "Tentar de novo" }),
    ).toBeTruthy();
  });

  it("os cinco números antigos saem; os três cartões mostram o resumo", async () => {
    montar([exemplo(1)]);
    const finalizadas = await screen.findByRole("button", {
      name: /Finalizadas na semana/,
    });
    expect(finalizadas.textContent).toContain("5");
    expect(finalizadas.textContent).toContain("Semana passada: 3");
    const documentos = screen.getByRole("button", {
      name: /Pendentes de documento/,
    });
    expect(documentos.textContent).toContain("4");
    expect(documentos.textContent).toContain("7 documentos faltando");
    const atencao = screen.getByRole("button", { name: /Precisam de atenção/ });
    expect(atencao.textContent).toContain("6");
    expect(atencao.textContent).toContain("2 prazos fatais · 4 pendências");
    for (const antigo of [
      "pastas ativas",
      "documentos pendentes",
      "com audiência marcada",
      "clientes",
    ])
      expect(screen.queryByText(antigo)).toBeNull();
  });

  it("resumo fora do ar: cartões com — e a lista segue", async () => {
    montar([exemplo(1)], true, [
      http.get("*/v1/clientes/resumo", () =>
        HttpResponse.json({ status: 500, title: "x" }, { status: 500 }),
      ),
    ]);
    expect(await screen.findByText("Cliente Exemplo 01")).toBeTruthy();
    const cartao = await screen.findByRole("button", {
      name: /Finalizadas na semana/,
    });
    expect(cartao.textContent).toContain("—");
  });

  it("clicar no cartão filtra pelo foco, mostra Ver todas e volta a todas", async () => {
    const estado = montar([exemplo(1, { status: "concluido" }), exemplo(2)]);
    const cartao = await screen.findByRole("button", {
      name: /Finalizadas na semana/,
    });
    fireEvent.click(cartao);
    await waitFor(() =>
      expect(estado.consultas.at(-1)?.get("foco")).toBe("finalizadas"),
    );
    expect(cartao.getAttribute("aria-pressed")).toBe("true");
    await waitFor(() =>
      expect(
        screen.getByRole("heading", { level: 2, name: /Finalizadas na semana/ })
          .textContent,
      ).toBe("Finalizadas na semana · 1 pasta"),
    );
    fireEvent.click(
      screen.getByRole("button", { name: /Precisam de atenção/ }),
    );
    await waitFor(() =>
      expect(estado.consultas.at(-1)?.get("foco")).toBe("atencao"),
    );
    fireEvent.click(
      screen.getByRole("button", { name: /Pendentes de documento/ }),
    );
    await waitFor(() =>
      expect(estado.consultas.at(-1)?.get("foco")).toBe("documentos"),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Ver todas" }));
    await waitFor(() =>
      expect(estado.consultas.at(-1)?.get("foco")).toBeNull(),
    );
    expect(screen.queryByRole("button", { name: "Ver todas" })).toBeNull();
  });

  it("trocar a ordem para Mais recentes envia ordem=criacao", async () => {
    const estado = montar([exemplo(1)]);
    await screen.findByText("Cliente Exemplo 01");
    expect(estado.consultas.at(-1)?.get("ordem")).toBeNull();
    fireEvent.change(screen.getByLabelText("Ordem"), {
      target: { value: "criacao" },
    });
    await waitFor(() =>
      expect(estado.consultas.at(-1)?.get("ordem")).toBe("criacao"),
    );
  });

  it("o filtro de área mostra a contagem da lista carregada", async () => {
    montar([exemplo(1), exemplo(2), exemplo(3, { area: "civel" })]);
    await screen.findByText("Cliente Exemplo 01");
    fireEvent.click(screen.getByRole("button", { name: /Filtros/ }));
    expect(
      await screen.findByRole("option", { name: "Todas as áreas (3)" }),
    ).toBeTruthy();
  });

  it("pagina de 12 em 12 e o filtro volta à página 1", async () => {
    const estado = montar(Array.from({ length: 14 }, (_, i) => exemplo(i + 1)));
    expect(await screen.findByText("1–12 de 14 clientes")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Próxima página" }));
    expect(await screen.findByText("13–14 de 14 clientes")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Filtros/ }));
    fireEvent.change(screen.getByLabelText("Status"), {
      target: { value: "em_andamento" },
    });
    await waitFor(() =>
      expect(estado.consultas.at(-1)?.get("pagina")).toBe("1"),
    );
    expect(estado.consultas.at(-1)?.get("status")).toBe("em_andamento");
    expect(paginasVisiveis(5, 9)).toEqual([1, -1, 4, 5, 6, -1, 9]);
  });
});

describe("nova pasta e apagar", () => {
  it("cria com Idempotency-Key, mostra o 422 no campo e abre a pasta nova", async () => {
    const aoAbrir = vi.fn();
    const estado = montar([exemplo(1)], true, [], aoAbrir);
    fireEvent.click(await screen.findByRole("button", { name: "Novo cliente" }));
    const form = screen.getByRole("dialog");
    fireEvent.click(within(form).getByRole("button", { name: "Cadastrar cliente" }));
    expect(within(form).getByRole("alert").textContent).toBe(
      "Nome do cliente é obrigatório",
    );
    fireEvent.change(within(form).getByLabelText("Nome completo *"), {
      target: { value: "Maria Nova" },
    });
    fireEvent.change(within(form).getByLabelText("Área jurídica *"), {
      target: { value: "civel" },
    });
    fireEvent.change(within(form).getByLabelText("CPF/CNPJ"), {
      target: { value: "111" },
    });
    fireEvent.click(within(form).getByRole("button", { name: "Cadastrar cliente" }));
    expect(
      await within(form).findByText("CPF/CNPJ inválido: confira os dígitos"),
    ).toBeTruthy();
    fireEvent.change(within(form).getByLabelText("CPF/CNPJ"), {
      target: { value: "" },
    });
    fireEvent.click(within(form).getByRole("button", { name: "Cadastrar cliente" }));
    await waitFor(() => expect(aoAbrir).toHaveBeenCalledWith(exemplo(99).id));
    expect(estado.chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
    expect(estado.chaves[1]).toBe(estado.chaves[0]);
    expect(campoDoErro("Responsável não é da equipe do escritório")).toBe(
      "responsavel",
    );
  });

  it("arquivar pede confirmação e a pasta some da lista", async () => {
    montar([exemplo(1), exemplo(2)]);
    fireEvent.click(
      await screen.findByRole("button", {
        name: "Ações da pasta de Cliente Exemplo 01",
      }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Arquivar" }));
    const dialogo = screen.getByRole("dialog");
    expect(within(dialogo).getByText("Cliente Exemplo 01")).toBeTruthy();
    fireEvent.click(
      within(dialogo).getByRole("button", { name: "Arquivar pasta" }),
    );
    await waitFor(() =>
      expect(screen.queryByText("Cliente Exemplo 01")).toBeNull(),
    );
    expect(screen.getByText("Cliente Exemplo 02")).toBeTruthy();
  });

  it("sem ser admin não vê Nova Pasta nem Apagar, mas o menu abre a pasta", async () => {
    const aoAbrir = vi.fn();
    montar([exemplo(1)], false, [], aoAbrir);
    await screen.findByText("Cliente Exemplo 01");
    expect(screen.queryByRole("button", { name: "Novo cliente" })).toBeNull();
    fireEvent.click(
      screen.getByRole("button", {
        name: "Ações da pasta de Cliente Exemplo 01",
      }),
    );
    expect(screen.queryByRole("button", { name: "Arquivar" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Abrir pasta" }));
    expect(aoAbrir).toHaveBeenCalledTimes(1);
  });
});
