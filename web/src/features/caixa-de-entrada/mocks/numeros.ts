import type { ConversaResumo } from "@/api/tipos";

// dois números de exemplo para o filtro "Número" aparecer no modo mock (spec 012, item 14)
export const NUMEROS_WHATSAPP = [
  {
    id: "0199a1f0-0000-7000-8000-0000000000a1",
    numeroExibido: "+55 11 4000-0001",
  },
  {
    id: "0199a1f0-0000-7000-8000-0000000000a2",
    numeroExibido: "+55 11 4000-0002",
  },
];
const [NUMERO_1, NUMERO_2] = NUMEROS_WHATSAPP.map((n) => n.id);
const noSegundoNumero = new Set(["c-beatriz", "c-helena", "c-carlos"]);

// o número de cada conversa do WhatsApp (antiga de índice ímpar no segundo); a do Instagram não tem
export function numeroDaConversa({
  id,
  canal,
}: Pick<ConversaResumo, "id" | "canal">) {
  if (canal !== "whatsapp") return undefined;
  return noSegundoNumero.has(id) || /^c-antiga-\d*[13579]$/.test(id)
    ? NUMERO_2
    : NUMERO_1;
}
