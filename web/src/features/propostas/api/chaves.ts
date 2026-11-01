export const chaves = {
  todas: ["propostas"] as const,
  daConversa: (conversaId: string) => ["propostas", "conversa", conversaId] as const,
  emAberto: ["propostas", "abertas"] as const,
};
