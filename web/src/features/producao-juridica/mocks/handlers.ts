import { http, HttpResponse } from "msw";

import type { NormaLegislacao, RespostaLegislacao } from "../api/legislacao";
import type { DocumentoProducao, ModeloProducao } from "../api/tipos";

const AGORA = "2026-10-30T12:00:00Z";

export function modeloDeExemplo(extra: Partial<ModeloProducao> = {}): ModeloProducao {
  return {
    id: "00000000-0000-4000-8000-000000000001",
    tipo: "peticao",
    area: "Previdenciário",
    categoria: "Petições iniciais",
    nome: "Modelo de exemplo",
    descricao: "Descrição de exemplo",
    conteudo: "Eu, {{cliente_nome}}, ...",
    favorito: false,
    autor: { id: "00000000-0000-4000-8000-0000000000aa", nome: "Pessoa de exemplo" },
    criadoEm: AGORA,
    atualizadoEm: AGORA,
    ...extra,
  };
}

export function documentoDeExemplo(extra: Partial<DocumentoProducao> = {}): DocumentoProducao {
  return {
    id: "00000000-0000-4000-8000-000000000d01",
    modeloId: "00000000-0000-4000-8000-000000000001",
    tipo: "peticao",
    nome: "Documento de exemplo",
    conteudo: "Eu, [cliente_nome], ...",
    status: "rascunho",
    versao: 1,
    criadoEm: AGORA,
    atualizadoEm: AGORA,
    ...extra,
  };
}

export const NORMA_DE_EXEMPLO: NormaLegislacao = {
  id: "00000000-0000-4000-8000-000000000e01",
  apelido: "CC",
  nomeOficial: "Código Civil",
  artigos: 2046,
  trechosComEmbedding: 2046,
  carregadaEm: AGORA,
};

interface Opcoes {
  modelos?: ModeloProducao[];
  documentos?: DocumentoProducao[];
  normas?: NormaLegislacao[];
  resposta?: RespostaLegislacao;
}

// estado em memória: favoritar e salvar mudam o que a próxima leitura devolve
export function criarHandlersDaProducao({
  modelos = [modeloDeExemplo()],
  documentos = [],
  normas = [NORMA_DE_EXEMPLO],
  resposta = { encontrouArtigos: false, artigos: [] },
}: Opcoes = {}) {
  const lista = [...modelos];
  const docs = [...documentos];
  return [
    http.get("*/v1/modelos-producao/marcadores", () =>
      HttpResponse.json({ itens: [{ chave: "cliente_nome", descricao: "Nome do cliente" }] }),
    ),
    http.get("*/v1/modelos-producao", ({ request }) => {
      const tipo = new URL(request.url).searchParams.get("tipo");
      return HttpResponse.json({ itens: lista.filter((m) => m.tipo === tipo) });
    }),
    http.put("*/v1/modelos-producao/:id/favorito", ({ params }) => {
      const m = lista.find((x) => x.id === params.id);
      if (m) m.favorito = true;
      return new HttpResponse(null, { status: 204 });
    }),
    http.get("*/v1/documentos-producao", () =>
      HttpResponse.json({ itens: docs.map((d) => ({ ...d, conteudo: "" })) }),
    ),
    http.get("*/v1/documentos-producao/:id", ({ params }) => {
      const d = docs.find((x) => x.id === params.id);
      return d ? HttpResponse.json(d) : HttpResponse.json({ status: 404 }, { status: 404 });
    }),
    http.get("*/v1/clientes", () =>
      HttpResponse.json({ itens: [], total: 0, pagina: 1, porPagina: 50 }),
    ),
    http.get("*/v1/processos", () => HttpResponse.json({ itens: [] })),
    http.get("*/v1/legislacao/normas", () => HttpResponse.json({ itens: normas })),
    http.post("*/v1/legislacao/perguntas", () => HttpResponse.json(resposta)),
  ];
}
