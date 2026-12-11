import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { useTentarRevisaoDeNovo, type Revisao } from "../api/revisoes";
import { formatarDataHora } from "../formatacao";
import { Apontamentos } from "./apontamentos";

const ESTADOS: Record<Revisao["estado"], string> = {
  revisando: "Revisando…",
  pronta: "Pronta",
  falhou: "Falhou",
};

export function LinhaDaRevisao({ revisao }: { revisao: Revisao }) {
  const [aberta, setAberta] = useState(false);
  return (
    <li className="space-y-2 py-3">
      <div className="flex flex-wrap items-baseline gap-x-6 gap-y-1">
        <p className="min-w-0 flex-1 truncate text-sm font-medium">
          {revisao.arquivo.nomeArquivo}
        </p>
        <p className="text-sm text-muted-foreground tabular-nums">
          {formatarDataHora(revisao.criadoEm)}
        </p>
        <p
          className={cn(
            "text-sm",
            revisao.estado === "falhou" && "font-medium text-destructive",
            revisao.estado === "revisando" && "text-muted-foreground",
          )}
        >
          {ESTADOS[revisao.estado]}
        </p>
        {revisao.estado === "pronta" && (
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => setAberta(!aberta)}
          >
            {aberta
              ? "Fechar apontamentos"
              : `Ver ${revisao.apontamentos.length} apontamentos`}
          </Button>
        )}
        {revisao.estado === "falhou" && <TentarDeNovo id={revisao.id} />}
      </div>
      {revisao.estado === "falhou" && revisao.motivo !== undefined && (
        <p className="text-sm text-destructive">{revisao.motivo}</p>
      )}
      {aberta && revisao.estado === "pronta" && (
        <Apontamentos itens={revisao.apontamentos} />
      )}
    </li>
  );
}

function TentarDeNovo({ id }: { id: string }) {
  const tentar = useTentarRevisaoDeNovo();
  return (
    <>
      <Button
        variante="contorno"
        className="h-8"
        disabled={tentar.isPending}
        onClick={() => tentar.mutate(id)}
      >
        {tentar.isPending ? "Pedindo…" : "Tentar de novo"}
      </Button>
      {tentar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível pedir de novo. Tente em instantes.
        </p>
      )}
    </>
  );
}
