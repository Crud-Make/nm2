import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { CartaoFunil } from "../api/funil";
import { TelaDoFunil } from "./tela-do-funil";

const DIA = 86_400_000;
const LEAD = "11111111-1111-4111-8111-111111111111";
const QUAL = "22222222-2222-4222-8222-222222222222";
const AGUARDA = "33333333-3333-4333-8333-333333333333";
const DIAG = "44444444-4444-4444-8444-444444444444";
const FECHA = "55555555-5555-4555-8555-555555555555";
const MARIA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1";
const PEDRO = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2";
const JOAO = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa3";
const SEM_NOME = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa4";
const CONVERSA = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb1";

const ETAPAS = [
  etapa(LEAD, "lead_novo", "Lead novo", 0),
  etapa(QUAL, "qualificacao", "Qualificação", 1),
  etapa(AGUARDA, "aguardando_documento", "Aguardando documento", 2),
  etapa(DIAG, "diagnostico_proposta", "Diagnóstico / proposta", 3),
  etapa(FECHA, "fechamento", "Fechamento", 4),
];

interface Pedido {
  de: string;
  para: string;
  chave: string | null;
}

// a triagem fica acima do quadro; aqui ela vem vazia (os casos dela estão em triagem-de-contatos.test.tsx)
const servidor = setupServer(
  http.get("*/v1/funil/triagem", () => HttpResponse.json({ itens: [], total: 0 })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function etapa(id: string, chave: string, rotulo: string, ordem: number) {
  return { id, chave, rotulo, descricao: rotulo, ordem, ativa: true, propria: false };
}

function ha(dias: number) {
  return new Date(Date.now() - dias * DIA).toISOString();
}

function cartoesDeExemplo(): CartaoFunil[] {
  return [
    {
      contatoId: MARIA,
      conversaId: CONVERSA,
      nome: "Maria Exemplo",
      telefone: "5500000000001",
      responsavel: { id: "cccccccc-cccc-4ccc-8ccc-ccccccccccc1", nome: "Ana Lima" },
      etapaId: LEAD,
      etapaDesde: ha(8.2),
    },
    {
      contatoId: PEDRO,
      nome: "Pedro Exemplo",
      telefone: "5500000000002",
      etapaId: LEAD,
      etapaDesde: ha(0.1),
    },
    {
      contatoId: JOAO,
      nome: "João Exemplo",
      telefone: "5500000000003",
      etapaId: QUAL,
      etapaDesde: ha(1.2),
    },
    {
      contatoId: SEM_NOME,
      nome: "",
      telefone: "5500000000004",
      etapaId: FECHA,
      etapaDesde: ha(10.2),
    },
  ];
}

function filtrar(cartoes: CartaoFunil[], busca: string | null) {
  if (busca === null || busca === "") return cartoes;
  const termo = busca.toLowerCase();
  return cartoes.filter(
    (cartao) => cartao.nome.toLowerCase().includes(termo) || cartao.telefone.includes(termo),
  );
}

function colunasDe(cartoes: CartaoFunil[], busca: string | null) {
  return ETAPAS.map((item) => {
    const daEtapa = cartoes.filter((cartao) => cartao.etapaId === item.id);
    return { etapa: item, total: daEtapa.length, cartoes: filtrar(daEtapa, busca) };
  });
}

function lerCorpo(valor: unknown): { de: string; para: string } | undefined {
  if (typeof valor !== "object" || valor === null || !("de" in valor) || !("para" in valor)) {
    return undefined;
  }
  const de: unknown = Reflect.get(valor, "de");
  const para: unknown = Reflect.get(valor, "para");
  if (typeof de !== "string" || typeof para !== "string") return undefined;
  return { de, para };
}

function problema(status: number, title: string) {
  return HttpResponse.json({ status, title }, { status });
}

function criarApi() {
  const cartoes = cartoesDeExemplo();
  const pedidos: Pedido[] = [];
  let conflito = false;
  const handlers: RequestHandler[] = [
    http.get("*/v1/funil", ({ request }) => {
      const busca = new URL(request.url).searchParams.get("busca");
      return HttpResponse.json({ colunas: colunasDe(cartoes, busca), perdidos: [] });
    }),
    http.post("*/v1/contatos/:id/etapa-funil", async ({ params, request }) => {
      const corpo = lerCorpo(await request.json());
      if (corpo === undefined) return problema(400, "corpo inválido");
      pedidos.push({ ...corpo, chave: request.headers.get("Idempotency-Key") });
      return aplicar(
        cartoes,
        params.id,
        corpo,
        () => conflito,
        () => {
          conflito = false;
        },
      );
    }),
  ];
  return {
    handlers,
    pedidos,
    forcarConflito: () => {
      conflito = true;
    },
  };
}

function aplicar(
  cartoes: CartaoFunil[],
  id: string | readonly string[] | undefined,
  corpo: { de: string; para: string },
  conflito: () => boolean,
  limpar: () => void,
) {
  const contatoId = typeof id === "string" ? id : "";
  const cartao = cartoes.find((item) => item.contatoId === contatoId);
  if (cartao === undefined) return problema(404, "não achei");
  if (conflito()) {
    limpar();
    cartao.etapaId = FECHA;
    return problema(409, "conflito");
  }
  if (cartao.etapaId !== corpo.de) return problema(409, "conflito");
  cartao.etapaId = corpo.para;
  cartao.etapaDesde = new Date().toISOString();
  return HttpResponse.json({
    contatoId: cartao.contatoId,
    etapaId: cartao.etapaId,
    etapaDesde: cartao.etapaDesde,
  });
}

function SemTemplate() {
  return null;
}

function montar(contatoAberto?: string) {
  const aoVer = vi.fn();
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoFunil
        contatoAberto={contatoAberto}
        aoVerConversa={aoVer}
        template={SemTemplate}
        ligacoes={() => null}
        reunioes={() => null}
      />
    </QueryClientProvider>,
  );
  return aoVer;
}

describe("quadro do funil", () => {
  it("?contato= do Bom dia abre a ficha do contato", async () => {
    servidor.use(...criarApi().handlers);
    montar(MARIA);
    expect(await screen.findByRole("tablist", { name: "Abas da ficha" })).toBeTruthy();
  });


  it("mostra colunas, iniciais, dias e o total sem filtrar a faixa", async () => {
    servidor.use(...criarApi().handlers);
    montar();
    const lead = within(await screen.findByRole("region", { name: "Lead novo" }));
    expect(lead.getByText("2")).toBeTruthy();
    expect(lead.getByText("ME")).toBeTruthy();
    expect(lead.getByText("8d").className).toContain("text-atencao");
    expect(lead.getByText("· Ana")).toBeTruthy();
    expect(lead.getByText("hoje")).toBeTruthy();
    const fechamento = within(screen.getByRole("region", { name: "Fechamento" }));
    expect(fechamento.getByText("?")).toBeTruthy();
    expect(fechamento.getByText("5500000000004")).toBeTruthy();
    expect(fechamento.getByText("10d").className).not.toContain("text-atencao");
    expect(screen.getByTitle("Lead novo: 2").style.backgroundColor).toBe("var(--funil-1)");
    expect(screen.getByTitle("Fechamento: 1").style.backgroundColor).toBe("var(--funil-5)");
    expect(
      within(screen.getByRole("region", { name: "Aguardando documento" })).getByText("Vazio"),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Não é lead" })).toBeNull();
    expect(screen.queryByRole("menuitem", { name: "Abrir ficha" })).toBeNull();
  });

  it("a busca filtra os cartões e mantém o total da coluna", async () => {
    servidor.use(...criarApi().handlers);
    montar();
    await screen.findByText("Pedro Exemplo");
    fireEvent.change(screen.getByRole("textbox", { name: "Buscar contato" }), {
      target: { value: "maria" },
    });
    await waitFor(() => expect(screen.queryByText("Pedro Exemplo")).toBeNull());
    expect(screen.getByText("Maria Exemplo")).toBeTruthy();
    expect(within(screen.getByRole("region", { name: "Lead novo" })).getByText("2")).toBeTruthy();
    expect(screen.getByTitle("Lead novo: 2")).toBeTruthy();
  });

  it("busca pelo telefone", async () => {
    servidor.use(...criarApi().handlers);
    montar();
    await screen.findByText("João Exemplo");
    fireEvent.change(screen.getByRole("textbox", { name: "Buscar contato" }), {
      target: { value: "0004" },
    });
    await waitFor(() => expect(screen.queryByText("João Exemplo")).toBeNull());
    expect(screen.getByText("5500000000004")).toBeTruthy();
  });
});

describe("mover no funil", () => {
  it("mover pelo menu grava de e para, avisa e desfaz", async () => {
    const api = criarApi();
    servidor.use(...api.handlers);
    montar();
    await screen.findByText("Maria Exemplo");
    fireEvent.click(screen.getByRole("button", { name: "Ações de Maria Exemplo" }));
    expect(screen.queryByRole("menuitem", { name: "Lead novo" })).toBeNull();
    fireEvent.click(screen.getByRole("menuitem", { name: "Qualificação" }));
    expect(await screen.findByText("Movido para Qualificação")).toBeTruthy();
    expect(api.pedidos[0]).toMatchObject({ de: LEAD, para: QUAL });
    expect(api.pedidos[0]?.chave).toMatch(/^[0-9a-f-]{36}$/i);
    const qualificacao = within(await screen.findByRole("region", { name: "Qualificação" }));
    expect(qualificacao.getByText("Maria Exemplo")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Desfazer" }));
    await waitFor(() =>
      expect(
        within(screen.getByRole("region", { name: "Lead novo" })).getByText("Maria Exemplo"),
      ).toBeTruthy(),
    );
    expect(api.pedidos[1]).toMatchObject({ de: QUAL, para: LEAD });
  });

  it("arrastar para outra coluna move e soltar na mesma não grava", async () => {
    const api = criarApi();
    servidor.use(...api.handlers);
    montar();
    const maria = await screen.findByRole("article", { name: "Maria Exemplo" });
    fireEvent.dragStart(maria);
    fireEvent.drop(screen.getByRole("region", { name: "Lead novo" }));
    expect(api.pedidos).toHaveLength(0);
    fireEvent.dragStart(maria);
    const destino = screen.getByRole("region", { name: "Aguardando documento" });
    fireEvent.dragOver(destino);
    expect(within(destino).getByText("Solte aqui")).toBeTruthy();
    fireEvent.drop(destino);
    expect(await screen.findByText("Movido para Aguardando documento")).toBeTruthy();
    expect(api.pedidos[0]).toMatchObject({ de: LEAD, para: AGUARDA });
  });

  it("409 avisa que o contato já mudou e o quadro relê", async () => {
    const api = criarApi();
    api.forcarConflito();
    servidor.use(...api.handlers);
    montar();
    await screen.findByText("Maria Exemplo");
    fireEvent.click(screen.getByRole("button", { name: "Ações de Maria Exemplo" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Qualificação" }));
    expect(await screen.findByText("Este contato já mudou de etapa")).toBeTruthy();
    const fechamento = within(await screen.findByRole("region", { name: "Fechamento" }));
    expect(fechamento.getByText("Maria Exemplo")).toBeTruthy();
  });

  it("erro ao mover mostra o motivo", async () => {
    servidor.use(
      http.get("*/v1/funil", () =>
        HttpResponse.json({ colunas: colunasDe(cartoesDeExemplo(), null), perdidos: [] }),
      ),
      http.post("*/v1/contatos/:id/etapa-funil", () => problema(422, "etapa desligada")),
    );
    montar();
    await screen.findByText("Maria Exemplo");
    fireEvent.click(screen.getByRole("button", { name: "Ações de Maria Exemplo" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Qualificação" }));
    expect(await screen.findByText("Não foi possível mover: etapa desligada")).toBeTruthy();
    expect(
      within(screen.getByRole("region", { name: "Lead novo" })).getByText("Maria Exemplo"),
    ).toBeTruthy();
  });
});

describe("conversa e estados", () => {
  it("ver conversa só existe quando há conversa", async () => {
    servidor.use(...criarApi().handlers);
    const aoVer = montar();
    await screen.findByText("Maria Exemplo");
    expect(screen.queryByRole("button", { name: "Ver conversa de João Exemplo" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Ver conversa de Maria Exemplo" }));
    expect(aoVer).toHaveBeenCalledWith(CONVERSA);
  });

  it("carregando, erro e funil sem etapa", async () => {
    let liberar = () => {};
    const porta = new Promise<void>((resolve) => {
      liberar = resolve;
    });
    servidor.use(
      http.get("*/v1/funil", async () => {
        await porta;
        return HttpResponse.json({ colunas: colunasDe(cartoesDeExemplo(), null), perdidos: [] });
      }),
    );
    montar();
    expect(screen.getByRole("status", { name: "Carregando o funil" })).toBeTruthy();
    liberar();
    expect(await screen.findByText("Maria Exemplo")).toBeTruthy();
  });

  it("falha ao carregar oferece tentar de novo", async () => {
    servidor.use(http.get("*/v1/funil", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível carregar o funil",
    );
    servidor.use(...criarApi().handlers);
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Maria Exemplo")).toBeTruthy();
  });

  it("sem etapa ligada avisa em vez de quadro em branco", async () => {
    servidor.use(http.get("*/v1/funil", () => HttpResponse.json({ colunas: [], perdidos: [] })));
    montar();
    expect(await screen.findByText("Nenhuma etapa ligada no funil.")).toBeTruthy();
  });
});

describe("painel do contato no funil", () => {
  it("clicar no cartão abre o painel; mover pela sugestão grava e fecha", async () => {
    const api = criarApi();
    const parecer = {
      estado: "pronto",
      conversaId: CONVERSA,
      parecer: {
        ...{ resumo: "Exemplo.", emQuePe: "", oQueFalta: "", pontosDeAtencao: [], dicas: [] },
        etapaSugerida: { etapaId: QUAL, chave: "qualificacao", rotulo: "Qualificação", porque: "" },
        ...{ mensagemSugerida: "", quandoFalar: "agora", limitacao: "" },
      },
    };
    servidor.use(
      ...api.handlers,
      http.get("*/v1/contatos/:id/parecer", () => HttpResponse.json(parecer)),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Abrir painel de Maria Exemplo" }));
    const painel = within(screen.getByRole("dialog", { name: "Ficha de Maria Exemplo" }));
    expect(painel.getByText("Lead novo")).toBeTruthy();
    fireEvent.click(await painel.findByRole("button", { name: "Mover para Qualificação" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(await screen.findByText("Movido para Qualificação")).toBeTruthy();
    expect(api.pedidos[0]).toMatchObject({ de: LEAD, para: QUAL });
  });
});
