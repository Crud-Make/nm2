export const chaves = {
  tudo: ["minutonm"] as const,
  minutas: (contatoId?: string) => ["minutonm", "minutas", contatoId ?? "escritorio"] as const,
  minuta: (id: string) => ["minutonm", "minuta", id] as const,
  modelos: ["minutonm", "modelos"] as const,
  documentos: (contatoId: string) => ["minutonm", "documentos", contatoId] as const,
  timbrado: ["minutonm", "timbrado"] as const,
  estilo: ["minutonm", "estilo"] as const,
  perfis: ["minutonm", "perfis"] as const,
  habilidades: ["minutonm", "habilidades"] as const,
  lote: (id: string) => ["minutonm", "lote", id] as const,
  revisoes: ["minutonm", "revisoes"] as const,
  contatos: (busca: string) => ["minutonm", "contatos", busca] as const,
};
