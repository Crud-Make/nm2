import { delay, http, HttpResponse } from "msw";

import type { ConversaResumo } from "@/api/tipos";

const soDigitos = (texto: string) => texto.replace(/\D/g, "");

// nome, telefone (a partir de 4 dígitos) ou prévia, como a API (spec 010, cenário 7)
export function combinaComBusca(conversa: ConversaResumo, termo: string | null): boolean {
  if (termo === null) return true;
  const t = termo.toLowerCase();
  const digitos = soDigitos(termo);
  return (
    conversa.contato.nome.toLowerCase().includes(t) ||
    conversa.previa.toLowerCase().includes(t) ||
    (digitos.length >= 4 && soDigitos(conversa.contato.telefone ?? "").includes(digitos))
  );
}

// contagem por aba com os mesmos filtros da lista, sem o filtro de aba
export function handlerDeContagem(conversas: ConversaResumo[], latencia: number) {
  return http.get("*/v1/conversas/contagem", async ({ request }) => {
    await delay(latencia);
    const busca = new URL(request.url).searchParams;
    const canal = busca.get("canal");
    const casam = conversas
      .filter((c) => canal === null || c.canal === canal)
      .filter((c) => busca.get("naoLidas") !== "true" || c.naoLidas > 0)
      .filter((c) => combinaComBusca(c, busca.get("busca")));
    return HttpResponse.json({
      precisa: casam.filter((c) => c.atendimento === "aguardando_humano").length,
      todas: casam.length,
    });
  });
}
