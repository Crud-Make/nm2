import { useState } from "react";

export type Tema = "claro" | "escuro" | "sistema";

const CHAVE = "nm2:tema";

function midiaEscura() {
  return window.matchMedia("(prefers-color-scheme: dark)");
}

function lerTema(): Tema {
  try {
    const salvo = localStorage.getItem(CHAVE);
    return salvo === "claro" || salvo === "escuro" ? salvo : "sistema";
  } catch {
    return "sistema";
  }
}

function salvarTema(tema: Tema) {
  try {
    localStorage.setItem(CHAVE, tema);
  } catch {
    // sem localStorage o tema vale só nesta aba
  }
}

// data-tema="escuro" no <html> troca os tokens de cor (estilos.css)
function aplicarTema(tema: Tema) {
  const escuro = tema === "escuro" || (tema === "sistema" && midiaEscura().matches);
  const raiz = document.documentElement;
  if (escuro) raiz.dataset.tema = "escuro";
  else delete raiz.dataset.tema;
}

// chamado uma vez antes do render: login incluso, o Sistema acompanha o aparelho ao vivo
export function iniciarTema() {
  aplicarTema(lerTema());
  midiaEscura().addEventListener("change", () => aplicarTema(lerTema()));
}

export function useTema(): { tema: Tema; mudar: (tema: Tema) => void } {
  const [tema, setTema] = useState(lerTema);
  const mudar = (novo: Tema) => {
    salvarTema(novo);
    aplicarTema(novo);
    setTema(novo);
  };
  return { tema, mudar };
}
