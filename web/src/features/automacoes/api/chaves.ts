export const chaves = {
  regras: ["automacoes"] as const,
  execucoes: (filtro: { regraId?: string; resultado?: string }) =>
    ["automacoes", "execucoes", filtro] as const,
  templates: ["automacoes", "templates-aprovados"] as const,
  destinos: ["automacoes", "destinos"] as const,
  etiquetas: ["automacoes", "etiquetas"] as const,
  fontes: ["automacoes", "fontes"] as const,
};
