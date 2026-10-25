export const chaves = {
  destinos: ["destinos-webhook"] as const,
  entregas: (id: string) => ["destinos-webhook", id, "entregas"] as const,
};
