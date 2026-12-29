import { delay, http, HttpResponse } from "msw";

import type { Aprovacao, Parecido, Proposta } from "../api/propostas";

// exemplo com cara de exemplo: só o modo mock e os testes usam
export const PROPOSTAS_DE_EXEMPLO: Proposta[] = [
  {
    id: "00000000-0000-4000-8000-000000000011",
    pergunta: "Exemplo: quais documentos pedir na admissão?",
    respostaDada: "Exemplo: não encontrei.",
    respostaSugerida: "Exemplo: RG e CPF.",
    autores: ["Pessoa de Exemplo"],
    estado: "proposta",
    criadaEm: "2026-10-22T10:00:00Z",
  },
];

const PARECIDOS_DE_EXEMPLO: Parecido[] = [
  {
    fonte: "Correções do Caco",
    pergunta: "Exemplo: o que o novato traz?",
    conteudo: "Exemplo: só o RG.",
    situacao: "oficial",
  },
];

const espera = (p: Proposta) => p.estado === "proposta" || p.estado === "vencida";

export function criarHandlersDasPropostas(
  propostas: Proposta[] = PROPOSTAS_DE_EXEMPLO,
  latencia = 0,
) {
  let lista = propostas.map((p) => ({ ...p }));
  const decidir = (id: unknown, mudanca: Partial<Proposta>) => {
    lista = lista.map((p) =>
      p.id === id
        ? { ...p, ...mudanca, decididaPor: "Direção", decididaEm: new Date().toISOString() }
        : p,
    );
    return new HttpResponse(null, { status: 204 });
  };
  return [
    http.get("*/v1/conhecimento/propostas", async ({ request }) => {
      await delay(latencia);
      const historico = new URL(request.url).searchParams.get("historico") === "true";
      return HttpResponse.json({ itens: lista.filter((p) => espera(p) !== historico) });
    }),
    http.get("*/v1/conhecimento/propostas/:id/parecidos", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: PARECIDOS_DE_EXEMPLO });
    }),
    http.post("*/v1/conhecimento/propostas/:id/aprovar", async ({ params, request }) => {
      await delay(latencia);
      const corpo = (await request.json()) as Aprovacao;
      return decidir(params.id, {
        estado: "aprovada",
        resposta: corpo.resposta,
        valeAte: corpo.valeAte,
      });
    }),
    http.post("*/v1/conhecimento/propostas/:id/recusar", async ({ params, request }) => {
      await delay(latencia);
      const { motivo } = (await request.json()) as { motivo: string };
      return decidir(params.id, { estado: "recusada", motivo });
    }),
  ];
}
