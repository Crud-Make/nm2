import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { ModeloProducao, TipoProducao } from "../api/tipos";
import { AbaIaJuridica } from "../ia/aba-ia-juridica";
import { AbaFundamentacao } from "./aba-fundamentacao";
import type { Categoria } from "./categorias";
import { GaleriaDeModelos } from "./galeria-de-modelos";

type Painel = "modelos" | "fundamentacao" | "conversa" | null;

const PAINEIS: { valor: Exclude<Painel, null>; rotulo: string }[] = [
  { valor: "modelos", rotulo: "Modelos prontos" },
  { valor: "fundamentacao", rotulo: "Fundamentação" },
  { valor: "conversa", rotulo: "Conversa jurídica" },
];

interface Props {
  categoria: Categoria;
  // vindo de "Fazer peça" em Processos, os modelos já abrem
  modelosAbertos: boolean;
  aoUsar: (m: ModeloProducao) => void;
  aoEditar: (m: ModeloProducao) => void;
  aoNovo: (tipo: TipoProducao) => void;
}

// o que já existia (modelos com marcadores, fundamentação e conversa) fica numa linha discreta sob o cartão
export function FerramentasDaAba({ categoria, modelosAbertos, ...acoes }: Props) {
  const [painel, setPainel] = useState<Painel>(modelosAbertos ? "modelos" : null);
  return (
    <div className="space-y-3">
      <div className="flex h-7 items-center gap-1 overflow-hidden text-[13px]">
        <span className="mr-2 shrink-0 text-muted-foreground">Também nesta aba:</span>
        {PAINEIS.map((p) => (
          <button
            key={p.valor}
            type="button"
            aria-expanded={painel === p.valor}
            onClick={() => setPainel((atual) => (atual === p.valor ? null : p.valor))}
            className={`h-7 shrink-0 rounded-md px-2.5 hover:bg-pairar ${painel === p.valor ? "font-medium text-[var(--pj-azul-vivo)]" : "text-texto-2"}`}
          >
            {p.rotulo}
          </button>
        ))}
        <a
          href="/minutonm"
          className="h-7 shrink-0 rounded-md px-2.5 leading-7 text-texto-2 hover:bg-pairar"
        >
          Minutas (MinutoNM)
        </a>
      </div>
      {painel === "modelos" && <Modelos tipo={categoria.modelos} {...acoes} />}
      {painel === "fundamentacao" && <AbaFundamentacao />}
      {painel === "conversa" && <AbaIaJuridica />}
    </div>
  );
}

function Modelos({
  tipo,
  aoUsar,
  aoEditar,
  aoNovo,
}: Omit<Props, "categoria" | "modelosAbertos"> & { tipo: TipoProducao }) {
  const [busca, setBusca] = useState("");
  return (
    <section aria-label="Modelos prontos" className="pj-superficie space-y-3 rounded-lg p-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Input
          type="search"
          aria-label="Buscar modelos"
          placeholder="Buscar modelos..."
          value={busca}
          onChange={(e) => setBusca(e.target.value)}
          className="h-8 sm:w-72"
        />
        <Button variante="contorno" className="h-8" onClick={() => aoNovo(tipo)}>
          {tipo === "peticao" ? "Novo modelo de petição" : "Novo modelo de documento"}
        </Button>
      </div>
      <GaleriaDeModelos tipo={tipo} busca={busca} aoUsar={aoUsar} aoEditar={aoEditar} />
    </section>
  );
}
