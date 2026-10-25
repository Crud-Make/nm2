// porta dos mocks da feature, carregada só com VITE_MOCK (app/mocks.ts)
import { criarHandlersDoAgente as handlersDoAgente } from "./mocks/handlers";
import { criarHandlersDoTeste } from "./mocks/teste";

export function criarHandlersDoAgente(opcoes: Parameters<typeof handlersDoAgente>[0] = {}) {
  return [...handlersDoAgente(opcoes), ...criarHandlersDoTeste({ latencia: opcoes.latencia })];
}
