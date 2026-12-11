import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useDescartarMinuta,
  useTentarDeNovo,
  type Minuta,
  type Modo,
} from "../api/minutas";
import { formatarCusto, formatarDataHora, modoDe } from "../formatacao";
import { ApagarMinuta } from "./apagar-minuta";
import { DetalheDaGeracao } from "./detalhe-da-geracao";
import { EstadoDaMinuta } from "./estado-da-minuta";
import { MarcaSigilosa } from "./marca-sigilosa";
import { MarcaDoModo, VeioDe } from "./modo-da-minuta";

const ABRIR: Record<Modo, string> = {
  minuta: "Abrir minuta",
  chat: "Abrir conversa",
  analise: "Abrir análise",
};

export const COLUNAS =
  "grid gap-x-6 gap-y-1 md:grid-cols-[minmax(0,1fr)_minmax(0,12rem)_9rem_6rem_11rem] md:items-center";

interface Props {
  minuta: Minuta;
  mostrarCliente: boolean;
  aoAbrir: (id: string) => void;
  // só na lista do escritório: a minuta de um lote leva à tela do lote
  aoAbrirLote?: (loteId: string) => void;
}

export function LinhaDaMinuta({
  minuta,
  mostrarCliente,
  aoAbrir,
  aoAbrirLote,
}: Props) {
  return (
    <li className="py-3">
      <div className={COLUNAS}>
        <div className="min-w-0">
          {minuta.estado === "pronta" ? (
            <button
              type="button"
              className="truncate text-left font-medium hover:underline"
              onClick={() => aoAbrir(minuta.id)}
            >
              {minuta.titulo}
            </button>
          ) : (
            <p className="truncate font-medium">{minuta.titulo}</p>
          )}
          <MarcaDoModo minuta={minuta} />
          {minuta.sigilosa === true && <MarcaSigilosa />}
          {minuta.origemId !== undefined && (
            <VeioDe origemId={minuta.origemId} />
          )}
          {mostrarCliente && minuta.contatoNome !== undefined && (
            <p className="truncate text-sm text-muted-foreground">
              {minuta.contatoNome}
            </p>
          )}
        </div>
        <EstadoDaMinuta estado={minuta.estado} />
        <p className="text-sm text-muted-foreground tabular-nums">
          {formatarDataHora(minuta.criadaEm)}
        </p>
        <p className="text-sm tabular-nums md:text-right">
          {formatarCusto(minuta.custoCentavos)}
        </p>
        <AcoesDaMinuta
          minuta={minuta}
          aoAbrir={aoAbrir}
          aoAbrirLote={aoAbrirLote}
        />
      </div>
      <DetalheDaGeracao minuta={minuta} />
      {minuta.estado === "falhou" && minuta.motivoFalha !== undefined && (
        <p className="mt-1 text-sm text-destructive">{minuta.motivoFalha}</p>
      )}
    </li>
  );
}

function AcoesDaMinuta({
  minuta,
  aoAbrir,
  aoAbrirLote,
}: Omit<Props, "mostrarCliente">) {
  const tentar = useTentarDeNovo();
  const loteId = minuta.loteId;
  return (
    <div className="flex flex-wrap items-center gap-1 md:justify-self-end">
      {loteId !== undefined && aoAbrirLote !== undefined && (
        <Button
          variante="fantasma"
          className="h-8"
          onClick={() => aoAbrirLote(loteId)}
        >
          Ver lote
        </Button>
      )}
      {(minuta.estado === "pronta" ||
        minuta.estado === "aguardando_roteiro") && (
        <Button
          variante="contorno"
          className="h-8"
          onClick={() => aoAbrir(minuta.id)}
        >
          {minuta.estado === "pronta" ? ABRIR[modoDe(minuta)] : "Ver roteiro"}
        </Button>
      )}
      {minuta.estado === "falhou" && (
        <Button
          variante="contorno"
          className="h-8"
          disabled={tentar.isPending}
          onClick={() => tentar.mutate(minuta.id)}
        >
          {tentar.isPending ? "Pedindo…" : "Tentar de novo"}
        </Button>
      )}
      {minuta.estado !== "gerando" && minuta.estado !== "descartada" && (
        <Descartar minutaId={minuta.id} />
      )}
      {minuta.estado !== "gerando" && <ApagarMinuta minutaId={minuta.id} />}
      {tentar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível pedir de novo. Tente em instantes.
        </p>
      )}
    </div>
  );
}

// descartar não tem volta: pede um segundo clique
function Descartar({ minutaId }: { minutaId: string }) {
  const descartar = useDescartarMinuta();
  const [confirmando, setConfirmando] = useState(false);
  return (
    <>
      {confirmando ? (
        <Button
          variante="fantasma"
          className="h-8 text-destructive"
          disabled={descartar.isPending}
          onClick={() => descartar.mutate(minutaId)}
        >
          Confirmar descarte
        </Button>
      ) : (
        <Button
          variante="fantasma"
          className="h-8"
          onClick={() => setConfirmando(true)}
        >
          Descartar
        </Button>
      )}
      {descartar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível descartar. Tente de novo.
        </p>
      )}
    </>
  );
}
