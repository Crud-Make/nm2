import { useCallback, useState, useSyncExternalStore } from "react";

const CHAVE_RECOLHIDO = "nm2:menu-recolhido";
const CONSULTA_DESKTOP = "(min-width: 768px)";

function lerRecolhido(): boolean {
  try {
    return localStorage.getItem(CHAVE_RECOLHIDO) === "1";
  } catch {
    return false;
  }
}

function gravarRecolhido(recolhido: boolean) {
  try {
    localStorage.setItem(CHAVE_RECOLHIDO, recolhido ? "1" : "0");
  } catch {
    // sem armazenamento (aba privada): o menu só não lembra o estado
  }
}

function assinarTamanho(aoMudar: () => void) {
  const consulta = window.matchMedia(CONSULTA_DESKTOP);
  consulta.addEventListener("change", aoMudar);
  return () => consulta.removeEventListener("change", aoMudar);
}

function useEhDesktop(): boolean {
  return useSyncExternalStore(assinarTamanho, () => window.matchMedia(CONSULTA_DESKTOP).matches);
}

// no desktop o botão do painel recolhe a barra; no celular abre e fecha a gaveta
export function useMenu() {
  const ehDesktop = useEhDesktop();
  const [recolhido, setRecolhido] = useState(lerRecolhido);
  const [gavetaAberta, setGavetaAberta] = useState(false);

  const alternar = useCallback(() => {
    if (!ehDesktop) {
      setGavetaAberta((aberta) => !aberta);
      return;
    }
    gravarRecolhido(!recolhido);
    setRecolhido(!recolhido);
  }, [ehDesktop, recolhido]);

  const fecharGaveta = useCallback(() => setGavetaAberta(false), []);

  return {
    recolhido,
    gavetaAberta,
    expandido: ehDesktop ? !recolhido : gavetaAberta,
    alternar,
    fecharGaveta,
  };
}
