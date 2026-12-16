import { useDeferredValue, useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { useBuscarAcervo, useDesvincularAcervo, useVincularAcervo } from "../api/acervo";
import { useProcessosDaPasta } from "../api/abas-ligadas";
import { SELECAO } from "./filtros-da-carteira";
import { dataEHora } from "./formatos";

const ORIGEM = { drive: "Drive", clickup: "ClickUp", base: "Base" } as const;

// busca no acervo importado e liga à pasta (e ao processo, se escolher) sem novo upload
export function VincularDoAcervo({ pastaId }: { pastaId: string }) {
  const [aberto, setAberto] = useState(false);
  const [termo, setTermo] = useState("");
  const [processo, setProcesso] = useState("");
  const busca = useBuscarAcervo(pastaId, useDeferredValue(termo.trim()), aberto);
  const processos = useProcessosDaPasta(pastaId);
  const vincular = useVincularAcervo(pastaId);
  const desvincular = useDesvincularAcervo(pastaId);
  const falha = vincular.error ?? desvincular.error;

  if (!aberto) {
    return (
      <Button variante="contorno" className="h-8" onClick={() => setAberto(true)}>
        Vincular do acervo
      </Button>
    );
  }

  let lista;
  if (busca.isPending) {
    lista = (
      <Carregando rotulo="Buscando no acervo">
        <Esqueleto className="h-16" />
      </Carregando>
    );
  } else if (busca.isError) {
    lista = (
      <EstadoErro
        mensagem="Não foi possível buscar no acervo. Tente de novo."
        aoTentar={() => void busca.refetch()}
      />
    );
  } else if (busca.data.length === 0) {
    lista = <p className="text-sm text-muted-foreground">Nada no acervo com esse termo.</p>;
  } else {
    lista = (
      <ul className="max-h-96 divide-y overflow-auto rounded-md border">
        {busca.data.map((f) => {
          const daPasta = f.clienteId === pastaId;
          const deOutra = f.clienteId !== null && !daPasta;
          return (
            <li key={f.id} className="flex items-start gap-3 p-3 text-sm">
              <span className="w-16 shrink-0 text-xs font-medium">{ORIGEM[f.origem]}</span>
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium" title={f.caminho}>
                  {f.caminho}
                </span>
                <span className="block text-xs text-muted-foreground tabular-nums">
                  {dataEHora(f.criadaEm)}
                  {deOutra && " · vinculado a outra pasta"}
                </span>
              </span>
              {daPasta ? (
                <Button
                  variante="fantasma"
                  className="h-7"
                  disabled={desvincular.isPending}
                  onClick={() => desvincular.mutate(f.id)}
                >
                  Desvincular
                </Button>
              ) : (
                <Button
                  variante="contorno"
                  className="h-7"
                  disabled={deOutra || vincular.isPending}
                  onClick={() =>
                    vincular.mutate({
                      fonteId: f.id,
                      processoId: processo || null,
                    })
                  }
                >
                  Vincular
                </Button>
              )}
            </li>
          );
        })}
      </ul>
    );
  }

  return (
    <div className="mb-3 space-y-2 rounded-md border p-3">
      <div className="flex flex-wrap items-center gap-2">
        <Input
          autoFocus
          className="h-8 min-w-60 flex-1"
          placeholder="Nome do arquivo, pasta do Drive, número CNJ ou texto"
          aria-label="Buscar no acervo"
          value={termo}
          maxLength={200}
          onChange={(e) => setTermo(e.target.value)}
        />
        <select
          aria-label="Processo"
          className={SELECAO}
          value={processo}
          onChange={(e) => setProcesso(e.target.value)}
        >
          <option value="">Sem processo</option>
          {processos.data?.map((p) => (
            <option key={p.id} value={p.id}>
              {p.numeroCnj}
            </option>
          ))}
        </select>
        <Button variante="fantasma" className="h-8" onClick={() => setAberto(false)}>
          Fechar
        </Button>
      </div>
      {falha && (
        <p role="alert" className="text-sm text-destructive">
          {(falha instanceof ErroDaApi && falha.titulo) ||
            "Não foi possível salvar. Tente de novo."}
        </p>
      )}
      {lista}
    </div>
  );
}
