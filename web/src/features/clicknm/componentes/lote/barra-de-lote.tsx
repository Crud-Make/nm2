import { useState } from "react";

import { Button } from "@/ui/button";

import { useLote, type AcaoDeLote } from "../../api/lote";
import type { Lista, ResultadoLote, Status } from "../../api/tipos";
import { TEXTO_DO_ERRO_DE_LOTE } from "../../rotulos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { ValorDoLote, type ValorDoLote as Valor } from "./valor-do-lote";

const ACOES: readonly (readonly [AcaoDeLote, string])[] = [
  ["status", "Mudar status"],
  ["responsaveis", "Trocar responsáveis"],
  ["prazo", "Mudar prazo"],
  ["prioridade", "Mudar prioridade"],
  ["tags", "Acrescentar tags"],
  ["lista", "Mover para outra lista"],
  ["duplicar", "Duplicar"],
  ["arquivar", "Arquivar"],
  ["apagar", "Apagar"],
];

interface Props {
  ids: readonly string[];
  nomes: ReadonlyMap<string, string>;
  lista: Lista;
  listas: readonly Lista[];
  status: readonly Status[];
  aoLimpar: () => void;
}

function falta(acao: AcaoDeLote, valor: Valor) {
  if (acao === "status") return valor.statusId === undefined || valor.statusId === "";
  if (acao === "responsaveis") return (valor.responsavelIds ?? []).length === 0;
  if (acao === "tags") return (valor.tagIds ?? []).length === 0;
  if (acao === "prioridade") return valor.prioridade === undefined;
  if (acao === "prazo") return valor.prazo === undefined;
  if (acao === "lista") return valor.listaId === undefined || (valor.statusId ?? "") === "";
  return false;
}

function useEscolhaDoLote(ids: readonly string[]) {
  const [acao, setAcao] = useState<AcaoDeLote>("status");
  const [valor, setValor] = useState<Valor>({});
  const [confirmar, setConfirmar] = useState(false);
  const lote = useLote();
  const aplicar = () => {
    if (acao === "apagar" && !confirmar) return setConfirmar(true);
    setConfirmar(false);
    lote.mutate({ ids: [...ids], acao, ...valor });
  };
  const trocarAcao = (v: string) => {
    setAcao(ACOES.find(([a]) => a === v)?.[0] ?? "status");
    setValor({});
    setConfirmar(false);
  };
  return { acao, valor, setValor, confirmar, lote, aplicar, trocarAcao };
}

export function BarraDeLote(p: Props) {
  const e = useEscolhaDoLote(p.ids);
  return (
    <div
      role="region"
      aria-label="Ações em lote"
      className="flex flex-col gap-2 rounded-lg border bg-card p-3 text-[13px]"
    >
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-medium tabular-nums">{p.ids.length} selecionadas</span>
        <SeletorDeAcao acao={e.acao} aoTrocar={e.trocarAcao} />
        <ValorDoLote {...p} acao={e.acao} valor={e.valor} aoMudar={e.setValor} />
        <Button
          className="h-8"
          disabled={falta(e.acao, e.valor) || e.lote.isPending}
          onClick={e.aplicar}
        >
          {e.confirmar ? `Confirmar: apagar ${p.ids.length} tarefas` : "Aplicar às selecionadas"}
        </Button>
        <Button variante="fantasma" className="h-8" onClick={p.aoLimpar}>
          Limpar seleção
        </Button>
      </div>
      <ErroPerto texto={mensagemDoErro(e.lote.error)} />
      {e.lote.data !== undefined && <Resultado resultado={e.lote.data} nomes={p.nomes} />}
    </div>
  );
}

function SeletorDeAcao({ acao, aoTrocar }: { acao: AcaoDeLote; aoTrocar: (v: string) => void }) {
  return (
    <select
      aria-label="Ação"
      value={acao}
      onChange={(ev) => aoTrocar(ev.target.value)}
      className="h-8 rounded-md border border-input bg-card px-2"
    >
      {ACOES.map(([a, nome]) => (
        <option key={a} value={a}>
          {nome}
        </option>
      ))}
    </select>
  );
}

function Resultado({
  resultado,
  nomes,
}: {
  resultado: ResultadoLote;
  nomes: ReadonlyMap<string, string>;
}) {
  const falhas = resultado.itens.filter((i) => !i.ok);
  const certas = resultado.itens.length - falhas.length;
  return (
    <div role="status" className="flex flex-col gap-1">
      <p className="tabular-nums">
        {certas} de {resultado.itens.length} aplicadas.
      </p>
      {falhas.length > 0 && (
        <ul aria-label="Não aplicadas" className="flex flex-col gap-0.5 text-destructive">
          {falhas.map((f) => (
            <li key={f.id}>
              {nomes.get(f.id) ?? "Tarefa"}:{" "}
              {f.erro === undefined ? "não foi possível aplicar" : TEXTO_DO_ERRO_DE_LOTE[f.erro]}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
