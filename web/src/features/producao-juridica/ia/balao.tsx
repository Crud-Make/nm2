import { useState } from "react";

import type { components } from "@/api/esquema";

import { FontesOficiais } from "../componentes/fontes-oficiais";

export interface Mensagem {
  papel: "usuario" | "assistente";
  texto: string;
  // só nas respostas: os sites oficiais lidos (spec 093)
  fontes?: components["schemas"]["FonteWeb"][];
  semConsulta?: boolean;
}

export function Balao({ m }: { m: Mensagem }) {
  const [copiado, setCopiado] = useState(false);
  const meu = m.papel === "usuario";
  const copiar = async () => {
    try {
      await navigator.clipboard.writeText(m.texto);
      setCopiado(true);
      setTimeout(() => setCopiado(false), 2000);
    } catch {
      setCopiado(false);
    }
  };
  return (
    <div className={`flex flex-col ${meu ? "items-end" : "items-start"}`}>
      <div
        className={`max-w-[76%] rounded-lg px-3.5 py-2.5 text-sm leading-relaxed break-words whitespace-pre-wrap ${meu ? "bg-primary text-primary-foreground" : "bg-muted"}`}
      >
        {m.texto}
      </div>
      {!meu && (
        <div className="mt-1 max-w-[76%]">
          <FontesOficiais fontes={m.fontes} indisponivel={m.semConsulta} />
        </div>
      )}
      {!meu && (
        <button
          type="button"
          onClick={copiar}
          className="mt-1 text-xs text-muted-foreground hover:text-foreground"
        >
          {copiado ? "Copiado" : "Copiar"}
        </button>
      )}
    </div>
  );
}
