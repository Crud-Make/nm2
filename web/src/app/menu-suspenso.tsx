import { cn } from "cn";
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";

export function usePainelAberto() {
  const ref = useRef<HTMLDivElement>(null);
  const [aberto, setAberto] = useState(false);
  const fechar = useCallback(() => setAberto(false), []);
  useEffect(() => {
    if (!aberto) return;
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key === "Escape") fechar();
    };
    const aoFora = (evento: PointerEvent) => {
      if (evento.target instanceof Node && !ref.current?.contains(evento.target)) fechar();
    };
    document.addEventListener("keydown", aoTeclar);
    document.addEventListener("pointerdown", aoFora);
    return () => {
      document.removeEventListener("keydown", aoTeclar);
      document.removeEventListener("pointerdown", aoFora);
    };
  }, [aberto, fechar]);
  const alternar = () => setAberto((atual) => !atual);
  return { ref, aberto, alternar, fechar };
}

const POSICAO = {
  cima: "bottom-full left-0 mb-1",
  "cima-fim": "bottom-full right-0 mb-1",
  direita: "top-0 left-full ml-1",
} as const;

interface Props {
  rotulo: string;
  titulo?: string;
  lado?: keyof typeof POSICAO;
  ativo?: boolean;
  classe: string;
  classeDoBloco?: string;
  icone: ReactNode;
  children: (fechar: () => void) => ReactNode;
}

export function MenuSuspenso({
  rotulo,
  titulo,
  lado = "cima",
  ativo,
  classe,
  classeDoBloco = "min-w-0 flex-1",
  icone,
  children,
}: Props) {
  const { ref, aberto, alternar, fechar } = usePainelAberto();
  return (
    <div ref={ref} className={cn("relative", classeDoBloco)}>
      <button
        type="button"
        title={titulo ?? rotulo}
        aria-label={rotulo}
        aria-haspopup="menu"
        aria-expanded={aberto}
        aria-current={ativo ? "page" : undefined}
        className={classe}
        onClick={alternar}
      >
        {icone}
      </button>
      {aberto && (
        <div
          role="menu"
          className={`absolute z-50 w-56 rounded-xl border bg-card p-1 text-foreground shadow-flutuante ${POSICAO[lado]}`}
        >
          {children(fechar)}
        </div>
      )}
    </div>
  );
}
