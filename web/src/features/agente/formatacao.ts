import type { Papel } from "./api/agentes";

// nome e função de cada papel na língua do escritório; a tela nunca escreve "IA" (spec 003)
export const PAPEIS: Record<Papel, { nome: string; funcao: string; ordem: number }> = {
  atendimento: {
    nome: "Atendimento automático",
    funcao:
      "Responde o cliente no WhatsApp e no Instagram e passa ao advogado o que precisa de pessoa.",
    ordem: 0,
  },
  operador: {
    nome: "Organização da ficha",
    funcao:
      "Escreve o resumo e os compromissos de cada conversa e preenche o nome do cliente quando ele diz.",
    ordem: 1,
  },
};
