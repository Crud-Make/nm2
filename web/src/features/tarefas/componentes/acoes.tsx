import { useState, type ReactNode } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";

import { useAlternarAjuda, useApagarTarefa, useMudarStatus } from "../api/tarefas";
import type { StatusTarefa, Tarefa } from "../rotulos";
import { Icone } from "./icones";

function falha(erro: Error, fallback: string): string {
  return erro instanceof ErroDaApi && erro.titulo !== undefined ? erro.titulo : fallback;
}

function Botao(p: {
  children: ReactNode;
  onClick: () => void;
  icone?: "play" | "concluir" | "ajuda";
  variante?: "padrao" | "contorno" | "fantasma";
}) {
  return (
    <Button variante={p.variante ?? "contorno"} className="h-7 px-2 text-xs" onClick={p.onClick}>
      {p.icone !== undefined && <Icone nome={p.icone} className="h-3 w-3" />}
      {p.children}
    </Button>
  );
}

function QuandoConcluida({ aoReabrir }: { aoReabrir: () => void }) {
  return (
    <>
      <span className="rounded-lg bg-emerald-600 px-2 py-0.5 text-[10px] text-white dark:bg-emerald-500">
        Concluída
      </span>
      <Botao onClick={aoReabrir}>Reabrir</Botao>
    </>
  );
}

function BotoesDeStatus({ tarefa }: { tarefa: Pick<Tarefa, "id" | "status"> }) {
  const mudar = useMudarStatus();
  const [erro, setErro] = useState<string>();
  const ir = (status: StatusTarefa) => {
    setErro(undefined);
    mudar.mutate(
      { id: tarefa.id, status },
      { onError: (e) => setErro(falha(e, "Não foi possível mudar o status. Tente de novo.")) },
    );
  };
  return (
    <>
      {tarefa.status === "pendente" && (
        <Botao icone="play" onClick={() => ir("em_andamento")}>
          Iniciar
        </Botao>
      )}
      {tarefa.status === "em_andamento" && (
        <span className="rounded-lg border px-2 py-0.5 text-[10px]">Em andamento</span>
      )}
      {tarefa.status !== "concluida" && (
        <Botao icone="concluir" onClick={() => ir("concluida")}>
          Concluir
        </Botao>
      )}
      {tarefa.status === "concluida" && <QuandoConcluida aoReabrir={() => ir("pendente")} />}
      {erro !== undefined && (
        <p role="alert" className="basis-full text-xs text-destructive">
          {erro}
        </p>
      )}
    </>
  );
}

function BotaoDeAjuda({ tarefa }: { tarefa: Pick<Tarefa, "id" | "precisaAjuda"> }) {
  const ajuda = useAlternarAjuda();
  const [erro, setErro] = useState<string>();
  const alternar = () => {
    setErro(undefined);
    ajuda.mutate(
      { id: tarefa.id, precisaAjuda: !tarefa.precisaAjuda },
      { onError: (e) => setErro(falha(e, "Não foi possível pedir ajuda. Tente de novo.")) },
    );
  };
  return (
    <>
      <Botao
        icone="ajuda"
        variante={tarefa.precisaAjuda ? "padrao" : "contorno"}
        onClick={alternar}
      >
        {tarefa.precisaAjuda ? "Ajuda pedida" : "Solicitar ajuda"}
      </Botao>
      {erro !== undefined && (
        <p role="alert" className="basis-full text-xs text-destructive">
          {erro}
        </p>
      )}
    </>
  );
}

function ApagarTarefa({ id }: { id: string }) {
  const [confirma, setConfirma] = useState(false);
  const [erro, setErro] = useState<string>();
  const apagar = useApagarTarefa();
  if (!confirma) {
    return (
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={() => setConfirma(true)}>
        Apagar
      </Button>
    );
  }
  return (
    <>
      <Button
        className="h-7 px-2 text-xs"
        disabled={apagar.isPending}
        onClick={() =>
          apagar.mutate(id, {
            onError: (e) => setErro(falha(e, "Não foi possível apagar a tarefa. Tente de novo.")),
          })
        }
      >
        Apagar tarefa
      </Button>
      <Button variante="contorno" className="h-7 px-2 text-xs" onClick={() => setConfirma(false)}>
        Cancelar
      </Button>
      {erro !== undefined && (
        <p role="alert" className="basis-full text-xs text-destructive">
          {erro}
        </p>
      )}
    </>
  );
}

export function AcoesDaTarefa(p: {
  tarefa: Tarefa;
  observacoes: boolean;
  aoObservacoes: () => void;
  aoEditar: () => void;
}) {
  return (
    <div className="flex shrink-0 flex-wrap items-center gap-1 lg:min-w-[34rem] lg:justify-end">
      <BotoesDeStatus tarefa={p.tarefa} />
      {p.tarefa.status !== "concluida" && <BotaoDeAjuda tarefa={p.tarefa} />}
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoEditar}>
        Editar
      </Button>
      <ApagarTarefa id={p.tarefa.id} />
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoObservacoes}>
        <Icone nome="observacao" className="h-3 w-3" />
        Observações
        <Icone nome="chevron" className={p.observacoes ? "h-3 w-3 rotate-180" : "h-3 w-3"} />
      </Button>
    </div>
  );
}

// spec 072: as ações Iniciar, Concluir e Solicitar ajuda, para o Meu Painel compor pela camada app/
export function AcoesRapidasDaTarefa(p: {
  id: string;
  status: StatusTarefa;
  precisaAjuda?: boolean;
}) {
  const tarefa = { id: p.id, status: p.status, precisaAjuda: p.precisaAjuda ?? false };
  return (
    <div className="flex flex-wrap items-center gap-1.5">
      <BotoesDeStatus tarefa={tarefa} />
      {p.status !== "concluida" && <BotaoDeAjuda tarefa={tarefa} />}
    </div>
  );
}
