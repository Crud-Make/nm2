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
      <div className="flex items-center gap-5">
        <span className="pj-selo grid size-[76px] shrink-0 place-items-center rounded-xl">
          <Icone nome="balanca" classe="size-10" />
        </span>
        <div>
          <h1 className="text-[32px] leading-tight font-semibold tracking-tight">
            Produção Jurídica
          </h1>
          <p className="text-[17px] text-muted-foreground">
            Crie, edite e gerencie seus documentos jurídicos com o apoio da Caco IA.
          </p>
        </div>
      </div>
      <label className="pj-superficie relative flex h-12 items-center gap-2 rounded-lg px-4 text-sm">
        <Icone nome="pasta" classe="size-5 text-muted-foreground" />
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
        <Icone nome="abaixo" classe="pointer-events-none absolute right-3 size-4" />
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
    <div role="tablist" className="pj-linha flex gap-4 overflow-x-auto border-b pb-px">
      {CATEGORIAS.map((c) => (
        <button
          key={c.valor}
          type="button"
          role="tab"
          aria-selected={ativa === c.valor}
          onClick={() => aoEscolher(c.valor)}
          className={`pj-aba flex h-[52px] shrink-0 items-center gap-3 rounded-t-lg px-6 text-[15px] ${ativa === c.valor ? "pj-superficie font-medium" : "pj-superficie text-texto-2 hover:text-foreground"}`}
        >
          <Icone nome={c.icone} classe="size-5" />
          {c.aba}
        </button>
      ))}
    </div>
  );
}
