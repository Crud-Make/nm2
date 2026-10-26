import { delay, http, HttpResponse } from "msw";

import type { UsoDoMes } from "../api/uso";

interface Opcoes {
  // padrão: sem teto (percentual 0), a tela não mostra nada
  uso?: UsoDoMes;
  latencia?: number;
}

export function criarHandlersDoUso({
  uso = { mes: "2026-10-01", percentual: 0, bloqueado: false },
  latencia = 0,
}: Opcoes = {}) {
  return [
    http.get("*/v1/agentes/uso-do-mes", async () => {
      await delay(latencia);
      return HttpResponse.json<UsoDoMes>(uso);
    }),
  ];
}
