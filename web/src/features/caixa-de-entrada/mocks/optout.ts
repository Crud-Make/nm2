import { http, HttpResponse } from "msw";

import type { ConversaResumo } from "@/api/tipos";

// 409 do servidor: o title diz qual é a recusa (spec 008, cenário 6)
export function exigeConfirmacao(
  alvo: ConversaResumo,
  confirmou: boolean,
): Response | undefined {
  if (alvo.clienteBloqueado !== true || confirmou) return undefined;
  return HttpResponse.json(
    { status: 409, title: "Este cliente pediu para não receber mensagens" },
    { status: 409 },
  );
}

// só o admin desbloqueia; o mock deixa passar e a tela é que só mostra o botão ao admin
export function handlersDeOptOut(conversas: ConversaResumo[]) {
  return [
    http.post("*/v1/contatos/:id/desbloquear", ({ params }) => {
      const afetadas = conversas.filter((c) => c.contato.id === params.id);
      if (afetadas.length === 0) {
        return HttpResponse.json(
          { status: 404, title: "contato nao encontrado" },
          { status: 404 },
        );
      }
      for (const c of afetadas) c.clienteBloqueado = false;
      return HttpResponse.json({ id: String(params.id), bloqueado: false });
    }),
  ];
}
