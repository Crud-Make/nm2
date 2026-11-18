import { delay, http, HttpResponse } from "msw";

import type { NovaResposta, RespostaRapida } from "../api/respostas";

interface Opcoes {
  respostas?: RespostaRapida[];
  latencia?: number;
}

type Edicao = Partial<Pick<RespostaRapida, "titulo" | "texto" | "atalho">>;

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

// exemplo do modo mock, com cara de exemplo
export const respostasDeExemplo: RespostaRapida[] = [
  {
    id: "0199a1f0-0000-7000-8000-0000000005a1",
    titulo: "Exemplo: documentos pedidos",
    texto: "Olá {{primeiro_nome}}, para seguir preciso de RG, CPF e comprovante de residência.",
    atalho: "docs",
    compartilhada: true,
    criadaEm: "2026-11-18T12:00:00Z",
    atualizadaEm: "2026-11-18T12:00:00Z",
  },
];

function atalhoRepetido(lista: RespostaRapida[], atalho: string | undefined, id?: string) {
  const alvo = atalho?.toLowerCase();
  return alvo !== undefined && lista.some((r) => r.id !== id && r.atalho?.toLowerCase() === alvo);
}

export function criarHandlersDeRespostasRapidas({
  respostas = respostasDeExemplo,
  latencia = 0,
}: Opcoes = {}) {
  let lista = [...respostas];
  return [
    http.get("*/v1/respostas-rapidas", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: lista });
    }),
    http.post("*/v1/respostas-rapidas", async ({ request }) => {
      await delay(latencia);
      const corpo = (await request.json()) as NovaResposta;
      if (atalhoRepetido(lista, corpo.atalho)) return problema(409, "atalho repetido");
      const agora = new Date().toISOString();
      const nova = { ...corpo, compartilhada: corpo.compartilhada === true };
      const criada = { ...nova, id: crypto.randomUUID(), criadaEm: agora, atualizadaEm: agora };
      lista = [criada, ...lista];
      return HttpResponse.json(criada, { status: 201 });
    }),
    http.patch("*/v1/respostas-rapidas/:id", async ({ params, request }) => {
      await delay(latencia);
      const atual = lista.find((r) => r.id === params.id);
      if (atual === undefined) return problema(404, "resposta nao encontrada");
      const edicao = (await request.json()) as Edicao;
      if (atalhoRepetido(lista, edicao.atalho, atual.id)) return problema(409, "atalho repetido");
      const editada = { ...atual, ...edicao, atualizadaEm: new Date().toISOString() };
      lista = [editada, ...lista.filter((r) => r.id !== atual.id)];
      return HttpResponse.json(editada);
    }),
    http.delete("*/v1/respostas-rapidas/:id", async ({ params }) => {
      await delay(latencia);
      if (!lista.some((r) => r.id === params.id)) return problema(404, "resposta nao encontrada");
      lista = lista.filter((r) => r.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}
