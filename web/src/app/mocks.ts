import { setupWorker } from "msw/browser";

import { criarHandlersDoAgente } from "@/features/agente/mocks";
import { criarHandlersDoConhecimento } from "@/features/conhecimento/mocks";
import { criarHandlersDasChaves } from "@/features/chaves/mocks";
import { criarHandlersDeAvisos } from "@/features/avisos/mocks";
import { criarHandlersDaAgenda } from "@/features/agenda/mocks";
import { criarHandlersDaCaixa } from "@/features/caixa-de-entrada/mocks";
import { criarHandlersDeCaptacao } from "@/features/captacao/mocks";
import { criarHandlersDeConexoes } from "@/features/conexoes/mocks";
import { criarHandlersDeTemplates } from "@/features/templates/mocks";
import { criarHandlersDeMovimentacoes } from "@/features/movimentacoes/mocks";
import { criarHandlersDeProcessos } from "@/features/processos/mocks";
import { criarHandlersDeAutomacoes } from "@/features/automacoes/mocks";
import { criarHandlersDeWebhookDeSaida } from "@/features/webhook-de-saida/mocks";
import { criarHandlersDeSessao, usuarioDeExemplo } from "@/features/login/mocks";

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
    ...criarHandlersDeTemplates({ latencia: 300 }),
    ...criarHandlersDoConhecimento({ latencia: 300 }),
    ...criarHandlersDasChaves({ latencia: 300 }),
    ...criarHandlersDaAgenda({}),
    ...criarHandlersDeAvisos({ latencia: 300 }),
    ...criarHandlersDeWebhookDeSaida({ latencia: 300 }),
    // por último: templates, destinos e etiquetas ficam com os handlers das features donas
    ...criarHandlersDeAutomacoes({ latencia: 300 }),
  );
  await worker.start({ onUnhandledRequest: "bypass" });
}
