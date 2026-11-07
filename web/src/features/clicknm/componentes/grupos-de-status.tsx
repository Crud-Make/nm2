import { useState } from "react";

import type { Grupo } from "../api/tipos";
import type { Rascunho } from "../mapa";
import { GRUPOS, ROTULO_DO_GRUPO, moverNaOrdem } from "../regras";
import { novoStatus } from "./use-editor-de-status";

interface Props {
  rascunho: Rascunho[];
  aoMudar: (rascunho: Rascunho[]) => void;
}

// três grupos fixos; a ordem dentro do grupo muda arrastando (spec 055, item 3)
export function GruposDeStatus({ rascunho, aoMudar }: Props) {
  const trocarGrupo = (grupo: Grupo, itens: Rascunho[]) =>
    aoMudar(GRUPOS.flatMap((g) => (g === grupo ? itens : rascunho.filter((r) => r.grupo === g))));
  return (
    <div className="flex flex-col gap-4">
      {GRUPOS.map((grupo) => (
        <GrupoDeStatus
          key={grupo}
          grupo={grupo}
          itens={rascunho.filter((r) => r.grupo === grupo)}
          aoMudar={(itens) => trocarGrupo(grupo, itens)}
        />
      ))}
    </div>
  );
}

interface GrupoProps {
  grupo: Grupo;
  itens: Rascunho[];
  aoMudar: (itens: Rascunho[]) => void;
}

function GrupoDeStatus({ grupo, itens, aoMudar }: GrupoProps) {
  const [arrastando, setArrastando] = useState<number>();
  const mudarItem = (chave: string, parte: Partial<Rascunho>) =>
    aoMudar(itens.map((r) => (r.chave === chave ? { ...r, ...parte } : r)));
  const soltar = (indice: number) => {
    if (arrastando !== undefined) aoMudar(moverNaOrdem(itens, arrastando, indice));
    setArrastando(undefined);
  };
  return (
    <fieldset className="flex flex-col gap-1">
      <legend className="mb-1 text-xs font-semibold text-texto-2">{ROTULO_DO_GRUPO[grupo]}</legend>
      <ul className="flex flex-col gap-1">
        {itens.map((r, indice) => (
          <LinhaDoStatus
            key={r.chave}
            item={r}
            grupo={grupo}
            aoArrastar={() => setArrastando(indice)}
            aoSoltar={() => soltar(indice)}
            aoMudar={(parte) => mudarItem(r.chave, parte)}
            aoTirar={() => aoMudar(itens.filter((x) => x.chave !== r.chave))}
          />
        ))}
      </ul>
      <button
        type="button"
        onClick={() => aoMudar([...itens, novoStatus(grupo)])}
        className="h-7 self-start rounded-md px-2 text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
      >
        + Adicionar status em {ROTULO_DO_GRUPO[grupo]}
      </button>
    </fieldset>
  );
}

interface LinhaProps {
  item: Rascunho;
  grupo: Grupo;
  aoArrastar: () => void;
  aoSoltar: () => void;
  aoMudar: (parte: Partial<Rascunho>) => void;
  aoTirar: () => void;
}

function LinhaDoStatus({ item, grupo, aoArrastar, aoSoltar, aoMudar, aoTirar }: LinhaProps) {
  const rotulo = item.nome || "status novo";
  return (
    <li
      draggable
      onDragStart={aoArrastar}
      onDragOver={(evento) => evento.preventDefault()}
      onDrop={aoSoltar}
      className="flex items-center gap-2"
    >
      <span aria-hidden className="cursor-grab px-1 text-muted-foreground">
        ⋮⋮
      </span>
      <input
        type="color"
        aria-label={`Cor de ${rotulo}`}
        value={item.cor}
        onChange={(e) => aoMudar({ cor: e.target.value.toLowerCase() })}
        className="h-7 w-9 rounded border"
      />
      <input
        aria-label={`Nome do status em ${ROTULO_DO_GRUPO[grupo]}`}
        value={item.nome}
        maxLength={40}
        onChange={(e) => aoMudar({ nome: e.target.value })}
        className="h-8 flex-1 rounded-md border border-input bg-card px-2 text-[13px]"
      />
      <LimiteDoStatus
        rotulo={rotulo}
        limite={item.limiteAndamento}
        aoMudar={(limiteAndamento) => aoMudar({ limiteAndamento })}
      />
      <BotaoTirar rotulo={rotulo} aoTirar={aoTirar} />
    </li>
  );
}

function BotaoTirar({ rotulo, aoTirar }: { rotulo: string; aoTirar: () => void }) {
  return (
    <button
      type="button"
      aria-label={`Tirar ${rotulo}`}
      onClick={aoTirar}
      className="h-8 rounded-md px-2 text-xs text-muted-foreground hover:bg-pairar hover:text-foreground"
    >
      Tirar
    </button>
  );
}

interface LimiteProps {
  rotulo: string;
  limite: number | undefined;
  aoMudar: (limite: number | undefined) => void;
}

// vazio = sem limite; o número vai como veio e a validação do rascunho confere 1 a 999
function LimiteDoStatus({ rotulo, limite, aoMudar }: LimiteProps) {
  return (
    <input
      type="number"
      min={1}
      max={999}
      aria-label={`Limite de andamento de ${rotulo}`}
      placeholder="Limite"
      value={limite ?? ""}
      onChange={(e) => aoMudar(e.target.value === "" ? undefined : Number(e.target.value))}
      className="h-8 w-20 rounded-md border border-input bg-card px-2 text-[13px] tabular-nums"
    />
  );
}
