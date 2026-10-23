export const chaves = {
  agenda: ["agenda"] as const,
  calendarios: ["agenda", "calendarios"] as const,
  reunioes: (conversaId: string) => ["agenda", "reunioes", conversaId] as const,
};
