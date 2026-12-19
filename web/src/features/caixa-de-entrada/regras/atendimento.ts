import type { ConversaResumo } from "@/api/tipos";

import { janelaAberta } from "./limites";

export type AcaoDeAtendimento =
  | { tipo: "assumir" }
  | { tipo: "devolver" }
  | { tipo: "com-outro"; nome: string };

// quem assumiu pode devolver; se foi outra pessoa, não há o que fazer além de saber quem
export function acaoDeAtendimento(
  conversa: ConversaResumo,
  euId: string,
): AcaoDeAtendimento {
  if (conversa.atendimento !== "humano" || conversa.assumidaPor === undefined) {
    return { tipo: "assumir" };
  }
  if (conversa.assumidaPor.id === euId) {
    return { tipo: "devolver" };
  }
  return { tipo: "com-outro", nome: conversa.assumidaPor.nome };
}

// quemCuida dá o selo da linha; sem selo quando ninguém da equipe assumiu (o atendimento automático nunca aparece como selo).
export function quemCuida(
  conversa: ConversaResumo,
  euId: string,
): string | undefined {
  if (conversa.atendimento === "aguardando_humano") return "Precisa de você";
  if (conversa.atendimento === "ia" || conversa.assumidaPor === undefined)
    return undefined;
  return conversa.assumidaPor.id === euId ? "Você" : conversa.assumidaPor.nome;
}

// a caixa de mensagem só aparece para quem assumiu e com a janela de 24 h aberta (spec 005, cenários 1 e 15)
export function situacaoDaCaixa(
  conversa: ConversaResumo,
  euId: string,
  agora = Date.now(),
): "escrever" | "janela-fechada" | "sem-assumir" {
  if (acaoDeAtendimento(conversa, euId).tipo !== "devolver")
    return "sem-assumir";
  return janelaAberta(conversa.janelaAbertaAte, agora)
    ? "escrever"
    : "janela-fechada";
}
