import { useLayoutEffect, useRef, type UIEvent } from "react";

const FOLGA_PARA_CARREGAR = 120;

interface Opcoes {
  primeiraId: string | undefined;
  ultimaId: string | undefined;
  podeCarregar: boolean;
  carregarAnteriores: () => void;
}

// mensagem nova desce até o fim; página antiga entra em cima sem tirar o lugar de quem está lendo
export function useRolagemDoHistorico({
  primeiraId,
  ultimaId,
  podeCarregar,
  carregarAnteriores,
}: Opcoes) {
  const caixa = useRef<HTMLDivElement>(null);
  const alturaAntes = useRef<number | null>(null);
  const vistas = useRef<{ primeiraId?: string; ultimaId?: string }>({});

  useLayoutEffect(() => {
    const elemento = caixa.current;
    if (elemento === null) return;
    if (ultimaId !== vistas.current.ultimaId) {
      elemento.scrollTop = elemento.scrollHeight;
    } else if (
      primeiraId !== vistas.current.primeiraId &&
      alturaAntes.current !== null
    ) {
      elemento.scrollTop += elemento.scrollHeight - alturaAntes.current;
      alturaAntes.current = null;
    }
    vistas.current = { primeiraId, ultimaId };
  });

  function pedirAnteriores() {
    if (!podeCarregar) return;
    alturaAntes.current = caixa.current?.scrollHeight ?? null;
    carregarAnteriores();
  }

  function aoRolar(evento: UIEvent<HTMLDivElement>) {
    if (evento.currentTarget.scrollTop < FOLGA_PARA_CARREGAR) pedirAnteriores();
  }

  return { caixa, aoRolar, pedirAnteriores };
}
