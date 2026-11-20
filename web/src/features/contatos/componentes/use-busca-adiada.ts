import { useEffect, useState } from "react";

const ESPERA_MS = 250;

// o texto do campo vai para a busca da rota 250 ms depois da última tecla
export function useBuscaAdiada(busca: string, aoBuscar: (termo: string) => void) {
  const [texto, setTexto] = useState(busca);
  useEffect(() => {
    if (texto === busca) return;
    const espera = setTimeout(() => aoBuscar(texto), ESPERA_MS);
    return () => clearTimeout(espera);
  }, [texto, busca, aoBuscar]);
  const limpar = () => {
    setTexto("");
    aoBuscar("");
  };
  return { texto, setTexto, limpar };
}
