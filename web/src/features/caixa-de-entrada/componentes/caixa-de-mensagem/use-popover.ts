import { useEffect, useRef, useState } from "react";

// menu que abre sobre a caixa: fecha com Esc ou com clique fora dele
export function usePopover() {
  const [aberto, setAberto] = useState(false);
  const area = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!aberto) return;
    const aoClicar = (evento: PointerEvent) => {
      if (
        evento.target instanceof Node &&
        area.current?.contains(evento.target)
      )
        return;
      setAberto(false);
    };
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key === "Escape") setAberto(false);
    };
    document.addEventListener("pointerdown", aoClicar);
    document.addEventListener("keydown", aoTeclar);
    return () => {
      document.removeEventListener("pointerdown", aoClicar);
      document.removeEventListener("keydown", aoTeclar);
    };
  }, [aberto]);

  return {
    aberto,
    area,
    alternar: () => setAberto((atual) => !atual),
    fechar: () => setAberto(false),
  };
}
