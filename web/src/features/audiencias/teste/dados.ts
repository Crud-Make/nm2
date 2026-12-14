import { http, HttpResponse } from "msw";

import type { ContatoTestemunha, Testemunha } from "../api/testemunhas";
import type { AudienciaDaLista, AudienciaDetalhe } from "../rotulos";

// exemplos dos testes; nomes com cara de exemplo (rules/telas.md)
export const audienciaDeExemplo: AudienciaDaLista = {
  id: "0192b6a0-0000-7000-8000-000000000001",
  cliente: { id: "0192b6a0-0000-7000-8000-0000000000c1", nome: "Cliente Exemplo" },
  numeroProcesso: "0001234-56.2026.5.05.0001",
  tipo: "conciliacao",
  dataHora: "2026-11-10T17:00:00Z",
  status: "agendada",
  advogado: { id: "0192b6a0-0000-7000-8000-0000000000a1", nome: "Advogada Exemplo" },
  preparo: 40,
  semaforo: { cor: "laranja", rotulo: "Atenção" },
  clienteCiente: false,
  testemunhasPendentes: 0,
};

export const detalheDeExemplo: AudienciaDetalhe = {
  ...audienciaDeExemplo,
  acordo: {
    possuiProposta: null,
    clienteAutorizaNegociacao: null,
    valorMinimo: null,
    valorMaximo: null,
    observacoes: null,
  },
  posAudiencia: {
    resultado: null,
    houveAcordo: null,
    proximaProvidencia: null,
    prazoProximaProvidencia: null,
    observacoes: null,
  },
  barema: [
    {
      id: "0192b6a0-0000-7000-8000-0000000000b1",
      categoria: "geral",
      rotulo: "Cliente ciente da audiência",
      ordem: 1,
      status: "pendente",
    },
    {
      id: "0192b6a0-0000-7000-8000-0000000000b2",
      categoria: "geral",
      rotulo: "Processo revisado",
      ordem: 2,
      status: "concluido",
      responsavel: { id: "u1", nome: "Advogada Exemplo" },
      concluidoEm: "2026-11-01T13:00:00Z",
    },
    {
      id: "0192b6a0-0000-7000-8000-0000000000b3",
      categoria: "conciliacao",
      rotulo: "Proposta de acordo verificada",
      ordem: 3,
      status: "pendente",
    },
  ],
};

export const resumoDeExemplo = {
  hoje: 1,
  proximas: 4,
  emPreparacao: 3,
  comPendencias: 2,
  semClienteConfirmado: 1,
  comTestemunhasPendentes: 0,
  preparacaoConcluida: 1,
};

const tiposDeExemplo = ["conciliacao", "una"].map((chave, i) => ({
  id: `00000000-0000-4000-8000-00000000000${i}`,
  tipo: "tipo_audiencia",
  chave,
  rotulo: chave === "una" ? "Una" : "Conciliação",
  ordem: i + 1,
  ativa: true,
  propria: false,
}));

export function handlersBasicos(itens: AudienciaDaLista[] = [audienciaDeExemplo]) {
  return [
    http.get("*/v1/audiencias/resumo", () => HttpResponse.json(resumoDeExemplo)),
    http.get("*/v1/listas/tipo_audiencia", () => HttpResponse.json(tiposDeExemplo)),
    http.get("*/v1/audiencias", () =>
      HttpResponse.json({ itens, total: itens.length, pagina: 1, porPagina: 50 }),
    ),
    http.get("*/v1/usuarios", () =>
      HttpResponse.json({
        itens: [
          { id: audienciaDeExemplo.advogado?.id, nome: "Advogada Exemplo", papel: "atendente" },
        ],
      }),
    ),
    http.get("*/v1/clientes", () =>
      HttpResponse.json({
        itens: [
          {
            ...audienciaDeExemplo.cliente,
            area: "trabalhista",
            status: "em_andamento",
            processos: 1,
          },
        ],
        total: 1,
        pagina: 1,
        porPagina: 8,
      }),
    ),
  ];
}

export const testemunhaDeExemplo: Testemunha = {
  id: "0192b6a0-0000-7000-8000-0000000000d1",
  audienciaId: audienciaDeExemplo.id,
  nome: "Testemunha Exemplo",
  telefone: "11900000000",
  relacaoComCliente: "Ex-colega de trabalho",
  status: "nao_contatada",
  criadoEm: "2026-11-01T12:00:00Z",
};

export const contatoDeExemplo: ContatoTestemunha = {
  id: "0192b6a0-0000-7000-8000-0000000000e1",
  tipo: "ligacao",
  resumo: "Atendeu e pediu retorno amanhã",
  autor: { id: "u1", nome: "Advogada Exemplo" },
  criadoEm: "2026-11-02T14:30:00Z",
};
