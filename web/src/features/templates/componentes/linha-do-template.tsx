import { useState } from "react";

import type { Template } from "@/api/tipos";
import { Button } from "@/ui/button";

import { useApagarTemplate } from "../api/templates";
import { CATEGORIAS } from "../formatacao";
import { Situacao } from "./situacao";

export const COLUNAS =
  "grid gap-x-4 gap-y-1 md:grid-cols-[minmax(0,1fr)_4.5rem_6.5rem_7.5rem_minmax(0,1fr)_5rem] md:items-center";

export function LinhaDoTemplate({ template, admin }: { template: Template; admin: boolean }) {
  const [apagando, setApagando] = useState(false);
  return (
    <li className="group py-1 md:min-h-[38px]">
      <div className={COLUNAS}>
        <p className="truncate text-sm font-medium" title={template.nome}>
          {template.nome}
        </p>
        <p className="text-sm text-muted-foreground tabular-nums">{template.idioma}</p>
        <p className="text-sm">{CATEGORIAS[template.categoria]}</p>
        <Situacao situacao={template.situacao} />
        <p className="truncate text-xs text-muted-foreground" title={template.motivoRecusa}>
          {template.motivoRecusa ?? ""}
        </p>
        <div className="md:justify-self-end">
          {admin && !apagando && (
            <Button
              variante="fantasma"
              className="h-7 px-2 text-xs"
              aria-label={`Apagar ${template.nome} ${template.idioma}`}
              onClick={() => setApagando(true)}
            >
              Apagar
            </Button>
          )}
        </div>
      </div>
      {apagando && <ConfirmarApagar template={template} aoFechar={() => setApagando(false)} />}
    </li>
  );
}

function ConfirmarApagar({ template, aoFechar }: { template: Template; aoFechar: () => void }) {
  const apagar = useApagarTemplate();
  return (
    <div className="my-2 max-w-xl space-y-2 border-l-2 border-atencao pl-3">
      <p className="text-sm">
        Apagar só o idioma {template.idioma} de {template.nome}? Os outros idiomas deste nome
        continuam. Não dá para desfazer.
      </p>
      {apagar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível apagar na Meta. Tente de novo em instantes.
        </p>
      )}
      <div className="flex gap-2">
        <Button disabled={apagar.isPending} onClick={() => apagar.mutate(template.id)}>
          {apagar.isPending ? "Apagando…" : `Apagar ${template.idioma}`}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}
