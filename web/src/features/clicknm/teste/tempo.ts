import { http, HttpResponse } from "msw";

// sem cronômetro ativo (204) e sem lançamento: o que a faixa do topo e a seção Tempo pedem
export const semTempo = [
  http.get("*/v1/clicknm/cronometro", () => new HttpResponse(null, { status: 204 })),
  http.get("*/v1/tarefas/:id/tempo", () => HttpResponse.json({ itens: [] })),
];
