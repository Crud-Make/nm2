import { cn } from "cn";
import { useEffect, useRef, useState, type ReactNode } from "react";

interface Props {
  rotulo: ReactNode;
  titulo: string;
  ativo?: boolean;
  largura?: string;
  children: (fechar: () => void) => ReactNode;
}

// botão que abre um painel flutuante; fecha com Esc ou clicando fora
export function Flutuante({ rotulo, titulo, ativo = false, largura = "w-80", children }: Props) {
  const [aberto, setAberto] = useState(false);
  const caixa = useFecharFora(aberto, setAberto);
  return (
    <div ref={caixa} className="relative">
      <button
        type="button"
        aria-expanded={aberto}
        onClick={() => setAberto((a) => !a)}
        className={cn(
          "flex h-8 items-center gap-1 rounded-md px-2 text-[13px] text-texto-2 hover:bg-pairar hover:text-foreground",
          ativo && "bg-muted font-medium text-foreground",
        )}
      >
        {rotulo}
      </button>
      {aberto && (
        <div
          role="dialog"
          aria-label={titulo}
          className={cn(
            "absolute top-full left-0 z-20 mt-1 flex flex-col gap-2 rounded-lg border bg-card p-3 text-[13px] shadow-flutuante",
            largura,
          )}
        >
          {children(() => setAberto(false))}
        </div>
      )}
    </div>
  );
}

function useFecharFora(aberto: boolean, setAberto: (aberto: boolean) => void) {
  const caixa = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!aberto) return;
    const fora = (e: MouseEvent) => {
      if (e.target instanceof Node && !caixa.current?.contains(e.target)) setAberto(false);
    };
    const esc = (e: KeyboardEvent) => e.key === "Escape" && setAberto(false);
    document.addEventListener("mousedown", fora);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("mousedown", fora);
      document.removeEventListener("keydown", esc);
    };
  }, [aberto, setAberto]);
  return caixa;
}
