import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
} from "vitest";

import type { PropostaAgente } from "../../api/agente";
import type { ConversaChat } from "../../api/chat";
import type { MensagemChat } from "../../api/mensagens";
import { ConversaDoAgente } from "./conversa-do-agente";

const EU = "0193a5c0-0000-7000-8000-000000000001";
const ANA = "0193a5c0-0000-7000-8000-000000000002";
const ID = "0193a5c0-0000-7000-8000-000000000030";
const PROPOSTA = "0193a5c0-0000-7000-8000-000000000040";
const TAREFA = "0193a5c0-0000-7000-8000-000000000050";

const CONVERSA: ConversaChat = {
  id: ID,
  tipo: "agente",
  nome: "Agente da equipe",
  publico: false,
  prioridade: "normal",
  arquivada: false,
  silenciado: false,
  admin: true,
  naoLidas: 0,
  criadaEm: "2026-11-17T12:00:00.000Z",
  atualizadaEm: "2026-11-17T12:00:00.000Z",
};

function mensagem(
  parcial: Partial<MensagemChat> & Pick<MensagemChat, "id" | "texto">,
): MensagemChat {
  return {
    conversaId: ID,
    tipo: "texto",
    mencionados: [],
    criadaEm: new Date().toISOString(),
    ...parcial,
  };
}

let mensagens: MensagemChat[] = [];
let proposta: PropostaAgente;
let corpoAceite: unknown;
let statusAceite = 200;
let lidas = 0;
let leiturasDaProposta = 0;

function restaurar() {
  mensagens = [];
  corpoAceite = undefined;
  statusAceite = 200;
  lidas = 0;
  leiturasDaProposta = 0;
  proposta = {
    id: PROPOSTA,
    tipo: "tarefa.criar",
    status: "aberta",
    rascunho: {
      descricao: "Revisar o contrato",
      prazo: "2026-11-20T23:59:00-03:00",
      prioridade: "alta",
    },
    faltando: ["responsavel"],
    criadaEm: "2026-11-17T12:00:00.000Z",
  };
}

const servidor = setupServer(
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({
      itens: [{ id: ANA, nome: "Ana Lima", papel: "atendente" }],
    }),
  ),
  http.post("*/v1/chat/conversas/:id/lida", () => {
    lidas++;
    return new HttpResponse(null, { status: 204 });
  }),
  http.get("*/v1/chat/conversas/:id/mensagens", () =>
    HttpResponse.json({ itens: mensagens }),
  ),
  http.post("*/v1/chat/conversas/:id/mensagens", async ({ request }) => {
    const body = (await request.json()) as { texto?: string };
    const nova = mensagem({
      id: crypto.randomUUID(),
      autorId: EU,
      texto: body.texto ?? "",
    });
    mensagens = [...mensagens, nova];
    return HttpResponse.json(nova, { status: 201 });
  }),
  http.get("*/v1/agente-interno/propostas/:id", () => {
    leiturasDaProposta++;
    return HttpResponse.json(proposta);
  }),
  http.post(
    "*/v1/agente-interno/propostas/:id/aceitar",
    async ({ request }) => {
      corpoAceite = await request.json();
      if (statusAceite !== 200) {
        return HttpResponse.json(
          { title: "Já decidida" },
          { status: statusAceite },
        );
      }
      proposta = { ...proposta, status: "aceita", faltando: [] };
      if (proposta.tipo !== "tarefa.criar") {
        return HttpResponse.json({
          proposta,
          texto: "Reunião marcada para 03/12 às 15h.",
        });
      }
      proposta = { ...proposta, tarefaId: TAREFA };
      return HttpResponse.json({ proposta, tarefa: { id: TAREFA } });
    },
  ),
  http.post("*/v1/agente-interno/propostas/:id/recusar", () => {
    proposta = { ...proposta, status: "recusada" };
    return HttpResponse.json(proposta);
  }),
);

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
beforeEach(restaurar);
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <ConversaDoAgente conversa={CONVERSA} aoVoltar={() => undefined} />
    </QueryClientProvider>,
  );
  return queryClient;
}

function comCartao() {
  mensagens = [
    mensagem({
      id: "m1",
      autorId: EU,
      texto: "Cria uma tarefa pra Ana revisar o contrato",
    }),
    mensagem({
      id: "m2",
      doAgente: true,
      texto: "Montei a tarefa.",
      propostaId: PROPOSTA,
    }),
  ];
}

describe("conversa do agente da equipe", () => {
  it("sem mensagens, abre direto no campo com anexo, sem exemplos", async () => {
    montar();
    expect(await screen.findByLabelText("Mensagem")).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Tenho prazo fatal esta semana?" }),
    ).toBeNull();
    expect(screen.getByRole("button", { name: "Anexar" })).toBeTruthy();
  });

  it("a bolha do agente leva o nome do agente, nunca Colaborador", async () => {
    mensagens = [
      mensagem({ id: "m1", doAgente: true, texto: "Entraram R$ 1.234,56." }),
    ];
    montar();
    expect(await screen.findByText("Entraram R$ 1.234,56.")).toBeTruthy();
    expect(screen.getAllByText("Caco").length).toBeGreaterThan(0);
    expect(screen.queryByText("Colaborador")).toBeNull();
  });

  it("depois de enviar mostra que está respondendo até chegar a resposta", async () => {
    const qc = montar();
    fireEvent.change(await screen.findByLabelText("Mensagem"), {
      target: { value: "Quanto entrou este mês?" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Enviar mensagem" }));
    expect(await screen.findByText("Caco está pensando…")).toBeTruthy();
    const resposta = new Date(Date.now() + 1000).toISOString();
    mensagens = [
      ...mensagens,
      mensagem({
        id: "r1",
        doAgente: true,
        texto: "R$ 10,00",
        criadaEm: resposta,
      }),
    ];
    await qc.invalidateQueries({ queryKey: ["chat"] });
    expect(await screen.findByText("R$ 10,00")).toBeTruthy();
    expect(screen.queryByText("Caco está pensando…")).toBeNull();
  });
});

describe("leitura da conversa do agente", () => {
  it("marca como lida ao abrir e de novo quando a resposta chega com a conversa aberta", async () => {
    mensagens = [mensagem({ id: "m1", autorId: EU, texto: "Quanto entrou?" })];
    const qc = montar();
    expect(await screen.findByText("Quanto entrou?")).toBeTruthy();
    await waitFor(() => expect(lidas).toBe(1));
    mensagens = [
      ...mensagens,
      mensagem({ id: "r1", doAgente: true, texto: "R$ 10,00" }),
    ];
    await qc.invalidateQueries({ queryKey: ["chat"] });
    expect(await screen.findByText("R$ 10,00")).toBeTruthy();
    await waitFor(() => expect(lidas).toBe(2));
  });

  it("o histórico que já existe na abertura não marca de novo", async () => {
    comCartao();
    montar();
    expect(await screen.findByText("Montei a tarefa.")).toBeTruthy();
    await waitFor(() => expect(lidas).toBe(1));
    await new Promise((r) => setTimeout(r, 50));
    expect(lidas).toBe(1);
  });
});

describe("cartão da proposta", () => {
  it("aviso chat.* do SSE não relê a proposta do cartão", async () => {
    comCartao();
    const qc = montar();
    expect(
      await screen.findByRole("button", { name: "Corrigir" }),
    ).toBeTruthy();
    expect(leiturasDaProposta).toBe(1);
    await qc.invalidateQueries({ queryKey: ["chat"] });
    await new Promise((r) => setTimeout(r, 50));
    expect(leiturasDaProposta).toBe(1);
  });

  it("faltando responsável, Criar fica desligado; completo, cria a tarefa", async () => {
    comCartao();
    montar();
    const criar = await screen.findByRole<HTMLButtonElement>("button", {
      name: "Criar",
    });
    expect(screen.getByText("Revisar o contrato")).toBeTruthy();
    expect(screen.getByText("20/11/2026")).toBeTruthy();
    expect(criar.disabled).toBe(true);
    await screen.findByRole("option", { name: "Ana Lima" });
    fireEvent.change(screen.getByLabelText("Responsável"), {
      target: { value: ANA },
    });
    await waitFor(() => expect(criar.disabled).toBe(false));
    fireEvent.click(criar);
    expect(await screen.findByText("Tarefa criada")).toBeTruthy();
    expect(corpoAceite).toEqual({ responsavelId: ANA });
    const link = screen.getByRole<HTMLAnchorElement>("link", {
      name: "Abrir tarefa",
    });
    expect(link.getAttribute("href")).toBe(`/tarefas?aberto=${TAREFA}`);
  });

  it("Corrigir descarta a proposta e volta ao campo da mensagem", async () => {
    comCartao();
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Corrigir" }));
    expect(await screen.findByText("Descartada")).toBeTruthy();
    expect(document.activeElement).toBe(screen.getByLabelText("Mensagem"));
  });

  it("409 no Criar avisa que a proposta já foi decidida", async () => {
    comCartao();
    proposta = { ...proposta, faltando: [] };
    statusAceite = 409;
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Criar" }));
    expect(
      await screen.findByText("Esta proposta já foi decidida ou expirou."),
    ).toBeTruthy();
  });
});

describe("cartão de ação", () => {
  beforeEach(() => {
    comCartao();
    proposta = {
      ...proposta,
      tipo: "agenda.marcar_reuniao",
      resumo: "Marcar reunião com Carlos\nem 03/12 às 15h",
      rascunho: {},
      faltando: [],
    };
  });

  it("mostra o resumo e só Confirmar e Cancelar", async () => {
    montar();
    expect(
      await screen.findByRole("button", { name: "Confirmar" }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Cancelar" })).toBeTruthy();
    expect(screen.getByText(/Marcar reunião com Carlos/).textContent).toContain(
      "\n",
    );
    expect(screen.queryByRole("button", { name: "Criar" })).toBeNull();
  });

  it("Confirmar chama o aceite e mostra o texto", async () => {
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Confirmar" }));
    expect(
      await screen.findByText("Reunião marcada para 03/12 às 15h."),
    ).toBeTruthy();
    expect(corpoAceite).toEqual({});
  });

  it("Cancelar chama o recusar", async () => {
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Cancelar" }));
    expect(await screen.findByText("Cancelada")).toBeTruthy();
  });

  it("403 mostra o título do problema", async () => {
    statusAceite = 403;
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Confirmar" }));
    expect(await screen.findByText("Já decidida")).toBeTruthy();
  });
});
