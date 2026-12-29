import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import type { ReactElement } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaAgenda } from "@/features/agenda/mocks";
import { IdentidadeDoEscritorio } from "@/features/agente/componentes/identidade-do-escritorio";
import { CaixaDeEntrada } from "@/features/caixa-de-entrada";
import { criarHandlersDaCaixa } from "@/features/caixa-de-entrada/mocks";
import { PainelDaTarefa } from "@/features/clicknm/componentes/painel/painel-da-tarefa";
import { STATUS, TAREFA, espaco, ficha } from "@/features/clicknm/teste/dados";
import { semTempo } from "@/features/clicknm/teste/tempo";
import { DadosDoPix } from "@/features/financeiro/componentes/dados-do-pix";
import { PaginaDoFormulario } from "@/features/formulario-publico";
import { LimiteDeVoz } from "@/features/gastos-da-ia/limite-de-voz";
import { EditorDaMinuta } from "@/features/minutonm/editor";
import { TelaDoRoteiro } from "@/features/minutonm/componentes/tela-do-roteiro";
import { TelaDeProducao } from "@/features/producao-juridica";
import {
  criarHandlersDaProducao,
  documentoDeExemplo,
} from "@/features/producao-juridica/mocks/handlers";

// a tela tinha dado, a pessoa escreveu e a internet falhou por um instante: o texto fica
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "6f0c6c1e-0000-4000-8000-000000000001";
const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const doc = documentoDeExemplo();
const minuta = {
  id: ID,
  contatoId: ID,
  titulo: "Contestação (exemplo)",
  instrucao: "exemplo",
  documentoIds: [],
  estado: "pronta",
  versaoAtual: 1,
  conteudo: {
    type: "doc",
    content: [{ type: "paragraph", content: [{ type: "text", text: "Exemplo." }] }],
  },
  criadaEm: "2026-10-25T13:00:00Z",
  atualizadaEm: "2026-10-25T13:00:00Z",
};

interface Tela {
  nome: string;
  tela: ReactElement;
  api: RequestHandler[];
  campo: () => Promise<HTMLElement>;
}

const json = (caminho: string, corpo: object) =>
  http.get(`*/v1${caminho}`, () => HttpResponse.json(corpo));

const TELAS: Tela[] = [
  {
    nome: "formulário público",
    tela: <PaginaDoFormulario token="tk" />,
    api: [
      json("/publico/formulario/:token", {
        nome: "Pedido de exemplo",
        textoBotao: "Enviar",
        perguntas: [{ id: "nome", tipo: "texto_curto", titulo: "Seu nome", obrigatoria: true }],
      }),
    ],
    campo: () => screen.findByLabelText(/Seu nome/),
  },
  {
    nome: "conversa da caixa de entrada",
    tela: (
      <CaixaDeEntrada
        filtros={{ aba: "minhas", conversa: "c-beatriz" }}
        euId={eu.id}
        euNome={eu.nome}
        admin={false}
        aoMudar={() => {}}
      />
    ),
    api: [...criarHandlersDaCaixa({ eu }), ...criarHandlersDaAgenda()],
    campo: () => screen.findByRole("textbox", { name: "Mensagem" }),
  },
  {
    nome: "peça da Produção Jurídica",
    tela: <TelaDeProducao origem={{ documento: doc.id }} />,
    api: criarHandlersDaProducao({ documentos: [doc] }),
    campo: () => screen.findByLabelText("Conteúdo do documento"),
  },
  {
    nome: "roteiro da minuta",
    tela: <TelaDoRoteiro minutaId={ID} />,
    api: [
      json("/minutas/:id/roteiro", {
        versao: 1,
        itens: [{ id: "i1", tipo: "topico", titulo: "Dos fatos" }],
      }),
    ],
    campo: () => screen.findByDisplayValue("Dos fatos"),
  },
  {
    nome: "identidade do escritório",
    tela: <IdentidadeDoEscritorio admin />,
    api: [json("/identidade-escritorio", { versoes: [] })],
    campo: () => screen.findByLabelText("Identidade do escritório"),
  },
  {
    nome: "tarefa do ClickNM",
    tela: <PainelDaTarefa tarefaId={TAREFA} aoAbrirTarefa={() => {}} aoFechar={() => {}} />,
    api: [
      ...semTempo,
      json("/eu", { ...eu, papel: "atendente" }),
      json("/usuarios", { itens: [{ ...eu, papel: "atendente" }] }),
      json("/clicknm/arvore", { espacos: [espaco()] }),
      json("/clicknm/espacos/:id/tags", { itens: [] }),
      json("/clicknm/tipos-tarefa", { itens: [] }),
      json("/clicknm/listas/:id/campos", { itens: [] }),
      json("/clicknm/listas/:id/status", {
        herdado: true,
        donoTipo: "espaco",
        donoId: ID,
        itens: STATUS,
      }),
      json("/clicknm/listas/:id/tarefas", {
        status: { herdado: true, donoTipo: "espaco", donoId: ID, itens: STATUS },
        tarefas: [],
        temMais: false,
      }),
      json("/clicknm/tarefas/:id", ficha()),
    ],
    campo: () => screen.findByDisplayValue("Tarefa de exemplo"),
  },
  {
    nome: "dados do PIX",
    tela: <DadosDoPix admin />,
    api: [
      json("/financeiro/config", {
        escritorioNome: "Exemplo",
        pixTipo: null,
        pixChave: null,
        pixFavorecido: null,
        pixBanco: null,
        modeloCobranca: null,
        modeloPadrao: "Olá {nome}",
        atualizadoEm: null,
      }),
    ],
    campo: async () => {
      fireEvent.click(screen.getByRole("button", { name: "Dados do PIX" }));
      return screen.findByDisplayValue("Exemplo");
    },
  },
  {
    nome: "limite de voz do Caco",
    tela: <LimiteDeVoz />,
    api: [json("/caco/voz/limite", { limiteCentavos: 500, gastoHojeCentavos: 0 })],
    campo: () => screen.findByLabelText(/Limite diário de voz/),
  },
];

function montar(tela: ReactElement, api: RequestHandler[]) {
  servidor.use(...api);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{tela}</QueryClientProvider>);
  const cair = async () => {
    servidor.use(http.get("*", () => HttpResponse.error()));
    await act(() => queryClient.refetchQueries());
  };
  const voltar = () => {
    servidor.resetHandlers();
    servidor.use(...api);
  };
  return { cair, voltar };
}

const AVISO = /Não foi possível atualizar/;

describe("falha curta de internet com a tela aberta", () => {
  it.each(TELAS)(
    "$nome: o texto fica e o aviso deixa tentar de novo",
    async ({ tela, api, campo }) => {
      const { cair, voltar } = montar(tela, api);
      const alvo = await campo();
      fireEvent.change(alvo, { target: { value: "O que a pessoa escreveu" } });
      await cair();
      await screen.findAllByRole("alert");
      expect(screen.queryByDisplayValue("O que a pessoa escreveu")).toBe(alvo);
      expect(screen.getAllByText(AVISO).length).toBeGreaterThan(0);
      voltar();
      for (const botao of screen.getAllByRole("button", { name: "Tentar de novo" }))
        fireEvent.click(botao);
      await waitFor(() => expect(screen.queryByText(AVISO)).toBeNull());
      expect(screen.getByDisplayValue("O que a pessoa escreveu")).toBe(alvo);
    },
  );

  it("minuta: o texto do editor fica", async () => {
    const { cair } = montar(<EditorDaMinuta minutaId={ID} />, [
      json("/minutas/:id/conversa", { minutaId: ID, mensagens: [], respondendo: false }),
      json("/minutas/:id/alteracoes", { itens: [] }),
      json("/minutas/:id", minuta),
      http.get("*/v1/timbrado", () => new HttpResponse(null, { status: 404 })),
    ]);
    await screen.findByText("Contestação (exemplo)");
    const folha = document.querySelector(".ProseMirror");
    folha?.querySelector("p")?.append(" Escrito agora.");
    await screen.findByText("Alterações não salvas");
    await cair();
    await screen.findByRole("alert");
    expect(document.querySelector(".ProseMirror")).toBe(folha);
    expect(folha?.textContent).toContain("Escrito agora.");
    expect(screen.getByText(AVISO)).toBeTruthy();
  });

  it("sem dado nenhum, o erro ocupa a tela", async () => {
    montar(<PaginaDoFormulario token="tk" />, [http.get("*", () => HttpResponse.error())]);
    expect(await screen.findByText(/Não foi possível abrir o formulário/)).toBeTruthy();
    expect(screen.queryByText(AVISO)).toBeNull();
  });
});
