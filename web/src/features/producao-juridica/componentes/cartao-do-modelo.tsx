import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useApagarModelo, useFavoritar } from "../api/modelos";
import type { ModeloProducao } from "../api/tipos";
import { formatarData } from "./constantes";
import { Estrela } from "./estrela";

interface Props {
  modelo: ModeloProducao;
  aoUsar: () => void;
  aoEditar: () => void;
}

const SELO = "rounded border px-1.5 py-0.5 text-[10px] text-texto-2";
const ITEM = "w-full rounded px-2 py-1.5 text-left text-sm hover:bg-pairar";

export function CartaoDoModelo({ modelo, aoUsar, aoEditar }: Props) {
  return (
    <li className="flex flex-col gap-2.5 rounded-lg border bg-card p-4">
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0">
          <p className="truncate text-sm font-medium">{modelo.nome}</p>
          <div className="mt-1 flex flex-wrap items-center gap-1.5">
            {modelo.area && <span className={SELO}>{modelo.area}</span>}
            <span className={`${SELO} bg-muted`}>{modelo.categoria}</span>
          </div>
        </div>
        <Favorito modelo={modelo} />
      </div>
      {modelo.descricao && (
        <p className="line-clamp-2 text-xs text-muted-foreground">{modelo.descricao}</p>
      )}
      <p className="mt-auto truncate pt-1 text-[11px] text-muted-foreground">
        {modelo.autor?.nome ?? "Escritório"} · {formatarData(modelo.atualizadoEm)}
      </p>
      <Acoes modelo={modelo} aoUsar={aoUsar} aoEditar={aoEditar} />
    </li>
  );
}

function Favorito({ modelo }: { modelo: ModeloProducao }) {
  const favoritar = useFavoritar();
  return (
    <button
      type="button"
      aria-label={modelo.favorito ? "Tirar dos favoritos" : "Favoritar"}
      aria-pressed={modelo.favorito}
      disabled={favoritar.isPending}
      onClick={() => favoritar.mutate({ id: modelo.id, favorito: !modelo.favorito })}
      className="shrink-0 text-muted-foreground hover:text-atencao"
    >
      <Estrela cheia={modelo.favorito} />
    </button>
  );
}

function Acoes({ modelo, aoUsar, aoEditar }: Props) {
  const apagar = useApagarModelo();
  const [menu, setMenu] = useState(false);
  const escolher = (acao: () => void) => () => {
    setMenu(false);
    acao();
  };
  return (
    <>
      <div className="relative flex items-center gap-2 pt-1">
        <Button className="h-8 flex-1" onClick={aoUsar}>
          Usar modelo
        </Button>
        <Button
          variante="contorno"
          className="h-8 px-3"
          aria-label={`Mais ações de ${modelo.nome}`}
          aria-expanded={menu}
          onClick={() => setMenu((v) => !v)}
        >
          ···
        </Button>
        {menu && (
          <MenuDoModelo
            aoEditar={escolher(aoEditar)}
            aoExcluir={escolher(() => apagar.mutate(modelo.id))}
          />
        )}
      </div>
      {apagar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {ehStatus(apagar.error, 403)
            ? "Só quem criou o modelo ou um admin pode apagar."
            : "Não foi possível apagar o modelo. Tente de novo."}
        </p>
      )}
    </>
  );
}

function MenuDoModelo({ aoEditar, aoExcluir }: { aoEditar: () => void; aoExcluir: () => void }) {
  return (
    <div className="absolute top-9 right-0 z-10 w-44 rounded-lg border bg-card p-1 shadow-flutuante">
      <button type="button" className={ITEM} onClick={aoEditar}>
        Editar modelo
      </button>
      <button type="button" className={`${ITEM} text-destructive`} onClick={aoExcluir}>
        Excluir modelo
      </button>
    </div>
  );
}
