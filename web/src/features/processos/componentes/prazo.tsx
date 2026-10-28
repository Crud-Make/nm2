import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useCumprirPrazo, useDefinirPrazo } from "../api/linha-do-tempo";
import { dataBr, dataEHoraBr } from "../formatacao";
import type { Prazo } from "../tipos";
import { AcoesDoFormulario, ErroDoFormulario } from "./formulario";

const MINIMO_DE_DIAS = 1;
const MAXIMO_DE_DIAS = 180;

interface Props {
  movimentacaoId: string;
  prazo?: Prazo;
}

export function PrazoDaMovimentacao({ movimentacaoId, prazo }: Props) {
  const [editando, setEditando] = useState(false);
  if (editando) {
    return (
      <FormularioDePrazo
        movimentacaoId={movimentacaoId}
        prazo={prazo}
        aoFechar={() => setEditando(false)}
      />
    );
  }
  if (prazo === undefined) {
    return (
      <Button variante="contorno" className="h-8" onClick={() => setEditando(true)}>
        Lançar prazo
      </Button>
    );
  }
  return <PrazoLancado prazo={prazo} aoCorrigir={() => setEditando(true)} />;
}

function PrazoLancado({ prazo, aoCorrigir }: { prazo: Prazo; aoCorrigir: () => void }) {
  const cumprir = useCumprirPrazo(prazo.id);
  const dias = `${prazo.dias} ${prazo.dias === 1 ? "dia" : "dias"} ${prazo.corrido ? "corridos" : "úteis"}`;
  return (
    <div className="space-y-1 text-sm">
      <p className="tabular-nums">
        Prazo: {dias} · até <strong>{dataBr(prazo.dataLimite)}</strong>
      </p>
      {prazo.cumpridoEm === undefined ? (
        <>
          <p className="text-xs text-muted-foreground">
            Feriado local não entra no cálculo: confira.
          </p>
          <div className="flex gap-2">
            <Button className="h-8" disabled={cumprir.isPending} onClick={() => cumprir.mutate()}>
              {cumprir.isPending ? "Marcando…" : "Marcar prazo como cumprido"}
            </Button>
            <Button variante="fantasma" className="h-8" onClick={aoCorrigir}>
              Corrigir prazo
            </Button>
          </div>
        </>
      ) : (
        <p className="text-xs text-muted-foreground">Cumprido em {dataEHoraBr(prazo.cumpridoEm)}</p>
      )}
      <ErroDoFormulario
        erro={cumprir.error}
        padrao="Não foi possível marcar o prazo. Tente de novo."
      />
    </div>
  );
}

function FormularioDePrazo(p: { movimentacaoId: string; prazo?: Prazo; aoFechar: () => void }) {
  const [dias, setDias] = useState(p.prazo === undefined ? "" : String(p.prazo.dias));
  const [corrido, setCorrido] = useState(p.prazo?.corrido ?? false);
  const definir = useDefinirPrazo(p.movimentacaoId);
  const numero = Number(dias);
  const valido = Number.isInteger(numero) && numero >= MINIMO_DE_DIAS && numero <= MAXIMO_DE_DIAS;
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    definir.mutate({ dias: numero, corrido }, { onSuccess: p.aoFechar });
  }
  const id = `prazo-${p.movimentacaoId}`;
  return (
    <form onSubmit={salvar} aria-label="Prazo" className="flex flex-wrap items-end gap-3 text-sm">
      <CampoDias id={id} valor={dias} aoMudar={setDias} />
      <label className="flex h-10 items-center gap-2">
        <input type="checkbox" checked={corrido} onChange={(e) => setCorrido(e.target.checked)} />
        Dias corridos (sem marcar, dias úteis)
      </label>
      <AcoesDoFormulario
        rotulo="Salvar prazo"
        className="h-10"
        salvando={definir.isPending}
        desabilitado={!valido}
        aoCancelar={p.aoFechar}
      />
      <ErroDoFormulario
        erro={definir.error}
        padrao="Não foi possível salvar o prazo. Tente de novo."
      />
    </form>
  );
}

function CampoDias(p: { id: string; valor: string; aoMudar: (v: string) => void }) {
  return (
    <div className="w-24 space-y-1">
      <Label htmlFor={p.id}>Dias</Label>
      <Input
        id={p.id}
        type="number"
        min={MINIMO_DE_DIAS}
        max={MAXIMO_DE_DIAS}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </div>
  );
}
