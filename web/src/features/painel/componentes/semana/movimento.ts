import { useEffect, useRef, useState } from "react";

const CONSULTA = "(prefers-reduced-motion: reduce)";
const DURACAO = 800;

function reduzido(): boolean {
  return typeof window !== "undefined" && window.matchMedia?.(CONSULTA)?.matches === true;
}

export function useMovimentoReduzido(): boolean {
  const [valor, setValor] = useState(reduzido);
  useEffect(() => {
    const media = window.matchMedia?.(CONSULTA);
    if (media === undefined) return;
    const mudou = () => setValor(media.matches);
    media.addEventListener?.("change", mudou);
    return () => media.removeEventListener?.("change", mudou);
  }, []);
  return valor;
}

const suavizar = (t: number) => 1 - (1 - t) ** 3;

// conta do valor anterior (0 na entrada) até o novo em ~800 ms; parado com reduced motion
export function useContador(alvo: number): number {
  const parado = useMovimentoReduzido();
  const [atual, setAtual] = useState(parado ? alvo : 0);
  const anterior = useRef(parado ? alvo : 0);
  useEffect(() => {
    if (parado) {
      anterior.current = alvo;
      return;
    }
    const de = anterior.current;
    let quadro = 0;
    const inicio = performance.now();
    const passo = (agora: number) => {
      const t = Math.min((agora - inicio) / DURACAO, 1);
      const valor = Math.round(de + (alvo - de) * suavizar(t));
      anterior.current = valor;
      setAtual(valor);
      if (t < 1) quadro = requestAnimationFrame(passo);
    };
    quadro = requestAnimationFrame(passo);
    return () => cancelAnimationFrame(quadro);
  }, [alvo, parado]);
  return parado ? alvo : atual;
}
