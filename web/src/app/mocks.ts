import { setupWorker } from "msw/browser";

import type { Aviso } from "@/features/avisos";
import { criarHandlersDoAgente } from "@/features/agente/mocks";
import { criarHandlersDoConhecimento } from "@/features/conhecimento/mocks";
import { criarHandlersDasChaves } from "@/features/chaves/mocks";
import { avisosDeExemplo, criarHandlersDeAvisos } from "@/features/avisos/mocks";
import { criarHandlersDaAgenda } from "@/features/agenda/mocks";
import { criarHandlersDaCaixa } from "@/features/caixa-de-entrada/mocks";
import { criarHandlersDeCaptacao } from "@/features/captacao/mocks";
import { criarHandlersDeContatos } from "@/features/contatos/mocks";
import { criarHandlersDeConexoes } from "@/features/conexoes/mocks";
import { criarHandlersDeTemplates } from "@/features/templates/mocks";
import { criarHandlersDeRespostasRapidas } from "@/features/respostas-rapidas/mocks";
import { criarHandlersDeMovimentacoes } from "@/features/movimentacoes/mocks";
import { criarHandlersDeProcessos } from "@/features/processos/mocks";
import { criarHandlersDeAutomacoes } from "@/features/automacoes/mocks";
import { criarHandlersDeWebhookDeSaida } from "@/features/webhook-de-saida/mocks";
import { criarHandlersDeSessao, usuarioDeExemplo } from "@/features/login/mocks";
import {
  criarHandlersDePropostas,
  propostaDeExemplo,
  propostasDeExemplo,
} from "@/features/propostas/mocks";

// só com `pnpm dev:mock`: a API inteira responde do navegador, sem o back
export async function iniciarMocks() {
  const eu = { id: usuarioDeExemplo.id, nome: usuarioDeExemplo.nome };
  const worker = setupWorker(
    ...criarHandlersDeSessao(),
    // antes da caixa: a lista de agentes é da feature Agente; a da caixa só serve aos testes dela
    ...criarHandlersDoAgente({ latencia: 300 }),
    ...criarHandlersDaCaixa({ eu, latencia: 300 }),
    ...criarHandlersDeConexoes({ latencia: 300 }),
    ...criarHandlersDeMovimentacoes({ latencia: 300 }),
    ...criarHandlersDeProcessos({ latencia: 300 }),
    ...criarHandlersDeCaptacao({ latencia: 300 }),
    ...criarHandlersDeContatos({ latencia: 300 }),
    ...criarHandlersDeTemplates({ latencia: 300 }),
    ...criarHandlersDeRespostasRapidas({ latencia: 300 }),
    ...criarHandlersDoConhecimento({ latencia: 300 }),
    ...criarHandlersDasChaves({ latencia: 300 }),
    ...criarHandlersDaAgenda({}),
    ...criarHandlersDeAvisos({ latencia: 300, avisos: [...avisosDeExemplo, avisoDaProposta()] }),
    ...criarHandlersDePropostas(propostasDeExemplo),
    ...criarHandlersDeWebhookDeSaida({ latencia: 300 }),
    // por último: templates, destinos e etiquetas ficam com os handlers das features donas
    ...criarHandlersDeAutomacoes({ latencia: 300 }),
  );
  await worker.start({ onUnhandledRequest: "bypass" });
}

function avisoDaProposta(): Aviso {
  return {
    id: "0199a1f0-0000-7000-8000-0000000000b1",
    tipo: "proposta_do_agente",
    gravidade: "atencao",
    titulo: "Proposta do agente",
    corpo: propostaDeExemplo.motivo,
    status: "aberto",
    criadoEm: propostaDeExemplo.criadaEm,
    destino: {
      rota: `/caixa?proposta=${propostaDeExemplo.id}`,
      rotulo: "Ver proposta",
      semPermissao: false,
    },
  };
}
