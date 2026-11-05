import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { mensagemDoErro } from "../api/registros";
import {
  useEditarTestemunha,
  useRemoverTestemunha,
  type StatusTestemunha,
  type Testemunha,
} from "../api/testemunhas";
import { CORES_DA_TESTEMUNHA, CORES_DO_SEMAFORO, STATUS_TESTEMUNHA } from "../rotulos";
import { ContatosDaTestemunha } from "./contatos-da-testemunha";
import { Icone } from "./icones";
import { NovaTestemunha } from "./nova-testemunha";

function ehStatus(valor: string): valor is StatusTestemunha {
  return valor in STATUS_TESTEMUNHA;
}

function ErroAoRemover() {
  return (
    <span role="alert" className="text-destructive">
      Não foi possível remover a testemunha.
    </span>
  );
}

function Remover({ t, audienciaId }: { t: Testemunha; audienciaId: string }) {
  const [confirmando, setConfirmando] = useState(false);
  const remover = useRemoverTestemunha(audienciaId);
  if (!confirmando) {
    return (
      <Button
        variante="fantasma"
        className="ml-auto h-7 px-2 text-muted-foreground hover:text-destructive"
        aria-label={`Remover ${t.nome}`}
        title="Remover testemunha"
        onClick={() => setConfirmando(true)}
      >
        <Icone nome="lixeira" className="h-3.5 w-3.5" />
      </Button>
    );
  }
  return (
    <div role="alertdialog" className="flex w-full flex-wrap items-center gap-2 text-xs">
      <span>Remover {t.nome} da lista de testemunhas?</span>
      <Button
        className="h-7 bg-destructive px-3 text-xs hover:bg-destructive/90"
        disabled={remover.isPending}
        onClick={() => remover.mutate(t.id)}
      >
        Remover
      </Button>
      <Button
        variante="contorno"
        className="h-7 px-3 text-xs"
        onClick={() => setConfirmando(false)}
      >
        Cancelar
      </Button>
      {remover.isError && <ErroAoRemover />}
    </div>
  );
}

function SeletorDeStatus(p: {
  t: Testemunha;
  ocupado: boolean;
  aoTrocar: (s: StatusTestemunha) => void;
}) {
  return (
    <select
      aria-label={`Status de ${p.t.nome}`}
      value={p.t.status}
      disabled={p.ocupado}
      onChange={(e) => ehStatus(e.target.value) && p.aoTrocar(e.target.value)}
      className="h-7 w-[190px] rounded-lg border border-input bg-card px-2 text-xs"
    >
      {Object.entries(STATUS_TESTEMUNHA).map(([valor, rotulo]) => (
        <option key={valor} value={valor}>
          {rotulo}
        </option>
      ))}
    </select>
  );
}

function Acoes({
  t,
  audienciaId,
  aoEditar,
}: {
  t: Testemunha;
  audienciaId: string;
  aoEditar: () => void;
}) {
  const editar = useEditarTestemunha(audienciaId);
  return (
    <div className="space-y-1">
      <div className="flex flex-wrap items-center gap-2">
        <SeletorDeStatus
          t={t}
          aoTrocar={(status) => editar.mutate({ id: t.id, edicao: { status } })}
          ocupado={editar.isPending}
        />
        <Button
          variante="contorno"
          className="h-7 px-3 text-xs"
          disabled
          title="Depende do módulo Agenda, ainda não disponível"
        >
          Agendar orientação
        </Button>
        <Button variante="fantasma" className="h-7 px-3 text-xs" onClick={aoEditar}>
          Editar
        </Button>
        <Remover t={t} audienciaId={audienciaId} />
      </div>
      {editar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(editar.error, "Não foi possível trocar o status.")}
        </p>
      )}
    </div>
  );
}

function Ficha({ t }: { t: Testemunha }) {
  return (
    <>
      <div className="grid gap-x-4 gap-y-1.5 text-xs text-muted-foreground sm:grid-cols-2">
        {t.telefone !== undefined && <span>Telefone: {t.telefone}</span>}
        {t.email !== undefined && <span>E-mail: {t.email}</span>}
        {t.endereco !== undefined && <span className="sm:col-span-2">Endereço: {t.endereco}</span>}
      </div>
      {t.oQueConhece !== undefined && (
        <div>
          <p className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
            O que conhece do caso
          </p>
          <p className="mt-0.5 text-sm">{t.oQueConhece}</p>
        </div>
      )}
      {t.disponibilidade !== undefined && (
        <p className="text-xs">
          <span className="text-muted-foreground">Disponibilidade: </span>
          {t.disponibilidade}
        </p>
      )}
      {t.observacoes !== undefined && (
        <p className="text-xs">
          <span className="text-muted-foreground">Observações: </span>
          {t.observacoes}
        </p>
      )}
    </>
  );
}

function Cabeca({
  t,
  aberto,
  aoAlternar,
}: {
  t: Testemunha;
  aberto: boolean;
  aoAlternar: () => void;
}) {
  const cores = CORES_DO_SEMAFORO[CORES_DA_TESTEMUNHA[t.status]];
  return (
    <button
      type="button"
      aria-expanded={aberto}
      onClick={aoAlternar}
      className="flex w-full min-w-0 items-start gap-3 text-left"
    >
      <span className={cn("mt-1.5 h-2 w-2 shrink-0 rounded-full", cores.ponto)} />
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-2">
          <span className="truncate text-sm font-medium">{t.nome}</span>
          <span className={cn("rounded px-1.5 text-[10px]", cores.fundo, cores.texto)}>
            {STATUS_TESTEMUNHA[t.status]}
          </span>
        </span>
        {t.relacaoComCliente !== undefined && (
          <span className="mt-0.5 block truncate text-xs text-muted-foreground">
            {t.relacaoComCliente}
          </span>
        )}
      </span>
    </button>
  );
}

export function CartaoDaTestemunha({ t, audienciaId }: { t: Testemunha; audienciaId: string }) {
  const [aberto, setAberto] = useState(false);
  const [editando, setEditando] = useState(false);
  return (
    <li className="rounded-lg border bg-card p-3.5">
      <Cabeca t={t} aberto={aberto} aoAlternar={() => setAberto((v) => !v)} />
      {aberto && (
        <div className="mt-3 space-y-3 border-t pt-3">
          <Acoes t={t} audienciaId={audienciaId} aoEditar={() => setEditando(true)} />
          <Ficha t={t} />
          <ContatosDaTestemunha testemunhaId={t.id} />
        </div>
      )}
      {editando && (
        <NovaTestemunha
          audienciaId={audienciaId}
          testemunha={t}
          aoFechar={() => setEditando(false)}
        />
      )}
    </li>
  );
}
