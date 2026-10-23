import { useEffect, useState } from "react";

// relógio da tela: recalcula a cada 30 s (spec 010, comportamento 4)
export function useAgora(intervalo = 30_000): number {
  const [agora, setAgora] = useState(() => Date.now());
  useEffect(() => {
    const id = setInterval(() => setAgora(Date.now()), intervalo);
    return () => clearInterval(id);
  }, [intervalo]);
  return agora;
}
