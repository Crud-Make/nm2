import { useEffect, useState } from "react";

// o relógio do cronômetro correndo: atualiza a cada segundo enquanto o componente está na tela
export function useAgora(): number {
  const [agora, setAgora] = useState(() => Date.now());
  useEffect(() => {
    const id = setInterval(() => setAgora(Date.now()), 1000);
    return () => clearInterval(id);
  }, []);
  return agora;
}
