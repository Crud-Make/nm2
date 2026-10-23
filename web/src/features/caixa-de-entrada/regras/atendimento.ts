import type { ConversaResumo } from "@/api/tipos";

export type AcaoDeAtendimento =
  | { tipo: "assumir" }
  | { tipo: "devolver" }
  | { tipo: "com-outro"; nome: string };

// quem assumiu pode devolver; se foi outra pessoa, não há o que fazer além de saber quem
export function acaoDeAtendimento(conversa: ConversaResumo, euId: string): AcaoDeAtendimento {
  if (conversa.atendimento !== "humano" || conversa.assumidaPor === undefined) {
    return { tipo: "assumir" };
  }
  if (conversa.assumidaPor.id === euId) {
    return { tipo: "devolver" };
  }
  return { tipo: "com-outro", nome: conversa.assumidaPor.nome };
}

// quemCuida dá o selo da linha; sem selo quando ninguém da equipe assumiu (o atendimento automático nunca aparece como selo).
export function quemCuida(conversa: ConversaResumo, euId: string): string | undefined {
  if (conversa.atendimento === "aguardando_humano") return "Precisa de você";
  if (conversa.atendimento === "ia" || conversa.assumidaPor === undefined) return undefined;
  return conversa.assumidaPor.id === euId ? "Você" : conversa.assumidaPor.nome;
}
