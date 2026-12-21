import { useState } from "react";

// paginação por cursor: guarda os cursores já vistos para voltar uma página
export function usePaginas() {
  const [cursores, setCursores] = useState<string[]>([]);
  return {
    cursor: cursores.at(-1),
    pagina: cursores.length + 1,
    avancar: (proximo: string) => setCursores((c) => [...c, proximo]),
    voltar: () => setCursores((c) => c.slice(0, -1)),
    reiniciar: () => setCursores([]),
  };
}
