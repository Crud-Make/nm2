export const chaves = {
  todas: ["avisos"] as const,
  contagem: ["avisos", "contagem"] as const,
  lista: (status: "aberto" | "resolvido") => ["avisos", "lista", status] as const,
};
