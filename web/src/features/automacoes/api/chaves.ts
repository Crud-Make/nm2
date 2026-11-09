export const chaves = {
  regras: ["automacoes"] as const,
  catalogo: ["automacoes", "catalogo"] as const,
  execucoes: (filtro: { regraId?: string; resultado?: string }) =>
    ["automacoes", "execucoes", filtro] as const,
  templates: ["automacoes", "templates-aprovados"] as const,
  destinos: ["automacoes", "destinos"] as const,
  etiquetas: ["automacoes", "etiquetas"] as const,
  fontes: ["automacoes", "fontes"] as const,
  arvore: ["automacoes", "clicknm", "arvore"] as const,
  status: (noTipo: string, id: string) => ["automacoes", "clicknm", "status", noTipo, id] as const,
  equipe: ["automacoes", "equipe"] as const,
  tags: (espacoId: string) => ["automacoes", "clicknm", "tags", espacoId] as const,
};
