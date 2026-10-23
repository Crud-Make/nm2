import { setupWorker } from "msw/browser";

import { criarHandlersDaCaixa } from "@/features/caixa-de-entrada/mocks";
import { criarHandlersDeConexoes } from "@/features/conexoes/mocks";
import { criarHandlersDeMovimentacoes } from "@/features/movimentacoes/mocks";
import { criarHandlersDeSessao, usuarioDeExemplo } from "@/features/login/mocks";

// só com `pnpm dev:mock`: a API inteira responde do navegador, sem o back
export async function iniciarMocks() {
  const eu = { id: usuarioDeExemplo.id, nome: usuarioDeExemplo.nome };
  const worker = setupWorker(
    ...criarHandlersDeSessao(),
    ...criarHandlersDaCaixa({ eu, latencia: 300 }),
    ...criarHandlersDeConexoes({ latencia: 300 }),
    ...criarHandlersDeMovimentacoes({ latencia: 300 }),
  );
  await worker.start({ onUnhandledRequest: "bypass" });
}
