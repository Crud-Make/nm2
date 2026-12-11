import { delay, http, HttpResponse } from "msw";

import type { ConversaResumo } from "@/api/tipos";

import { numeroDaConversa } from "./numeros";

const soDigitos = (texto: string) => texto.replace(/\D/g, "");

// nome, telefone (a partir de 4 dígitos) ou prévia, como a API (spec 010, cenário 7)
export function combinaComBusca(
  conversa: ConversaResumo,
  termo: string | null,
): boolean {
  if (termo === null) return true;
  const t = termo.toLowerCase();
  const digitos = soDigitos(termo);
  return (
    conversa.contato.nome.toLowerCase().includes(t) ||
    conversa.previa.toLowerCase().includes(t) ||
    (digitos.length >= 4 &&
      soDigitos(conversa.contato.telefone ?? "").includes(digitos))
  );
}

// modo E: tem todas; modo OU: tem pelo menos uma (spec 012, item 11)
function combinaComEtiquetas(
  conversa: ConversaResumo,
  busca: URLSearchParams,
): boolean {
  const pedidas = busca.getAll("etiquetas");
  if (pedidas.length === 0) return true;
  const tem = (e: string) => conversa.etiquetas.includes(e);
  return busca.get("modoEtiquetas") === "ou"
    ? pedidas.some(tem)
    : pedidas.every(tem);
}

// os filtros auxiliares que a lista e a contagem dividem; com o número ligado, o Instagram some
export function combinaComAuxiliares(
  conversa: ConversaResumo,
  busca: URLSearchParams,
): boolean {
  const canal = busca.get("canal");
  const numero = busca.get("numero");
  const tipo = busca.get("tipo");
  const agente = busca.get("agente");
  return (
    (canal === null || conversa.canal === canal) &&
    (busca.get("naoLidas") !== "true" || conversa.naoLidas > 0) &&
    (tipo === null || conversa.tipoContato === tipo) &&
    (busca.get("parada") !== "true" || conversa.parada !== undefined) &&
    (numero === null || numeroDaConversa(conversa) === numero) &&
    (agente === null || conversa.agente?.id === agente) &&
    combinaComEtiquetas(conversa, busca)
  );
}

export const ABAS_DO_MOCK = ["fila", "minhas", "automatico", "todas"] as const;
export type AbaDoMock = (typeof ABAS_DO_MOCK)[number];

export function estaNaAba(
  conversa: ConversaResumo,
  aba: AbaDoMock,
  euId: string,
): boolean {
  if (aba === "fila") return conversa.atendimento === "aguardando_humano";
  if (aba === "minhas") return conversa.assumidaPor?.id === euId;
  if (aba === "automatico") return conversa.atendimento === "ia";
  return true;
}

// contagem por aba com os mesmos filtros auxiliares da lista, sem a busca (spec 012, item 7)
export function handlerDeContagem(
  conversas: ConversaResumo[],
  latencia: number,
  euId = "",
  temConsulta: (conversaId: string) => boolean = () => false,
) {
  return http.get("*/v1/conversas/contagem", async ({ request }) => {
    await delay(latencia);
    const busca = new URL(request.url).searchParams;
    const soComConsulta = busca.get("comConsulta") === "true";
    const casam = conversas.filter(
      (c) =>
        combinaComAuxiliares(c, busca) && (!soComConsulta || temConsulta(c.id)),
    );
    const contar = (aba: AbaDoMock) =>
      casam.filter((c) => estaNaAba(c, aba, euId)).length;
    return HttpResponse.json({
      fila: contar("fila"),
      minhas: contar("minhas"),
      automatico: contar("automatico"),
      todas: contar("todas"),
    });
  });
}
