import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";

import { useContagemDeAvisos } from "../api/avisos";
import { numeroDoSino } from "../formatacao";

const CONTADOR =
  "absolute -top-0.5 -right-0.5 min-w-[18px] rounded-full bg-destructive px-1 text-[11px] leading-[18px] font-semibold text-white tabular-nums"; // unslop-ignore: contador do sino é pílula por definição

interface Props {
  aoAbrir: () => void;
  // somado ao contador (spec 074, cenário 10: as marcações para você)
  extra?: number;
  // com topo, o clique abre o painel com ele em cima e o atalho para a Central; quem compõe é o cabeçalho
  topo?: (fechar: () => void) => ReactNode;
}

// erro no polling: fica o último número, sem alarme (spec 013, "Falhas")
export function Sino({ aoAbrir, extra = 0, topo }: Props) {
  const abertos = useContagemDeAvisos().data;
  const numero = numeroDoSino(abertos === undefined && extra === 0 ? undefined : (abertos ?? 0) + extra);
  const [aberto, setAberto] = useState(false);
  const caixa = useRef<HTMLDivElement>(null);
  const painel = useRef<HTMLDivElement>(null);
  const [ancora, setAncora] = useState({ top: 0, right: 0 });
  // o painel vai para o body, fixo sob o botão: dentro do cabeçalho, sobre o chat do Caco, travava a pintura da aba
  useLayoutEffect(() => {
    if (!aberto) return;
    const medir = () => {
      const r = caixa.current?.getBoundingClientRect();
      if (r) setAncora({ top: r.bottom + 4, right: window.innerWidth - r.right });
    };
    medir();
    window.addEventListener("resize", medir);
    return () => window.removeEventListener("resize", medir);
  }, [aberto]);
  useEffect(() => {
    if (!aberto) return;
    const fora = (e: MouseEvent) => {
      const alvo = e.target as Node;
      if (!caixa.current?.contains(alvo) && !painel.current?.contains(alvo)) setAberto(false);
    };
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape") setAberto(false);
    };
    document.addEventListener("mousedown", fora);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("mousedown", fora);
      document.removeEventListener("keydown", esc);
    };
  }, [aberto]);
  const fechar = () => setAberto(false);
  return (
    <div ref={caixa} className="relative">
      <BotaoDoSino
        numero={numero}
        aberto={topo === undefined ? undefined : aberto}
        aoClicar={topo === undefined ? aoAbrir : () => setAberto((a) => !a)}
      />
      {topo !== undefined &&
        aberto &&
        createPortal(
        <div
          ref={painel}
          role="dialog"
          aria-label="Avisos"
          style={{ top: ancora.top, right: ancora.right, contain: "layout paint" }}
          className="fixed z-50 w-96 max-w-[calc(100vw-1rem)] overflow-hidden rounded-lg border bg-popover text-popover-foreground shadow-md"
        >
          {topo(fechar)}
          <button
            type="button"
            onClick={() => {
              fechar();
              aoAbrir();
            }}
            className="w-full px-3 py-2 text-left text-sm font-medium hover:bg-pairar focus-visible:bg-pairar focus-visible:outline-none"
          >
            Abrir a Central de avisos
          </button>
        </div>,
          document.body,
        )}
    </div>
  );
}

function BotaoDoSino(p: { numero: string | undefined; aberto: boolean | undefined; aoClicar: () => void }) {
  const numero = p.numero;
  return (
    <button
      type="button"
      onClick={p.aoClicar}
      aria-expanded={p.aberto}
      aria-label={numero === undefined ? "Avisos" : `Avisos: ${numero} abertos`}
      className="relative grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
    >
      <svg
        aria-hidden
        viewBox="0 0 24 24"
        className="size-5"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
        <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
      </svg>
      {numero !== undefined && <span className={CONTADOR}>{numero}</span>}
    </button>
  );
}
