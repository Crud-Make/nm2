export const chaves = {
  tudo: ["minutonm"] as const,
  minutas: (contatoId?: string) => ["minutonm", "minutas", contatoId ?? "escritorio"] as const,
  modelos: ["minutonm", "modelos"] as const,
  documentos: (contatoId: string) => ["minutonm", "documentos", contatoId] as const,
  timbrado: ["minutonm", "timbrado"] as const,
};
