export const chaves = {
  tudo: ["minutonm"] as const,
  minutas: (contatoId?: string) =>
    ["minutonm", "minutas", contatoId ?? "escritorio"] as const,
  minuta: (id: string) => ["minutonm", "minuta", id] as const,
  modelos: ["minutonm", "modelos"] as const,
  documentos: (contatoId: string) =>
    ["minutonm", "documentos", contatoId] as const,
  timbrado: ["minutonm", "timbrado"] as const,
  estilo: ["minutonm", "estilo"] as const,
  perfis: ["minutonm", "perfis"] as const,
  habilidades: ["minutonm", "habilidades"] as const,
  lote: (id: string) => ["minutonm", "lote", id] as const,
  revisoes: ["minutonm", "revisoes"] as const,
  pesquisas: ["minutonm", "pesquisas"] as const,
  pesquisa: (id: string) => ["minutonm", "pesquisa", id] as const,
  contatos: (busca: string) => ["minutonm", "contatos", busca] as const,
  normas: ["minutonm", "normas"] as const,
  artigos: (q: string, norma: string) =>
    ["minutonm", "artigos", q, norma] as const,
  prompts: ["minutonm", "prompts"] as const,
  teses: (area: string, q: string) => ["minutonm", "teses", area, q] as const,
  areas: ["minutonm", "areas"] as const,
  biblioteca: ["minutonm", "biblioteca"] as const,
  pastas: ["minutonm", "biblioteca", "pastas"] as const,
  itensDaPasta: (pastaId: string) =>
    ["minutonm", "biblioteca", "itens", pastaId] as const,
  buscaNaBiblioteca: (q: string, tipo: string) =>
    ["minutonm", "biblioteca", "busca", q, tipo] as const,
  equipe: ["minutonm", "equipe"] as const,
  painel: (mes?: string, advogadoId?: string) =>
    ["minutonm", "painel", mes ?? "corrente", advogadoId ?? "todos"] as const,
  compartilhamentos: (alvo: "pasta" | "item", id: string) =>
    ["minutonm", "biblioteca", "compartilhamentos", alvo, id] as const,
};
