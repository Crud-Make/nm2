import type { ConversaResumo, Mensagem } from "@/api/tipos";

export type GestoDaPassagem =
  | { tipo: "assumir" }
  | { tipo: "ver-conversa" }
  | { tipo: "com-outro"; nome: string }
  | { tipo: "nenhum" };

// motivo de opt-out provável nunca oferece responder (spec 010, comportamento 2)
export function ehOptOutProvavel(motivo: string | undefined): boolean {
  const minusculo = (motivo ?? "").toLowerCase();
  return minusculo.includes("parar") || minusculo.includes("opt");
}

export function gestoDaPassagem(
  conversa: ConversaResumo,
  euId: string,
): GestoDaPassagem {
  if (ehOptOutProvavel(conversa.motivo)) return { tipo: "ver-conversa" };
  const dono = conversa.assumidaPor;
  if (dono === undefined) return { tipo: "assumir" };
  return dono.id === euId
    ? { tipo: "nenhum" }
    : { tipo: "com-outro", nome: dono.nome };
}

// última fala de texto do cliente, da página já carregada (mensagens da mais antiga à mais recente)
export function ultimaFalaDoCliente(mensagens: Mensagem[]): string | undefined {
  const fala = mensagens.findLast(
    (m) =>
      m.direcao === "recebida" &&
      m.tipo === "texto" &&
      (m.texto ?? "").trim() !== "",
  );
  return fala?.texto;
}
