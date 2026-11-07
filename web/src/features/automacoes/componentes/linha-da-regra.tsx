import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useApagarAutomacao,
  useDuplicarAutomacao,
  useLigarOuPausar,
  type Automacao,
} from "../api/automacoes";
import { rotuloDoGatilho, useCatalogo } from "../api/catalogo";
import { nosDe, useArvore } from "../api/clicknm";
import { dataEHora, descreverGatilho } from "../rotulos";
import { EdicaoDaRegra } from "./editor";

export const COLUNAS =
  "grid gap-x-6 gap-y-1 md:grid-cols-[minmax(0,1fr)_5rem_8rem_11rem_auto] md:items-center";

export function LinhaDaRegra({ regra }: { regra: Automacao }) {
  const [editando, setEditando] = useState(false);
  const [apagando, setApagando] = useState(false);
  const duplicar = useDuplicarAutomacao(regra.id);
  const n = regra.acoes.length;
  return (
    <li className="py-3">
      <div className={COLUNAS}>
        <div className="min-w-0">
          <p className="truncate font-medium">{regra.nome}</p>
          <Descricao regra={regra} />
        </div>
        <p className="text-sm tabular-nums">{n === 1 ? "1 ação" : `${n} ações`}</p>
        <Interruptor regra={regra} />
        <p className="text-xs text-muted-foreground">
          <span className="tabular-nums">{dataEHora(regra.alteradaEm)}</span>
          {regra.alteradaPor !== undefined && <span className="block">{regra.alteradaPor}</span>}
        </p>
        <AcoesDaRegra
          editando={editando}
          ocupado={duplicar.isPending}
          aoEditar={() => setEditando(!editando)}
          aoDuplicar={() => duplicar.mutate()}
          aoApagar={() => setApagando(true)}
        />
      </div>
      {duplicar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível duplicar a regra.
        </p>
      )}
      {apagando && <ConfirmarApagar regra={regra} aoCancelar={() => setApagando(false)} />}
      {editando && <EdicaoDaRegra regra={regra} aoFechar={() => setEditando(false)} />}
    </li>
  );
}

// o alvo, o gatilho e, na regra de tarefa, onde ela vale
function Descricao({ regra }: { regra: Automacao }) {
  const catalogo = useCatalogo();
  const tarefa = regra.alvoTipo === "tarefa";
  return (
    <p className="text-sm text-muted-foreground">
      {tarefa ? "Tarefa" : "Conversa"} ·{" "}
      {descreverGatilho(regra, rotuloDoGatilho(catalogo.data, regra.gatilho))}
      {tarefa && <NoDaRegra noId={regra.escopo?.noId} />}
    </p>
  );
}

function NoDaRegra({ noId }: { noId: string | undefined }) {
  const arvore = useArvore();
  if (noId === undefined) return <> · todos os espaços</>;
  const no = nosDe(arvore.data ?? []).find((n) => n.id === noId);
  if (no === undefined) return arvore.isSuccess ? <> · lugar apagado</> : null;
  return <> · {no.nome}</>;
}

interface PropsDasAcoes {
  editando: boolean;
  ocupado: boolean;
  aoEditar: () => void;
  aoDuplicar: () => void;
  aoApagar: () => void;
}

function AcoesDaRegra(p: PropsDasAcoes) {
  return (
    <div className="flex gap-1 md:justify-self-end">
      <Button variante="fantasma" className="h-8 px-2" onClick={p.aoEditar}>
        {p.editando ? "Fechar" : "Editar"}
      </Button>
      <Button variante="fantasma" className="h-8 px-2" disabled={p.ocupado} onClick={p.aoDuplicar}>
        Duplicar
      </Button>
      <Button variante="fantasma" className="h-8 px-2" onClick={p.aoApagar}>
        Apagar
      </Button>
    </div>
  );
}

function Interruptor({ regra }: { regra: Automacao }) {
  const mudar = useLigarOuPausar(regra.id);
  const ligada = mudar.isPending ? mudar.variables : regra.ativa;
  return (
    <div className="text-sm">
      <div className="flex items-center gap-2">
        <button
          type="button"
          role="switch"
          aria-checked={ligada}
          aria-label={`${regra.nome} ligada`}
          disabled={mudar.isPending}
          onClick={() => mudar.mutate(!regra.ativa)}
          className={`relative h-5 w-9 rounded-full transition-colors ${ligada ? "bg-canal-acento" : "bg-muted"}`} // unslop-ignore: interruptor é pílula por definição
        >
          <span
            aria-hidden
            className={`absolute top-0.5 left-0.5 size-4 rounded-full bg-card transition-transform ${ligada ? "translate-x-4" : ""}`} // unslop-ignore: botão do interruptor é círculo
          />
        </button>
        {ligada ? "Ligada" : "Pausada"}
      </div>
      {mudar.isError && <p className="text-destructive">Não foi possível mudar.</p>}
    </div>
  );
}

function ConfirmarApagar({ regra, aoCancelar }: { regra: Automacao; aoCancelar: () => void }) {
  const apagar = useApagarAutomacao(regra.id);
  return (
    <div
      role="alertdialog"
      aria-label={`Apagar ${regra.nome}`}
      className="mt-3 space-y-2 border-t pt-3"
    >
      <p className="text-sm">Apagar {regra.nome}? A regra para de rodar na hora.</p>
      {apagar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível apagar a regra. Tente de novo.
        </p>
      )}
      <div className="flex gap-2">
        <Button disabled={apagar.isPending} onClick={() => apagar.mutate()}>
          Confirmar e apagar
        </Button>
        <Button variante="fantasma" onClick={aoCancelar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}
