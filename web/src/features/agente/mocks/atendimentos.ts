import { delay, http, HttpResponse } from "msw";

import type { AtendimentoDetalhe, ResumoAtendimentos } from "../api/atendimentos";

interface Opcoes {
  atendimentos?: AtendimentoDetalhe[];
  resumo?: ResumoAtendimentos;
  latencia?: number;
}

const POR_PAGINA = 50;
const CONVERSA_DE_EXEMPLO = "c0000000-0000-4000-8000-000000000001";

// exemplo com cara de exemplo: só o modo mock e os testes usam
export const ATENDIMENTOS_DE_EXEMPLO: AtendimentoDetalhe[] = [
  {
    id: "a0000000-0000-4000-8000-000000000002",
    conversaId: CONVERSA_DE_EXEMPLO,
    contato: "Cliente de exemplo",
    iniciadoEm: "2026-10-24T14:05:00Z",
    terminadoEm: "2026-10-24T14:05:20Z",
    resultado: "passou",
    motivo: "O cliente pediu para falar com o advogado do processo (exemplo)",
    versao: 1,
    vetos: ["promessa_juridica"],
    ferramentas: ["passar_ao_humano"],
    mensagensDoCliente: [
      {
        texto: "Quero falar com o doutor sobre o meu processo (exemplo)",
        tipo: "texto",
        em: "2026-10-24T14:04:50Z",
      },
    ],
    mensagensDoAgente: [],
  },
  {
    id: "a0000000-0000-4000-8000-000000000001",
    conversaId: "c0000000-0000-4000-8000-000000000002",
    contato: "contato removido",
    iniciadoEm: "2026-10-23T10:00:00Z",
    terminadoEm: "2026-10-23T10:00:15Z",
    resultado: "respondeu",
    motivo: "",
    vetos: [],
    ferramentas: ["responder_cliente"],
    mensagensDoCliente: [],
    mensagensDoAgente: [],
  },
];

export const RESUMO_DE_EXEMPLO: ResumoAtendimentos = {
  dias: 30,
  total: 2,
  porResultado: { respondeu: 1, passou: 1, filtrado: 0, falhou: 0 },
  vetos: [{ codigo: "promessa_juridica", vezes: 1 }],
  ferramentas: [
    { nome: "responder_cliente", vezes: 1, falhas: 0 },
    { nome: "passar_ao_humano", vezes: 1, falhas: 0 },
  ],
  // spec 052, cenários 1 e 2: números de exemplo com cara de exemplo, não redondos
  primeiraRespostaMedioSegundos: 42,
  primeiraRespostaMedianaSegundos: 38,
  conhecimentoPctBom: 75,
};

// a lista não leva as mensagens: só o detalhe
const semMensagens = ({
  mensagensDoCliente: _c,
  mensagensDoAgente: _a,
  ...item
}: AtendimentoDetalhe) => item;

export function criarHandlersDosAtendimentos({
  atendimentos = ATENDIMENTOS_DE_EXEMPLO,
  resumo = RESUMO_DE_EXEMPLO,
  latencia = 0,
}: Opcoes = {}) {
  return [
    http.get("*/v1/atendimentos/resumo", async () => {
      await delay(latencia);
      return HttpResponse.json(resumo);
    }),
    http.get("*/v1/atendimentos/:id", async ({ params }) => {
      await delay(latencia);
      const achado = atendimentos.find((a) => a.id === params.id);
      if (achado === undefined)
        return HttpResponse.json(
          { status: 404, title: "Atendimento não encontrado" },
          { status: 404 },
        );
      return HttpResponse.json(achado);
    }),
    http.get("*/v1/atendimentos", async ({ request }) => {
      await delay(latencia);
      const busca = new URL(request.url).searchParams;
      const resultado = busca.get("resultado");
      const conversa = busca.get("conversa");
      const inicio = Number(busca.get("depois") ?? "0");
      const filtrados = atendimentos.filter(
        (a) =>
          (resultado === null || a.resultado === resultado) &&
          (conversa === null || a.conversaId === conversa),
      );
      const fim = inicio + POR_PAGINA;
      return HttpResponse.json({
        itens: filtrados.slice(inicio, fim).map(semMensagens),
        proximo: fim < filtrados.length ? String(fim) : undefined,
      });
    }),
  ];
}
