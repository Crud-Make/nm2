import { delay, http, HttpResponse } from "msw";

import type { TesteAgente } from "../api/teste";

interface Opcoes {
  resultado?: TesteAgente;
  latencia?: number;
}

// exemplo com cara de exemplo: só o modo mock e os testes usam
const RESULTADO_DE_EXEMPLO: TesteAgente = {
  respostas: [
    "Olá, aqui é o atendimento do escritório (exemplo do modo de teste).",
    "Para entender o seu caso, pode contar em poucas linhas o que aconteceu?",
  ],
  vetos: [],
  ferramentas: ["responder_cliente"],
  tokensEntrada: 1200,
  tokensSaida: 80,
  custoCentavos: 0.42,
};

export function criarHandlersDoTeste({
  resultado = RESULTADO_DE_EXEMPLO,
  latencia = 0,
}: Opcoes = {}) {
  return [
    http.post("*/v1/agentes/:papel/testar", async () => {
      await delay(latencia);
      return HttpResponse.json(resultado);
    }),
  ];
}
