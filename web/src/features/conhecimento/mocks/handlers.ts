import { delay, http, HttpResponse } from "msw";

import type { Edicao, Material } from "../api/conhecimento";
import { criarHandlersDasPropostas } from "./propostas";

interface Opcoes {
  materiais?: Material[];
  latencia?: number;
}

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

const agora = () => new Date().toISOString();

// exemplo com cara de exemplo: só o modo mock e os testes usam
export const MATERIAIS_DE_EXEMPLO: Material[] = [
  {
    id: "00000000-0000-4000-8000-000000000001",
    nome: "Exemplo: FAQ do escritório",
    tipo: "faq",
    estado: "pronta",
    trechos: 12,
    indexadaEm: "2026-10-20T13:30:00Z",
    criadaEm: "2026-10-20T13:29:00Z",
    atualizadaEm: "2026-10-20T13:30:00Z",
    restritaDirecao: false,
    areas: [],
    situacao: "oficial",
  },
  {
    id: "00000000-0000-4000-8000-000000000002",
    nome: "Exemplo: tabela escaneada",
    tipo: "documento",
    estado: "sem_texto",
    motivo: "O PDF só tem imagem. Envie a versão com texto selecionável.",
    nomeArquivo: "exemplo.pdf",
    criadaEm: "2026-10-21T10:00:00Z",
    atualizadaEm: "2026-10-21T10:00:00Z",
    restritaDirecao: false,
    areas: [],
    situacao: "nao_validada",
  },
];

function nomeDe(corpo: unknown): string {
  return typeof corpo === "object" &&
    corpo !== null &&
    "nome" in corpo &&
    typeof corpo.nome === "string"
    ? corpo.nome
    : "";
}

interface Base {
  lista: Material[];
}

const repetido = (base: Base, nome: string) =>
  base.lista.some((m) => m.nome === nome && m.estado !== "arquivada");

function novo(nome: string, tipo: Material["tipo"], nomeArquivo?: string): Material {
  return {
    id: crypto.randomUUID(),
    nome,
    tipo,
    estado: "indexando",
    nomeArquivo,
    criadaEm: agora(),
    atualizadaEm: agora(),
    restritaDirecao: false,
    areas: [],
    situacao: tipo === "faq" ? "oficial" : "nao_validada",
  };
}

function tipoDe(corpo: unknown): Material["tipo"] {
  return typeof corpo === "object" && corpo !== null && "tipo" in corpo && corpo.tipo === "faq"
    ? "faq"
    : "documento";
}

// material novo fica pronto na leitura seguinte da lista
function handlersDaLista(base: Base, latencia: number) {
  return [
    http.get("*/v1/conhecimento/fontes", async () => {
      await delay(latencia);
      const resposta = {
        itens: base.lista.filter((m) => m.estado !== "arquivada"),
      };
      base.lista = base.lista.map((m) =>
        m.estado === "indexando" ? { ...m, estado: "pronta", trechos: 3, indexadaEm: agora() } : m,
      );
      return HttpResponse.json(resposta);
    }),
    http.post("*/v1/conhecimento/fontes", async ({ request }) => {
      await delay(latencia);
      const corpo: unknown = await request.json();
      const nome = nomeDe(corpo);
      if (repetido(base, nome)) return problema(409, "Já existe um material com este nome.");
      const criado = novo(nome, tipoDe(corpo));
      base.lista = [criado, ...base.lista];
      return HttpResponse.json(criado, { status: 201 });
    }),
    http.post("*/v1/conhecimento/fontes/arquivo", async ({ request }) => {
      await delay(latencia);
      const dados = await request.formData();
      const nome = String(dados.get("nome") ?? "");
      const arquivo = dados.get("arquivo");
      if (repetido(base, nome)) return problema(409, "Já existe um material com este nome.");
      const criado = novo(nome, "documento", arquivo instanceof File ? arquivo.name : undefined);
      base.lista = [criado, ...base.lista];
      return HttpResponse.json(criado, { status: 201 });
    }),
  ];
}

function handlersDoMaterial(base: Base, latencia: number) {
  return [
    http.patch("*/v1/conhecimento/fontes/:id", async ({ params, request }) => {
      await delay(latencia);
      const alvo = base.lista.find((m) => m.id === params.id);
      if (alvo === undefined) return problema(404, "material não encontrado");
      const corpo = (await request.json()) as Edicao;
      if (corpo.situacao !== undefined) {
        const marca = corpo.situacao === "automatica" ? undefined : corpo.situacao;
        alvo.situacaoMarcada = marca;
        alvo.situacao = marca ?? (alvo.tipo === "faq" ? "oficial" : "nao_validada");
        alvo.valeAte = corpo.valeAte;
        return HttpResponse.json(alvo);
      }
      if (corpo.nome !== undefined) alvo.nome = corpo.nome;
      alvo.estado = "indexando";
      return HttpResponse.json(alvo);
    }),
    http.delete("*/v1/conhecimento/fontes/:id", async ({ params }) => {
      await delay(latencia);
      base.lista = base.lista.map((m) => (m.id === params.id ? { ...m, estado: "arquivada" } : m));
      return new HttpResponse(null, { status: 204 });
    }),
    http.post("*/v1/conhecimento/fontes/:id/reindexar", async ({ params }) => {
      await delay(latencia);
      const alvo = base.lista.find((m) => m.id === params.id);
      if (alvo === undefined) return problema(404, "material não encontrado");
      alvo.estado = "indexando";
      alvo.motivo = undefined;
      return HttpResponse.json(alvo, { status: 202 });
    }),
  ];
}

function handlerDaBusca(latencia: number) {
  return http.post("*/v1/conhecimento/busca", async () => {
    await delay(latencia);
    const trecho = {
      conteudo: "Exemplo de trecho: RG, CPF e comprovante de residência.",
      nota: 0.82,
      fonte: "Exemplo: FAQ do escritório",
    };
    return HttpResponse.json({
      itens: [trecho],
      limiar: 0.4,
      melhorNota: 0.82,
    });
  });
}

// cada chamada cria o próprio estado: testes não vazam um para o outro
export function criarHandlersDoConhecimento({
  materiais = MATERIAIS_DE_EXEMPLO,
  latencia = 0,
}: Opcoes = {}) {
  const base: Base = { lista: materiais.map((m) => ({ ...m })) };
  return [
    ...handlersDaLista(base, latencia),
    ...handlersDoMaterial(base, latencia),
    handlerDaBusca(latencia),
    ...criarHandlersDasPropostas(undefined, latencia),
  ];
}
