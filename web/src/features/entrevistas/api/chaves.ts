export interface ConsultaChave {
  status?: string;
  busca?: string;
  pagina?: number;
}

export const chaves = {
  listas: ["entrevistas", "lista"] as const,
  lista: (consulta: ConsultaChave) => ["entrevistas", "lista", consulta] as const,
  detalhes: ["entrevistas", "detalhe"] as const,
  detalhe: (id: string) => ["entrevistas", "detalhe", id] as const,
  publico: (token: string) => ["entrevistas", "publico", token] as const,
};
