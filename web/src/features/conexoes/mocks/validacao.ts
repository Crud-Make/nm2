import { http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

type ValidacaoFragmentos = components["schemas"]["ValidacaoFragmentos"];
type RaioXTarefa = components["schemas"]["RaioXTarefa"];

// spec 091: exemplo de validação do acervo com um problema de cada tipo comum
export const validacaoDeExemplo: ValidacaoFragmentos = {
  fontesConferidas: 3,
  fontesOk: 1,
  fontesPuladas: 1,
  trechos: 42,
  trechosComTarefa: 37,
  problemas: {
    id_de_outra_tarefa: 2,
    titulo_diferente: 1,
    duplicado: 1,
    aguardando_refragmentar: 1,
  },
  fontes: [
    {
      nome: "Drive · exemplo-1.md",
      trechos: 20,
      tarefasNoOriginal: 6,
      tarefasComFragmento: 6,
      problemas: { id_de_outra_tarefa: 2, titulo_diferente: 1 },
    },
    {
      nome: "Drive · exemplo-2.md",
      trechos: 12,
      tarefasNoOriginal: 4,
      tarefasComFragmento: 4,
      problemas: {},
    },
    {
      nome: "Drive · exemplo-3.md",
      trechos: 10,
      tarefasNoOriginal: 3,
      tarefasComFragmento: 3,
      problemas: { duplicado: 1, aguardando_refragmentar: 1 },
    },
  ],
  exemplos: [
    {
      fonte: "Drive · exemplo-1.md",
      parte: 4,
      tarefa: "86exemplo1",
      tipo: "id_de_outra_tarefa",
      idsEstranhos: ["86exemplo2"],
      ultimaLinha: "ID: 86exemplo2",
    },
    {
      fonte: "Drive · exemplo-1.md",
      parte: 7,
      tarefa: "86exemplo3",
      tipo: "titulo_diferente",
      tituloEsperado: "Tarefa de exemplo 3",
      tituloNoTrecho: "Tarefa de exemplo três",
    },
    {
      fonte: "Drive · exemplo-3.md",
      parte: 2,
      tarefa: "86exemplo4",
      tipo: "duplicado",
      outrasFontes: ["Drive · exemplo-1.md"],
    },
  ],
  parcial: false,
  duplicidades: {
    tarefasEmVariasFontes: 1,
    trechosRepetidos: 1,
    exemplos: [
      {
        tarefa: "86exemplo4",
        fontes: ["Drive · exemplo-1.md", "Drive · exemplo-3.md"],
        trechos: 2,
      },
    ],
  },
  titulos: { conferidos: 13, diferentes: 1, semTarefaNoNM: 2 },
};

export const raioXDeExemplo: RaioXTarefa = {
  tarefa: "86exemplo1",
  tarefaNoNM: {
    id: "0199a1f0-0000-7000-8000-0000000000c1",
    titulo: "Tarefa de exemplo 1",
    link: "/tarefas?aberto=0199a1f0-0000-7000-8000-0000000000c1",
  },
  fontes: 1,
  trechos: [
    {
      fonteId: "0199a1f0-0000-7000-8000-0000000000d1",
      fonte: "Drive · exemplo-1.md",
      parte: 3,
      titulo: "Tarefa de exemplo 1",
      caracteres: 1480,
      primeiraLinha: "Descrição de exemplo",
      ultimaLinha: "Comentário de exemplo",
      idsCitados: [],
    },
    {
      fonteId: "0199a1f0-0000-7000-8000-0000000000d1",
      fonte: "Drive · exemplo-1.md",
      parte: 4,
      titulo: "Tarefa de exemplo 1",
      caracteres: 620,
      primeiraLinha: "Continuação de exemplo",
      ultimaLinha: "ID: 86exemplo2",
      idsCitados: ["86exemplo2"],
    },
  ],
  mencoes: [{ fonte: "Drive · exemplo-2.md", parte: 1, tarefa: "86exemplo5" }],
  problemas: [
    {
      fonte: "Drive · exemplo-1.md",
      parte: 4,
      tarefa: "86exemplo1",
      tipo: "id_de_outra_tarefa",
      idsEstranhos: ["86exemplo2"],
      ultimaLinha: "ID: 86exemplo2",
    },
  ],
};

// ID que não existe no acervo: listas vazias, como o contrato descreve
const semTrechos = (tarefa: string): RaioXTarefa => ({
  tarefa,
  fontes: 0,
  trechos: [],
  mencoes: [],
  problemas: [],
});

// rotas da prova no backend (spec 091), usadas no teste e no modo mock
export function criarHandlersDaValidacao() {
  return [
    http.get("*/v1/conhecimento/validacao", () => HttpResponse.json(validacaoDeExemplo)),
    http.get("*/v1/conhecimento/tarefas/:tarefa", ({ params }) => {
      const tarefa = typeof params.tarefa === "string" ? params.tarefa : "";
      return HttpResponse.json(
        tarefa === raioXDeExemplo.tarefa ? raioXDeExemplo : semTrechos(tarefa),
      );
    }),
  ];
}
