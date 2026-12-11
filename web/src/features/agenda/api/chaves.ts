export const chaves = {
  agenda: ["agenda"] as const,
  calendarios: ["agenda", "calendarios"] as const,
  config: ["agenda", "config"] as const,
  reunioes: (conversaId: string) => ["agenda", "reunioes", conversaId] as const,
  // mutação de evento invalida as duas: a grade e a faixa de números
  eventos: ["agenda", "eventos"] as const,
  numeros: ["agenda", "numeros"] as const,
};
