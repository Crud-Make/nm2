import type { CategoriaProducao } from "../api/tipos";
import { CATEGORIAS } from "./categorias";
import { Icone } from "./icones";

interface CabecalhoProps {
  meus: boolean;
  aoMudarMeus: (meus: boolean) => void;
}

export function CabecalhoDaProducao({ meus, aoMudarMeus }: CabecalhoProps) {
  return (
    <header className="flex flex-wrap items-center justify-between gap-4">
      <div className="flex items-center gap-3">
        <span className="pj-selo grid size-10 shrink-0 place-items-center rounded-lg">
          <Icone nome="balanca" classe="size-5" />
        </span>
        <div>
          <h1 className="text-xl leading-tight font-semibold tracking-tight">Produção Jurídica</h1>
          <p className="text-[13px] text-muted-foreground">
            Crie, edite e gerencie seus documentos jurídicos com o apoio da Caco IA.
          </p>
        </div>
      </div>
      <label className="pj-superficie relative flex h-9 items-center gap-2 rounded-lg px-3 text-[13px]">
        <Icone nome="pasta" classe="size-4 text-muted-foreground" />
        <span className="sr-only">Mostrar</span>
        <select
          aria-label="Mostrar documentos"
          value={meus ? "meus" : "todos"}
          onChange={(e) => aoMudarMeus(e.target.value === "meus")}
          className="appearance-none bg-transparent pr-6 font-medium outline-none"
        >
          <option value="meus">Meus Documentos</option>
          <option value="todos">Todos os documentos</option>
        </select>
        <Icone nome="abaixo" classe="pointer-events-none absolute right-2.5 size-4" />
      </label>
    </header>
  );
}

interface AbasProps {
  ativa: CategoriaProducao;
  aoEscolher: (c: CategoriaProducao) => void;
}

export function AbasDaProducao({ ativa, aoEscolher }: AbasProps) {
  return (
    <div role="tablist" className="pj-linha grid grid-cols-5 gap-2 border-b pb-px">
      {CATEGORIAS.map((c) => (
        <button
          key={c.valor}
          type="button"
          role="tab"
          aria-selected={ativa === c.valor}
          onClick={() => aoEscolher(c.valor)}
          className={`pj-aba flex h-9 min-w-0 items-center justify-center gap-1.5 rounded-t-lg px-1 text-[13px] ${ativa === c.valor ? "pj-superficie font-medium" : "pj-superficie text-texto-2 hover:text-foreground"}`}
        >
          <Icone nome={c.icone} classe="size-4 shrink-0" />
          <span className="truncate">{c.aba}</span>
        </button>
      ))}
    </div>
  );
}
