export const chaves = {
  fontes: ["fontes-de-lead"] as const,
  chegadas: (id: string) => ["fontes-de-lead", id, "chegadas"] as const,
  linksUtm: ["links-utm"] as const,
  track: (codigo: string) => ["track", codigo] as const,
  templates: ["captacao", "templates"] as const,
};
