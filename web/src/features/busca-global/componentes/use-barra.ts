import { useEffect, useRef, useState } from "react";

// Ctrl/⌘+K foca, Esc e clique fora fecham, 280 ms de espera ao digitar (GlobalSearchBar.tsx:60-90 do NM ONE)
export function useBarra() {
  const [query, setQuery] = useState("");
  const [espera, setEspera] = useState("");
  const [aberto, setAberto] = useState(false);
  const entrada = useRef<HTMLInputElement>(null);
  const caixa = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const t = setTimeout(() => setEspera(query), 280);
    return () => clearTimeout(t);
  }, [query]);

  useEffect(() => {
    function atalho(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        entrada.current?.focus();
        setAberto(true);
      }
      if (e.key === "Escape") setAberto(false);
    }
    function fora(e: MouseEvent) {
      if (caixa.current && !caixa.current.contains(e.target as Node)) setAberto(false);
    }
    document.addEventListener("keydown", atalho);
    document.addEventListener("mousedown", fora);
    return () => {
      document.removeEventListener("keydown", atalho);
      document.removeEventListener("mousedown", fora);
    };
  }, []);

  const digitar = (v: string) => {
    setQuery(v);
    setAberto(true);
  };
  return { query, digitar, termo: espera.trim(), aberto, setAberto, entrada, caixa };
}
