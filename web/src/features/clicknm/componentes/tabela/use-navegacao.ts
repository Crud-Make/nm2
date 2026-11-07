import { useEffect, useRef, useState, type KeyboardEvent } from "react";

export interface Foco {
  linha: number;
  coluna: number;
}

const PASSO: Record<string, Foco> = {
  ArrowUp: { linha: -1, coluna: 0 },
  ArrowDown: { linha: 1, coluna: 0 },
  ArrowLeft: { linha: 0, coluna: -1 },
  ArrowRight: { linha: 0, coluna: 1 },
};

const limitar = (n: number, max: number) => Math.max(0, Math.min(max - 1, n));

// planilha: as setas andam entre as células, Enter abre a edição da célula que edita
export function useNavegacao(linhas: number, colunas: number, edita: (f: Foco) => boolean) {
  const [foco, setFoco] = useState<Foco>({ linha: 0, coluna: 0 });
  const [editando, setEditando] = useState(false);
  const grade = useRef<HTMLDivElement>(null);
  // só puxa o foco depois que a pessoa mexeu na grade, nunca ao abrir a tela
  const mexeu = useRef(false);

  useEffect(() => {
    if (editando || !mexeu.current) return;
    const seletor = `[data-celula="${foco.linha}-${foco.coluna}"]`;
    grade.current?.querySelector<HTMLElement>(seletor)?.focus();
  }, [foco, editando]);

  const aoTeclar = (e: KeyboardEvent<HTMLDivElement>) => {
    if (editando) return;
    const passo = PASSO[e.key];
    if (passo !== undefined) {
      e.preventDefault();
      mexeu.current = true;
      setFoco((f) => ({
        linha: limitar(f.linha + passo.linha, linhas),
        coluna: limitar(f.coluna + passo.coluna, colunas),
      }));
    } else if (e.key === "Enter" && edita(foco)) {
      e.preventDefault();
      setEditando(true);
    }
  };
  const escolher = (f: Foco) => {
    mexeu.current = true;
    setFoco(f);
  };
  const fechar = () => setEditando(false);
  return { foco, editando, grade, aoTeclar, escolher, editar: () => setEditando(true), fechar };
}
