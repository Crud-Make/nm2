import { useState, type KeyboardEvent, type PointerEvent } from "react";

const CHAVE = "nm2:largura-da-lista";
const MINIMA = 280;
const MAXIMA = 560;
const PADRAO = 420;
const PASSO = 16;

function limitar(largura: number): number {
  return Math.min(MAXIMA, Math.max(MINIMA, Math.round(largura)));
}

function lerSalva(): number {
  try {
    const salva = Number(localStorage.getItem(CHAVE));
    return salva > 0 ? limitar(salva) : PADRAO;
  } catch {
    return PADRAO;
  }
}

function salvar(largura: number) {
  try {
    localStorage.setItem(CHAVE, String(largura));
  } catch {
    // sem localStorage a largura vale só nesta aba
  }
}

// useLarguraDaLista guarda a largura da coluna de conversas, arrastável pela Divisoria
export function useLarguraDaLista() {
  const [largura, setLargura] = useState(lerSalva);
  const mudar = (nova: number) => {
    const valor = limitar(nova);
    setLargura(valor);
    salvar(valor);
  };
  return { largura, mudar };
}

interface Props {
  largura: number;
  aoMudar: (largura: number) => void;
}

// Divisoria entre a lista e a conversa: arrasta com o mouse ou ajusta pelas setas do teclado
export function Divisoria({ largura, aoMudar }: Props) {
  const comecar = (e: PointerEvent<HTMLDivElement>) => {
    const inicioX = e.clientX;
    const inicio = largura;
    const mover = (m: globalThis.PointerEvent) =>
      aoMudar(inicio + m.clientX - inicioX);
    const soltar = () => {
      window.removeEventListener("pointermove", mover);
      window.removeEventListener("pointerup", soltar);
      document.body.style.removeProperty("user-select");
    };
    document.body.style.userSelect = "none";
    window.addEventListener("pointermove", mover);
    window.addEventListener("pointerup", soltar);
  };
  const teclar = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === "ArrowLeft") aoMudar(largura - PASSO);
    else if (e.key === "ArrowRight") aoMudar(largura + PASSO);
    else if (e.key === "Home") aoMudar(MINIMA);
    else if (e.key === "End") aoMudar(MAXIMA);
    else return;
    e.preventDefault();
  };
  return (
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label="Largura da lista de conversas"
      aria-valuenow={largura}
      aria-valuemin={MINIMA}
      aria-valuemax={MAXIMA}
      tabIndex={0}
      onPointerDown={comecar}
      onKeyDown={teclar}
      onDoubleClick={() => aoMudar(PADRAO)}
      className="group relative z-10 hidden w-2 shrink-0 cursor-col-resize focus-visible:outline-none md:block"
    >
      <span className="absolute inset-y-0 left-1/2 w-px -translate-x-1/2 bg-border transition-colors group-hover:w-0.5 group-hover:bg-[var(--canal-acento)] group-focus-visible:w-0.5 group-focus-visible:bg-[var(--canal-acento)]" />
    </div>
  );
}
